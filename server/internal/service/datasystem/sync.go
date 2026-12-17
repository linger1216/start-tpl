package datasystem

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/dbtx"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/model/entity"
	schedulersvc "stacktpl/server/internal/service/scheduler"
)

// syncBatch 是一次调度最多处理的到期数据源与排队任务数量。
const syncBatch = 10

// 数据源的调度统一按北京时间计算,不单独配置时区。
const sourceTimezone = "Asia/Shanghai"

// maskedCredential 是凭据读出时的掩码;保存时收到这个值表示沿用原值。
const maskedCredential = "******"

// RequestSync 把一次原始数据同步排进队列。同源已有等待中的任务时直接复用,不重复入队。
func RequestSync(ctx context.Context, actor Actor, sourceID, trigger string) (SyncRun, error) {
	return requestSync(ctx, actor, sourceID, trigger)
}

func requestSync(ctx context.Context, actor Actor, sourceID, trigger string) (SyncRun, error) {
	source, err := GetSource(ctx, actor, sourceID)
	if err != nil {
		return SyncRun{}, err
	}
	if source.Status != 1 {
		return SyncRun{}, gerror.NewCode(consts.CodeBadRequest, "数据源已停用,请先启用再同步")
	}
	if source.SourceType == SourceTypeExcel {
		return SyncRun{}, gerror.NewCode(consts.CodeBadRequest, "Excel 数据源请在「原始数据」页导入数据")
	}
	if err = ValidateSource(source.SourceType, source.Config); err != nil {
		return SyncRun{}, configError(err)
	}
	dataWrites.Lock()
	defer dataWrites.Unlock()
	var existing []entity.DataSourceSyncRun
	if err = dao.DataSourceSyncRun.Ctx(ctx).
		Where("source_id", sourceID).
		WhereIn("run_status", []string{SyncStatusPending, SyncStatusRunning}).
		OrderAsc("created_at").Limit(1).Scan(&existing); err != nil {
		return SyncRun{}, err
	}
	if len(existing) > 0 {
		return decodeSyncRun(existing[0]), nil
	}
	// 手动「运行」是让用户强制重新跑一遍:清掉指纹,别因为数据没变就 2 秒跳过。
	// 定时轮询仍保留指纹跳过,避免空转。
	if trigger == SyncTriggerManual {
		clearSyncFingerprint(ctx, sourceID)
	}
	run := SyncRun{
		ID: ids.New(), SourceID: sourceID, TriggerKind: trigger, RunStatus: SyncStatusPending,
		StartedAt: gtime.Now(),
	}
	_, err = dao.DataSourceSyncRun.Ctx(ctx).Data(do.DataSourceSyncRun{
		Id: run.ID, SourceId: sourceID, TriggerKind: trigger, RunStatus: SyncStatusPending,
		Status: 1, CreatedBy: actor.ID, UpdatedBy: actor.ID, DataChanged: 0,
	}).Insert()
	if err != nil {
		return SyncRun{}, err
	}
	return run, nil
}

// RequestSyncByHook 是外部推送入口:只凭数据源自己的 token 触发,不需要登录会话。
func RequestSyncByHook(ctx context.Context, sourceID, token string) (SyncRun, error) {
	row, err := dataRecord[entity.DataSource](dao.DataSource.Ctx(ctx).Where("id", sourceID), "数据源")
	if err != nil {
		return SyncRun{}, err
	}
	var config SourceConfig
	if err = decodeSourceConfig(row.ConfigJson, &config); err != nil {
		return SyncRun{}, err
	}
	// 常量时间比较:token 是从外部传进来的,别让长度和时间差泄漏信息。
	if config.HookToken == "" || subtle.ConstantTimeCompare([]byte(config.HookToken), []byte(token)) != 1 {
		return SyncRun{}, gerror.NewCode(consts.CodeUnauthorized, "推送口令不正确")
	}
	actor := Actor{ID: row.CreatedBy, Admin: true}
	return RequestSync(ctx, actor, sourceID, SyncTriggerHook)
}

