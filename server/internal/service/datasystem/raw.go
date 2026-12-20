package datasystem

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/dbtx"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/library/xlsx"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/model/entity"
	importparse "stacktpl/server/internal/service/importparse"
)

func rawSourceVisible(ctx context.Context, actor Actor, sourceID string) (Source, error) {
	return GetSource(ctx, actor, sourceID)
}

func decodeRawRecord(row entity.DataRaw) (RawRecord, error) {
	result := RawRecord{
		Metadata: configMetadata(row.CreatedBy, row.UpdatedBy, row.CreatedAt, row.UpdatedAt),
		ID:       row.Id, SourceID: row.SourceId, Status: row.Status,
		Cells: map[string]string{},
	}
	if row.AttrsJson != "" {
		if err := json.Unmarshal([]byte(row.AttrsJson), &result.Cells); err != nil {
			return result, err
		}
	}
	if row.ArchiveJson != "" {
		var archive RawArchive
		if err := json.Unmarshal([]byte(row.ArchiveJson), &archive); err != nil {
			return result, err
		}
		if archive.Status != "" || archive.Reason != "" || archive.Message != "" || archive.At != "" {
			result.Archive = &archive
		}
	}
	return result, nil
}

func ListRawRecords(ctx context.Context, actor Actor, sourceID string, filter ListFilter) ([]RawRecord, int, error) {
	if _, err := rawSourceVisible(ctx, actor, sourceID); err != nil {
		return nil, 0, err
	}
	model := dao.DataRaw.Ctx(ctx).Where("source_id", sourceID)
	if term := strings.TrimSpace(filter.Keyword); term != "" {
		// 关键字在整段 attrs JSON 里匹配:原始数据列不定,逐列 OR 反而是伪精确。
		model = model.WhereLike("attrs_json", "%"+term+"%")
	}
	if filter.Status != nil {
		model = model.Where("status", *filter.Status)
	}
	total, err := model.Count()
	if err != nil {
		return nil, 0, err
	}
	page, size := pageBounds(filter.Page, filter.PageSize)
	var rows []entity.DataRaw
	if total > 0 {
		err = model.Fields("id, source_id, attrs_json, archive_json, status, created_at, updated_at, created_by, updated_by").
			OrderAsc("created_at").OrderAsc("id").Page(page, size).Scan(&rows)
	}
	results, err := dataResources(rows, decodeRawRecord)
	if err != nil {
		return results, total, err
	}
	return results, total, nil
}

func GetRawRecord(ctx context.Context, actor Actor, id string) (RawRecord, error) {
	row, err := dataRecord[entity.DataRaw](dao.DataRaw.Ctx(ctx).Where("id", id), "原始数据")
	if err != nil {
		return RawRecord{}, err
	}
	if _, err = rawSourceVisible(ctx, actor, row.SourceId); err != nil {
		return RawRecord{}, err
	}
	return decodeRawRecord(row)
}

// normalizeCells 只保留数据源有效列里的键,并把值转成文本,避免写入无关字段。
func normalizeCells(config SourceConfig, cells map[string]string) map[string]string {
	result := make(map[string]string, len(config.Fields))
	for _, field := range config.Fields {
		result[field.Key] = strings.TrimSpace(cells[field.Key])
	}
	return result
}

func SaveRawRecord(ctx context.Context, actor Actor, item RawRecord) (RawRecord, error) {
	source, err := rawSourceVisible(ctx, actor, item.SourceID)
	if err != nil {
		return RawRecord{}, err
	}
	cells, err := json.Marshal(normalizeCells(source.Config, item.Cells))
	if err != nil {
		return RawRecord{}, err
	}
	dataWrites.Lock()
	defer dataWrites.Unlock()
	data := do.DataRaw{SourceId: item.SourceID, AttrsJson: string(cells), UpdatedBy: actor.ID}
	if item.ID == "" {
		item.ID = ids.New()
		data.Id, data.CreatedBy = item.ID, actor.ID
		_, err = dao.DataRaw.Ctx(ctx).Data(data).Insert()
	} else {
		if _, err = GetRawRecord(ctx, actor, item.ID); err == nil {
			_, err = dao.DataRaw.Ctx(ctx).Where("id", item.ID).Data(data).Update()
		}
	}
	if err != nil {
		return RawRecord{}, err
	}
	return GetRawRecord(ctx, actor, item.ID)
}