// SyncHookToken 返回数据源的推送口令;没有就生成一个。
func SyncHookToken(ctx context.Context, actor Actor, sourceID string) (string, error) {
	source, err := GetSource(ctx, actor, sourceID)
	if err != nil {
		return "", err
	}
	if !source.CanManage {
		return "", gerror.NewCode(consts.CodeForbidden, "只有配置的创建者可以管理推送口令")
	}
	dataWrites.Lock()
	defer dataWrites.Unlock()
	// GetSource 返回的是打码配置,写回必须拿原始文档,否则会把口令/密码一起抹掉。
	config, err := sourceConfigDocument(ctx, sourceID)
	if err != nil {
		return "", err
	}
	if config.HookToken != "" {
		return config.HookToken, nil
	}
	sum := sha256.Sum256([]byte(ids.New() + sourceID + time.Now().String()))
	token := hex.EncodeToString(sum[:])
	config.HookToken = token
	document, err := json.Marshal(config)
	if err != nil {
		return "", err
	}
	_, err = dao.DataSource.Ctx(ctx).Where("id", sourceID).Data(do.DataSource{
		ConfigJson: document, UpdatedBy: actor.ID,
	}).Update()
	if err != nil {
		return "", err
	}
	return token, nil
}

// ListSyncRuns 返回某个数据源的同步记录;sourceID 为空时返回全部可见数据源。
func ListSyncRuns(ctx context.Context, actor Actor, sourceID string, filter ListFilter) ([]SyncRun, int, error) {
	if sourceID != "" {
		if _, err := GetSource(ctx, actor, sourceID); err != nil {
			return nil, 0, err
		}
	}
	model := dao.DataSourceSyncRun.Ctx(ctx)
	if sourceID != "" {
		model = model.Where("source_id", sourceID)
	} else {
		model = model.WhereIn("source_id", visibleSources(ctx, actor).Fields("id"))
	}
	total, err := model.Count()
	if err != nil {
		return nil, 0, err
	}
	page, size := pageBounds(filter.Page, filter.PageSize)
	var rows []entity.DataSourceSyncRun
	if total > 0 {
		err = model.OrderDesc("created_at").OrderDesc("id").Page(page, size).Scan(&rows)
	}
	if err != nil {
		return nil, 0, err
	}
	results, err := dataResources(rows, func(row entity.DataSourceSyncRun) (SyncRun, error) { return decodeSyncRun(row), nil })
	return results, total, err
}

func decodeSyncRun(row entity.DataSourceSyncRun) SyncRun {
	return SyncRun{
		Metadata:        configMetadata(row.CreatedBy, row.UpdatedBy, row.CreatedAt, row.UpdatedAt),
		ID:              row.Id,
		SourceID:        row.SourceId,
		MappingID:       row.MappingId,
		TriggerKind:     row.TriggerKind,
		RunStatus:       row.RunStatus,
		FetchedRows:     row.FetchedRows,
		ProcessedRows:   row.ProcessedRows,
		UpdatedSubjects: row.UpdatedSubjects,
		CreatedSubjects: row.CreatedSubjects,
		UpdatedFields:   row.UpdatedFields,
		SkippedFields:   row.SkippedFields,
		DataChanged:     row.DataChanged == 1,
		Error:           row.Error,
		StartedAt:       row.StartedAt,
		FinishedAt:      row.FinishedAt,
		DurationMs:      row.DurationMs,
	}
}

// ProcessDueSyncs 是调度器入口:先跑完队列里等待的任务,再把到期的数据源排进队列。
// 全部在调用方的 goroutine 里顺序执行,不另起协程。
func ProcessDueSyncs(ctx context.Context) error {
	if err := drainSyncQueue(ctx); err != nil {
		return err
	}
	return enqueueDueSources(ctx)
}

// lockSource 按源加锁:不同数据源的同步互不阻塞,同一个源仍然只有一个写者。
// 跨实例的互斥靠 run 状态抢占(pending→running),这把锁只管单进程内的并发。
var (
	sourceLocksMu sync.Mutex
	sourceLocks   = map[string]*sync.Mutex{}
)

func lockSource(id string) func() {
	sourceLocksMu.Lock()
	lock := sourceLocks[id]
	if lock == nil {
		lock = &sync.Mutex{}
		sourceLocks[id] = lock
	}
	sourceLocksMu.Unlock()
	lock.Lock()
	return lock.Unlock
}

// staleSyncAfter 之后还卡在 running 的记录视为进程中断:置失败,别让之后每轮都复用它。
const staleSyncAfter = 6 * time.Hour

func failStaleSyncs(ctx context.Context) {
	_, _ = dao.DataSourceSyncRun.Ctx(ctx).
		Where("run_status", SyncStatusRunning).
		WhereLT("started_at", gtime.Now().Add(-staleSyncAfter)).
		Data(do.DataSourceSyncRun{
			RunStatus:  SyncStatusFailed,
			Error:      "同步进程中断,本次未正常结束",
			FinishedAt: gtime.Now(),
		}).Update()
}

func drainSyncQueue(ctx context.Context) error {
	failStaleSyncs(ctx)
	var pending []entity.DataSourceSyncRun
	if err := dao.DataSourceSyncRun.Ctx(ctx).
		Where("run_status", SyncStatusPending).
		OrderAsc("created_at").Limit(syncBatch).Scan(&pending); err != nil {
		return err
	}
	for _, row := range pending {
		// 抢占:只有把 pending 改成 running 成功的那个 worker 才执行。
		affected, err := dao.DataSourceSyncRun.Ctx(ctx).
			Where("id", row.Id).Where("run_status", SyncStatusPending).
			Data(do.DataSourceSyncRun{RunStatus: SyncStatusRunning, StartedAt: gtime.Now()}).UpdateAndGetAffected()
		if err != nil || affected == 0 {
			continue
		}
		// 取数与建档可能很久,不能挂在调度任务的 300 秒超时上:
		// 领取后交给独立协程跑完,调度只负责排队。
		go func(runID, sourceID string) {
			// 锁由 runSync 自己按源加,这里不要再套一层(不可重入)。
			_ = runSync(context.WithoutCancel(ctx), runID, sourceID)
		}(row.Id, row.SourceId)
	}
	return nil
}

// enqueueDueSources 找到到期的数据源并排队;next_sync_at 为空表示只手动或推送触发。
func enqueueDueSources(ctx context.Context) error {
	now := gtime.Now()
	var sources []entity.DataSource
	if err := dao.DataSource.Ctx(ctx).
		Where("status", 1).
		WhereNot("source_type", SourceTypeExcel).
		WhereNotNull("next_sync_at").
		WhereLTE("next_sync_at", now).
		OrderAsc("next_sync_at").Limit(syncBatch).Scan(&sources); err != nil {
		return err
	}
	for _, row := range sources {
		actor := Actor{ID: row.CreatedBy, Admin: true}
		// 先把 next_sync_at 推到下一次:即使排队失败,也不会每轮重复扫到同一个源。
		if err := advanceNextSync(ctx, row, actor); err != nil {
			continue
		}
		_, _ = RequestSync(ctx, actor, row.Id, SyncTriggerSchedule)
	}
	return nil
}

func advanceNextSync(ctx context.Context, row entity.DataSource, actor Actor) error {
	var config SourceConfig
	if err := decodeSourceConfig(row.ConfigJson, &config); err != nil {
		return err
	}
	next, err := nextSyncTime(config.Schedule, time.Now())
	if err != nil {
		return err
	}
	_, err = dao.DataSource.Ctx(ctx).Where("id", row.Id).Data(do.DataSource{NextSyncAt: next}).Update()
	return err
}

// nextSyncTime 把数据源的调度配置换算成下次执行时间;manual 返回 nil。
func nextSyncTime(schedule *SyncSchedule, after time.Time) (*gtime.Time, error) {
	if schedule == nil || schedule.Mode == "" || schedule.Mode == "manual" {
		return nil, nil
	}
	parsed, err := schedulersvc.ParseSchedule(schedule.Mode, schedule.IntervalSeconds, schedule.Cron, sourceTimezone)
	if err != nil {
		return nil, configError(err)
	}
	next, err := schedulersvc.NextRun(parsed, after)
	if err != nil {
		return nil, configError(err)
	}
	return gtime.NewFromTime(next), nil
}