func RemoveRawRecords(ctx context.Context, actor Actor, ids []string) (int, error) {
	removed, err := removeDataRecords(ctx, ids, dao.DataRaw.Ctx, func(ctx context.Context, id string) error {
		row, err := dataRecord[entity.DataRaw](dao.DataRaw.Ctx(ctx).Where("id", id), "原始数据")
		if err != nil {
			return err
		}
		_, err = rawSourceVisible(ctx, actor, row.SourceId)
		return err
	})
	if err != nil || removed == 0 {
		return removed, err
	}
	if _, err = dao.DataSubjectLink.Ctx(ctx).WhereIn("raw_record_id", ids).Unscoped().Delete(); err != nil {
		return 0, err
	}
	return removed, nil
}

// ImportRawRecords 按数据源配置读入 Excel 的每一行,写入原始数据。
// replace 为真时先清空该数据源的旧记录(整表替换);否则追加。写操作在同一事务内完成。
func ImportRawRecords(ctx context.Context, actor Actor, sourceID, fileName, content string, replace bool) (RawImportResult, error) {
	source, err := rawSourceVisible(ctx, actor, sourceID)
	if err != nil {
		return RawImportResult{}, err
	}
	if err = ValidateSource(source.SourceType, source.Config); err != nil {
		return RawImportResult{}, configError(err)
	}
	upload, err := decodeWorkbookLimit(fileName, content, xlsx.ImportLimit)
	if err != nil {
		return RawImportResult{}, err
	}
	rows, issues, err := ReadRawWorkbook(upload.data, source.Config)
	if err != nil {
		return RawImportResult{}, err
	}
	if len(issues) > 0 {
		return RawImportResult{}, gerror.NewCode(consts.CodeBadRequest, issues[0].Message)
	}

	result := RawImportResult{}
	// 锁只包住写库;后面入队同步也要拿这把锁,不能和它一起持有。
	err = func() error {
		dataWrites.Lock()
		defer dataWrites.Unlock()
		return dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
			if replace {
				count, err := dao.DataRaw.Ctx(ctx).TX(tx).Where("source_id", sourceID).Unscoped().Count()
				if err != nil {
					return err
				}
				result.Replaced = count
				if err = deleteSourceSubjectLinks(ctx, tx, sourceID); err != nil {
					return err
				}
				if _, err = dao.DataRaw.Ctx(ctx).TX(tx).Where("source_id", sourceID).Unscoped().Delete(); err != nil {
					return err
				}
			}
			for _, row := range rows {
				cells, err := json.Marshal(row.cells)
				if err != nil {
					return err
				}
				_, err = dao.DataRaw.Ctx(ctx).TX(tx).Data(do.DataRaw{
					Id: ids.New(), SourceId: sourceID, AttrsJson: string(cells),
					Status: 1, CreatedBy: actor.ID, UpdatedBy: actor.ID,
				}).Insert()
				if err != nil {
					return err
				}
				result.Inserted++
			}
			return nil
		})
	}()
	if err != nil {
		return RawImportResult{}, err
	}
	return result, nil
}

// rawWorkbookRow 是 Excel 里读到的一行原始数据:业务键到原始文本。
type rawWorkbookRow struct {
	cells map[string]string
}

// ReadRawWorkbook 按数据源配置读取 Excel 的每一行,不做任何治理(只保留原始文本)。
func ReadRawWorkbook(file []byte, config SourceConfig) ([]rawWorkbookRow, []Issue, error) {
	var columns []sourceColumn
	var headersValid bool
	rows := make([]rawWorkbookRow, 0)
	var issues []Issue
	excel := config.ExcelSpec()
	// 业务导入无感复用导入解析引擎读取工作簿（安全预检、工作表读取、行列上限一致）。
	sheet, err := importparse.ParseBusinessSheet(file, xlsx.ImportLimit, excel.Sheet)
	if err == nil {
		for _, row := range sheet.Rows {
			cells := xlsx.SheetRow{Text: row.Text, Raw: row.Raw}
			switch {
			case row.Index == excel.HeaderRow:
				columns, issues = readSourceHeaders(config, excel.HeaderRow, cells.Text)
				headersValid = len(issues) == 0
			case row.Index >= excel.DataStartRow && headersValid:
				raw := readSourceCells(columns, cells)
				if len(raw) == 0 {
					continue
				}
				values := make(map[string]string, len(raw))
				for key, cell := range raw {
					values[key] = cell.text
				}
				rows = append(rows, rawWorkbookRow{cells: values})
			}
		}
	}
	if err != nil {
		issues = append(issues, Issue{Code: "invalid_workbook", Message: err.Error(), Blocking: true})
	} else if columns == nil {
		issues = append(issues, Issue{Code: "missing_header", Message: "工作表没有配置的表头行", Row: excel.HeaderRow, Blocking: true})
	}
	return rows, issues, nil
}