// runSync 执行一次原始数据同步:取数 → 写原始数据 → 回写结果;不触发治理与映射。
// 配了时间窗口的源只覆盖窗口内的行,窗口外的历史行原样保留。
func runSync(ctx context.Context, runID, sourceID string) error {
	started := time.Now()
	row, err := dataRecord[entity.DataSource](dao.DataSource.Ctx(ctx).Where("id", sourceID), "数据源")
	if err != nil {
		return finishSync(ctx, runID, started, 0, 0, 0, 0, 0, false, err)
	}
	// 停用后,停用前就已排队的那一轮也不再执行。
	if row.Status != 1 {
		return finishSync(ctx, runID, started, 0, 0, 0, 0, 0, false, errors.New("数据源已停用,本次同步未执行"))
	}
	// 调度没有登录会话,用数据源创建者身份并授予管理员可见性(可信内部调用)。
	actor := Actor{ID: row.CreatedBy, Admin: true}

	// 只锁当前源:大表同步不该挡住其它数据源和配置保存。
	unlock := lockSource(sourceID)
	defer unlock()

	source, err := decodeSource(row, actor)
	if err != nil {
		return finishSync(ctx, runID, started, 0, 0, 0, 0, 0, false, err)
	}
	// decodeSource 会把口令/密码打码;真去连源必须用原始配置。
	if err = decodeSourceConfig(row.ConfigJson, &source.Config); err != nil {
		return finishSync(ctx, runID, started, 0, 0, 0, 0, 0, false, err)
	}

	win := sourceWindow(source, started)
	fullInit := false
	if win != nil {
		// 配了窗口的源第一次成功取到数据前先全量,之后才按窗口增量:
		// 否则首轮只拿到最近一段,历史行永远补不回来。
		hasRaw, countErr := dao.DataRaw.Ctx(ctx).Where("source_id", source.ID).Count()
		if countErr == nil && hasRaw == 0 {
			win, fullInit = nil, true
		}
	}
	var rows []windowRow
	var truncated bool
	var issues []Issue
	rows, truncated, issues, err = FetchRows(ctx, source, win)
	if err != nil {
		return finishSync(ctx, runID, started, 0, 0, 0, 0, 0, false, err)
	}
	for _, issue := range issues {
		if issue.Blocking {
			return finishSync(ctx, runID, started, len(rows), 0, 0, 0, 0, false, errors.New(issue.Message))
		}
	}
	if win != nil {
		// 没取全就不能判「源里删了」,整轮不写。
		if truncated {
			return finishSync(ctx, runID, started, len(rows), 0, 0, 0, 0, false, errors.New("窗口内数据超过单次上限,本次未写入;请缩短同步窗口"))
		}
		// 窗口内没有数据时保持原样:接口抖动返回空不等于源里全删。
		if len(rows) == 0 {
			if err := advanceNextSyncFromSource(ctx, source); err != nil {
				_ = err
			}
			return finishSync(ctx, runID, started, 0, 0, 0, 0, 0, false, nil)
		}
	} else if len(rows) == 0 {
		return finishSync(ctx, runID, started, 0, 0, 0, 0, 0, false, errors.New("接口没有返回数据"))
	}

	// 先把总行数落库,页面才能在写入前显示「0 / 总数」而不是空进度。
	updateSyncProgress(ctx, runID, 0, len(rows), 0, 0, 0, 0)

	// 内容没变就到此为止:原始数据保持现状,只推进下次时间。
	fingerprint := rowsFingerprint(rows)
	if fingerprint == row.LastSyncHash {
		if err := advanceNextSyncFromSource(ctx, source); err != nil {
			_ = err
		}
		return finishSync(ctx, runID, started, len(rows), 0, 0, 0, 0, false, nil)
	}

	if err = dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		return replaceRawRows(ctx, tx, source, actor, rows, win, fullInit)
	}); err != nil {
		return finishSync(ctx, runID, started, len(rows), 0, 0, 0, 0, false, err)
	}

	// 记下这次的数据指纹,下一轮内容相同就跳过重写。
	if _, err = dao.DataSource.Ctx(ctx).Where("id", source.ID).Data(do.DataSource{LastSyncHash: fingerprint}).Update(); err != nil {
		_ = err
	}
	if err = advanceNextSyncFromSource(ctx, source); err != nil {
		// 推进下次时间失败不该抹掉这次同步的成功结果。
		_ = err
	}
	return finishSync(ctx, runID, started, len(rows), 0, 0, 0, 0, true, nil)
}

// replaceRawRows 用本次取到的行替换原始数据。全量模式清空整源;窗口模式只动窗口内、
// 按唯一列命中的行,以及切窗口之前的全量遗留行。
func replaceRawRows(ctx context.Context, tx gdb.TX, source Source, actor Actor, rows []windowRow, win *timeWindow, fullInit bool) error {
	query := dao.DataRaw.Ctx(ctx).TX(tx).Where("source_id", source.ID)
	if win == nil {
		if err := deleteSourceRecordLinks(ctx, tx, source.ID); err != nil {
			return err
		}
		_, err := query.Unscoped().Delete()
		if err != nil {
			return err
		}
	} else {
		var windowIDs []string
		if err := dao.DataRaw.Ctx(ctx).TX(tx).Where("source_id", source.ID).
			Where("(source_time >= ? AND source_time < ?) OR source_time IS NULL OR source_key IS NULL",
				formatWindowTime(win.From, "datetime"), formatWindowTime(win.To, "datetime")).
			Fields("id").Scan(&windowIDs); err != nil {
			return err
		}
		if err := deleteRawRecordLinks(ctx, tx, windowIDs); err != nil {
			return err
		}
		if _, err := query.Where("(source_time >= ? AND source_time < ?) OR source_time IS NULL OR source_key IS NULL",
			formatWindowTime(win.From, "datetime"), formatWindowTime(win.To, "datetime")).Unscoped().Delete(); err != nil {
			return err
		}
		// 时间列被改到窗口外的行,只靠窗口圈不到,得按唯一列再删一次。
		keys := make([]string, 0, len(rows))
		for _, item := range rows {
			keys = append(keys, item.Key)
		}
		for start := 0; start < len(keys); start += 500 {
			end := min(start+500, len(keys))
			var keyIDs []string
			if err := dao.DataRaw.Ctx(ctx).TX(tx).Where("source_id", source.ID).
				WhereIn("source_key", keys[start:end]).Fields("id").Scan(&keyIDs); err != nil {
				return err
			}
			if err := deleteRawRecordLinks(ctx, tx, keyIDs); err != nil {
				return err
			}
			if _, err := dao.DataRaw.Ctx(ctx).TX(tx).Where("source_id", source.ID).
				WhereIn("source_key", keys[start:end]).Unscoped().Delete(); err != nil {
				return err
			}
		}
	}
	for index := range rows {
		cells, err := encodeCells(source.Config, rows[index].Cells)
		if err != nil {
			return err
		}
		rawID := ids.New()
		data := do.DataRaw{
			Id: rawID, SourceId: source.ID, AttrsJson: string(cells),
			Status: 1, CreatedBy: actor.ID, UpdatedBy: actor.ID,
		}
		if win != nil || fullInit {
			data.SourceKey = rows[index].Key
			data.SourceTime = gtime.NewFromTime(rows[index].At)
		}
		if _, err = dao.DataRaw.Ctx(ctx).TX(tx).Data(data).Insert(); err != nil {
			return err
		}
		// 回填主键:治理结束后要按它写这一行的入档结果。
		rows[index].ID = rawID
	}
	return nil
}

// syncGovernedRows 对数据源下每个启用的治理配置跑一遍治理并写档案,
// 同时把每一行原始数据的入档结果记回 data_raw。
// 分批提交:几万行的源也能边跑边看到档案增长,不用等整轮结束。
func syncGovernedRows(ctx context.Context, actor Actor, source Source, rows []map[string]string, rawRows []windowRow, mappingID string, progress func(done, subjects, created, fields, skipped int)) (int, int, int, int, error) {
	pipelines, _, err := ListPipelines(ctx, actor, ListFilter{ParentID: source.ID, PageSize: 100})
	if err != nil {
		markArchiveFailed(rawArchiveStates(len(rows)), err.Error())
		return 0, 0, 0, 0, err
	}
	totalSubjects, totalCreated, totalFields, totalSkipped := 0, 0, 0, 0
	governedAny := false
	var firstErr error
	for start := 0; start < len(rows); start += syncChunkSize {
		end := min(start+syncChunkSize, len(rows))
		chunk := rows[start:end]
		chunkRaw := []windowRow(nil)
		if end <= len(rawRows) {
			chunkRaw = rawRows[start:end]
		}
		states := make([]rowArchive, len(chunk))
		chunkGoverned := false
		for _, pipeline := range pipelines {
			if pipeline.Status != 1 {
				continue
			}
			config, err := getImportConfig(ctx, actor, pipeline.ID)
			if err != nil {
				markArchiveFailed(states, err.Error())
				if firstErr == nil {
					firstErr = err
				}
				continue
			}
			if mappingID != "" {
				filtered := make([]Mapping, 0, 1)
				for _, item := range config.mappings {
					if item.ID == mappingID {
						filtered = append(filtered, item)
					}
				}
				if len(filtered) == 0 {
					continue
				}
				config.mappings = filtered
			}
			chunkGoverned = true
			governedAny = true
			governed, issues, err := GovernRows(source.Config, pipeline.Steps, pipeline.Output, chunk)
			applyArchiveIssues(states, issues)
			if err != nil {
				markArchiveFailed(states, err.Error())
				if firstErr == nil {
					firstErr = err
				}
				continue
			}
			blocking := ""
			for _, issue := range issues {
				if issue.Blocking && blocking == "" {
					blocking = issue.Message
				}
			}
			if blocking != "" {
				markArchiveFailed(states, blocking)
				if firstErr == nil {
					firstErr = errors.New(blocking)
				}
				continue
			}
			subjects, created, fields, skipped, previewIssues, written, err := commitGoverned(ctx, actor, config, chunkRaw, governed, source.Name)
			applyArchiveIssues(states, previewIssues)
			if err != nil {
				markArchiveFailed(states, err.Error())
				if firstErr == nil {
					firstErr = err
				}
				continue
			}
			for row, count := range written {
				if row >= 1 && row <= len(states) {
					states[row-1].Written += count
				}
			}
			totalSubjects += subjects
			totalCreated += created
			totalFields += fields
			totalSkipped += skipped
		}
		updateArchiveStates(ctx, chunkRaw, states, chunkGoverned)
		if progress != nil {
			progress(end, totalSubjects, totalCreated, totalFields, totalSkipped)
		}
		if firstErr != nil && totalFields == 0 {
			return 0, 0, 0, 0, firstErr
		}
	}
	if !governedAny && firstErr == nil {
		firstErr = gerror.NewCode(consts.CodeConflict, "请先为该数据源建立并启用数据治理配置与数据映射")
	}
	if firstErr != nil && totalFields == 0 {
		return 0, 0, 0, 0, firstErr
	}
	return totalSubjects, totalCreated, totalFields, totalSkipped, nil
}

// syncChunkSize 是一批提交的行数:越小档案出现得越快,事务开销越高。
const syncChunkSize = 500

// commitGoverned 在一个事务内算出变更并写档案,与人工导入走同一套落库逻辑。
// 返回的 issues 用于判定每一行原始数据的入档结果,written 是每行实际写入的字段数。
func commitGoverned(ctx context.Context, actor Actor, config importConfig, rawRows []windowRow, rows []GovernedRow, fileName string) (int, int, int, int, []Issue, map[int]int, error) {
	var result ImportResult
	skipped := 0
	var previewIssues []Issue
	written := map[int]int{}
	for index := range rows {
		if index < len(rawRows) {
			rows[index].RawRecordID = rawRows[index].ID
		}
	}
	err := dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		subjects, err := importSubjects(ctx, tx, config.mappings)
		if err != nil {
			return err
		}
		changes, links, issues, _ := computeMatch(fileName, config.source, config.pipeline, config.mappings, subjects, rows)
		previewIssues = issues
		for _, issue := range issues {
			if issue.Blocking {
				return errors.New(issue.Message)
			}
			// 类型不符与取值冲突会静默丢掉写入,计数让用户知道有值没落库。
			if issue.Code == "type_mismatch" || issue.Code == "field_conflict" {
				skipped++
			}
		}
		for _, change := range changes {
			written[change.Source.Row]++
		}
		if err = replaceSubjectRecordLinks(ctx, tx, actor, linkMappingIDs(config.mappings), rawIDsOf(rawRows), links); err != nil {
			return err
		}
		if len(changes) == 0 {
			return nil
		}
		result, err = commitImportChanges(ctx, tx, actor, config.pipeline.Output, changes, subjects)
		return err
	})
	if err != nil {
		return 0, 0, 0, 0, nil, nil, err
	}
	return result.UpdatedSubjects, result.CreatedSubjects, result.UpdatedFields, skipped, previewIssues, written, nil
}

// 入档状态只回答「这条数据在不在档案里」;为什么没进去由 reason/message 说明。
const (
	archiveDone    = "done"
	archivePartial = "partial"
	archiveSkipped = "skipped"
	archiveFailed  = "failed"
	archivePending = "pending"
)

// rowArchive 是某一行原始数据在本次同步里的结果汇总。
type rowArchive struct {
	Written int
	Failed  string
	Notes   []Issue
}

func rawArchiveStates(size int) []rowArchive {
	return make([]rowArchive, size)
}

func applyArchiveIssues(states []rowArchive, issues []Issue) {
	for _, issue := range issues {
		if issue.Row < 1 || issue.Row > len(states) || issue.Blocking {
			continue
		}
		states[issue.Row-1].Notes = append(states[issue.Row-1].Notes, issue)
	}
}

func markArchiveFailed(states []rowArchive, message string) {
	for index := range states {
		if states[index].Failed == "" {
			states[index].Failed = message
		}
	}
}

// archivePartialCodes 是会让「已入档」变成「部分入档」的字段级问题。
var archivePartialCodes = map[string]bool{
	"empty_input": true, "invalid_input": true, "type_mismatch": true, "field_missing": true,
	"target_exists": true, "target_filled": true, "field_conflict": true,
}

// archiveNoteOrder 决定多条原因里先显示哪一条:越靠前越能解释「为什么没写」。
var archiveNoteOrder = []string{
	"subject_not_found", "ambiguous_subject", "empty_input", "invalid_input", "type_mismatch",
	"field_missing", "target_exists", "target_filled", "field_conflict",
}

func archiveReasonOf(issue Issue) (string, string) {
	switch issue.Code {
	case "subject_not_found":
		return "no_match", "未匹配到档案"
	case "ambiguous_subject":
		return "multi_match", "匹配到多份档案，无法确定写哪份"
	case "empty_input":
		return "no_value", "来源字段为空"
	case "invalid_input":
		return "invalid_input", issue.Message
	case "type_mismatch":
		return "type_mismatch", "字段类型与档案不符"
	case "field_missing", "target_exists", "target_filled":
		return "field_missing", "档案里没有可写的字段"
	case "field_conflict":
		return "value_conflict", "同一字段有多个不同取值"
	default:
		return "other", issue.Message
	}
}

// bestArchiveNote 按固定顺序挑一条最能解释原因的问题。
func bestArchiveNote(notes []Issue, onlyPartial bool) (Issue, bool) {
	for _, code := range archiveNoteOrder {
		for _, note := range notes {
			if note.Code != code {
				continue
			}
			if onlyPartial && !archivePartialCodes[code] {
				continue
			}
			return note, true
		}
	}
	return Issue{}, false
}

func (state rowArchive) outcome(hasPipeline bool) (string, string, string) {
	if state.Written > 0 {
		if note, ok := bestArchiveNote(state.Notes, true); ok {
			reason, message := archiveReasonOf(note)
			return archivePartial, reason, message
		}
		if state.Failed != "" {
			return archivePartial, "run_error", state.Failed
		}
		return archiveDone, "", ""
	}
	if state.Failed != "" {
		return archiveFailed, "run_error", state.Failed
	}
	if !hasPipeline {
		return archivePending, "no_config", "没有启用的治理或映射"
	}
	if note, ok := bestArchiveNote(state.Notes, false); ok {
		reason, message := archiveReasonOf(note)
		return archiveSkipped, reason, message
	}
	for _, note := range state.Notes {
		if note.Code == "same_value" {
			return archiveDone, "", "本次无变化"
		}
	}
	return archiveSkipped, "no_value", "没有写入任何字段"
}

type archiveStateKey struct {
	status  string
	reason  string
	message string
}

// updateArchiveStates 把入档结果按状态分组写回原始数据行。
func updateArchiveStates(ctx context.Context, rows []windowRow, states []rowArchive, hasPipeline bool) {
	if len(rows) == 0 || len(rows) != len(states) {
		return
	}
	groups := map[archiveStateKey][]string{}
	for index := range rows {
		if rows[index].ID == "" {
			continue
		}
		status, reason, message := states[index].outcome(hasPipeline)
		key := archiveStateKey{status: status, reason: reason, message: truncateRunes(message, 255)}
		groups[key] = append(groups[key], rows[index].ID)
	}
	now := gtime.Now().Time.Format("2006-01-02 15:04:05")
	for key, ids := range groups {
		archiveJSON, err := json.Marshal(RawArchive{
			Status: key.status, Reason: key.reason, Message: key.message, At: now,
		})
		if err != nil {
			continue
		}
		for start := 0; start < len(ids); start += 500 {
			end := min(start+500, len(ids))
			_, _ = dao.DataRaw.Ctx(ctx).WhereIn("id", ids[start:end]).Data(g.Map{
				"archive_json": string(archiveJSON),
			}).Update()
		}
	}
}

func advanceNextSyncFromSource(ctx context.Context, source Source) error {
	next, err := nextSyncTime(source.Config.Schedule, time.Now())
	if err != nil {
		return err
	}
	_, err = dao.DataSource.Ctx(ctx).Where("id", source.ID).Data(do.DataSource{NextSyncAt: next}).Update()
	return err
}

// updateSyncProgress 分批回写进度,让运行中的记录能看到已处理多少行。
func updateSyncProgress(ctx context.Context, runID string, done, total, subjects, created, fields, skipped int) {
	_, _ = dao.DataSourceSyncRun.Ctx(context.WithoutCancel(ctx)).Where("id", runID).Data(do.DataSourceSyncRun{
		FetchedRows: total, ProcessedRows: done,
		UpdatedSubjects: subjects, CreatedSubjects: created,
		UpdatedFields: fields, SkippedFields: skipped,
	}).Update()
}

// finishSync 回写运行记录。changed 表示这次同步的数据与上次不同。
func finishSync(ctx context.Context, runID string, started time.Time, fetched, subjects, created, fields, skipped int, changed bool, runErr error) error {
	now := gtime.Now()
	status, message := SyncStatusSuccess, ""
	if runErr != nil {
		status = SyncStatusFailed
		message = truncateRunes(runErr.Error(), 1000)
	}
	dataChanged := 0
	if changed {
		dataChanged = 1
	}
	// 即使调用方 context 已取消,也要把结果落库,别让任务卡在 running。
	// 成功时全部行都已处理;失败时保留最后一次分批进度,不要倒回 0。
	result := do.DataSourceSyncRun{
		RunStatus: status, FetchedRows: fetched,
		UpdatedSubjects: subjects, CreatedSubjects: created, UpdatedFields: fields, SkippedFields: skipped, Error: message,
		DataChanged: dataChanged,
		FinishedAt:  now, DurationMs: int(time.Since(started).Milliseconds()),
	}
	if runErr == nil {
		result.ProcessedRows = fetched
	}
	_, updateErr := dao.DataSourceSyncRun.Ctx(context.WithoutCancel(ctx)).Where("id", runID).Data(result).Update()
	if updateErr != nil {
		return updateErr
	}
	return runErr
}

// clearSyncFingerprint 配置或治理变了就必须重跑一轮:源里的数据没变,
// 档案也要按新配置重新写过。
func clearSyncFingerprint(ctx context.Context, sourceID string) {
	if sourceID == "" {
		return
	}
	_, _ = dao.DataSource.Ctx(ctx).Where("id", sourceID).Update(g.Map{"last_sync_hash": nil})
}

// encodeCells 只保留数据源有效列,空值也写入(原始数据是落地层,保留形状)。
func encodeCells(config SourceConfig, cells map[string]string) ([]byte, error) {
	return json.Marshal(normalizeCells(config, cells))
}

func decodeSourceConfig(text string, config *SourceConfig) error {
	if strings.TrimSpace(text) == "" {
		return nil
	}
	return json.Unmarshal([]byte(text), config)
}

// rowsFingerprint 用取回的行内容判断源里有没有变化。先按行排序再拼接,
// 分页顺序或查询顺序变了不算变化。
func rowsFingerprint(rows []windowRow) string {
	lines := make([]string, 0, len(rows))
	for _, item := range rows {
		keys := make([]string, 0, len(item.Cells))
		for key := range item.Cells {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		var line strings.Builder
		line.WriteString(item.Key)
		for _, key := range keys {
			line.WriteString("\x1f")
			line.WriteString(key)
			line.WriteString("\x1e")
			line.WriteString(item.Cells[key])
		}
		lines = append(lines, line.String())
	}
	sort.Strings(lines)
	sum := sha256.Sum256([]byte(strings.Join(lines, "\x1d")))
	return hex.EncodeToString(sum[:])
}

