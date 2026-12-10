// mock-people 是 data_test_people 的测试数据服务:
// 每分钟往表里插一条随机数据,并提供接口数据源可直接对接的查询接口。
//
//	go run ./mock/data-test-people -dsn 'user:pass@tcp(127.0.0.1:3306)/stack_tpl_go?parseTime=true&loc=Local'
//
// 数据源配置示例: 地址 http://127.0.0.1:18084/people, 数据路径 data.rows,
// 页码参数 page, 每页条数参数 pageSize, 开始时间参数 startTime, 结束时间参数 endTime,
// 时间字段 updated_at, 唯一字段 id。
package main

import (
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	_ "github.com/go-sql-driver/mysql"
)

const table = "data_test_people"

func main() {
	addr := flag.String("addr", envOr("MOCK_ADDR", ":18084"), "监听地址")
	dsn := flag.String("dsn", os.Getenv("MOCK_DSN"), "MySQL 连接串")
	every := flag.Duration("every", time.Minute, "自动写入间隔")
	flag.Parse()
	if *dsn == "" {
		log.Fatal("缺少数据库连接串:用 -dsn 或环境变量 MOCK_DSN 提供，例如 'user:pass@tcp(127.0.0.1:3306)/stack_tpl_go?parseTime=true&loc=Local'")
	}
	db, err := sql.Open("mysql", *dsn)
	if err != nil {
		log.Fatal(err)
	}
	db.SetMaxOpenConns(4)
	if err = db.Ping(); err != nil {
		log.Fatalf("连接数据库失败: %v", err)
	}

	go func() {
		ticker := time.NewTicker(*every)
		defer ticker.Stop()
		for now := range ticker.C {
			if _, err := insertPeople(db, now, 1); err != nil {
				log.Printf("定时写入失败: %v", err)
			}
		}
	}()

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		var count int
		_ = db.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&count)
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "rows": count})
	})
	// MOCK_DELAY_MS 给每个取数请求加延迟,用来模拟「同步还没跑完下一轮就到期」。
	delay, _ := strconv.Atoi(os.Getenv("MOCK_DELAY_MS"))
	handler := peopleHandler(db)
	if delay > 0 {
		inner := handler
		handler = func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(time.Duration(delay) * time.Millisecond)
			inner(w, r)
		}
	}
	mux.HandleFunc("/people", handler)
	// 根路径也返回同一批数据:数据源地址只填到端口也能试调。
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		handler(w, r)
	})
	mux.HandleFunc("/admin/tick", func(w http.ResponseWriter, r *http.Request) {
		count, _ := strconv.Atoi(r.URL.Query().Get("count"))
		if count < 1 || count > 100 {
			count = 1
		}
		written, err := insertPeople(db, time.Now(), count)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"written": written})
	})

	log.Printf("mock-people 监听 %s,每 %s 往 %s 写 1 条", *addr, *every, table)
	log.Fatal(http.ListenAndServe(*addr, mux))
}

type person struct {
	Name       string
	Phone      string
	IDCard     string
	HouseCode  string
	Address    string
	Street     string
	Occupation string
	Registered time.Time
}

func insertPeople(db *sql.DB, now time.Time, count int) (int, error) {
	written := 0
	for i := 0; i < count; i++ {
		item := randomPerson(now)
		_, err := db.Exec(
			"INSERT INTO "+table+" (name, phone, id_card, house_code, address, street, occupation, registered, updated_at) VALUES (?,?,?,?,?,?,?,?,?)",
			item.Name, item.Phone, item.IDCard, item.HouseCode, item.Address, item.Street, item.Occupation,
			item.Registered.Format(time.DateTime), now.Format(time.DateTime),
		)
		if err != nil {
			return written, err
		}
		written++
	}
	return written, nil
}

// gofakeit v7 没有中文语料,随机数仍用它,中文词从固定小词表里取。
var (
	surnames = []string{"王", "李", "张", "刘", "陈", "杨", "黄", "赵", "吴", "周", "徐", "孙", "马", "朱", "胡", "郭", "何", "高", "林", "罗"}
	given    = []string{"伟", "芳", "娜", "秀敏", "静", "丽", "强", "磊", "军", "洋", "勇", "艳", "杰", "娟", "涛", "明", "超", "霞", "平", "刚", "桂英", "华", "建国", "志明", "文静", "浩然", "宇航", "雨轩", "嘉怡", "子涵"}
	streets  = []string{"七宝镇", "莘庄镇", "梅陇镇", "虹桥镇", "马桥镇", "吴泾镇", "华漕镇", "浦江镇", "江川路街道", "新虹街道", "古美路街道", "浦锦街道"}
	roads    = []string{"七莘路", "沪闵路", "都市路", "莘松路", "吴中路", "虹梅南路", "浦星公路", "申长路", "兰坪路", "浦鸥路"}
	jobs     = []string{"工程师", "教师", "医生", "公务员", "退休", "学生", "会计", "销售", "司机", "厨师"}
)

func randomPerson(now time.Time) person {
	name := pick(surnames) + pick(given)
	letter := string(rune('A' + gofakeit.IntRange(0, 5)))
	return person{
		Name:       name,
		Phone:      fmt.Sprintf("1%d%09d", gofakeit.IntRange(3, 9), gofakeit.IntRange(0, 999999999)),
		IDCard:     fmt.Sprintf("310112%s%03d%d", now.AddDate(0, 0, -gofakeit.IntRange(20*365, 60*365)).Format("20060102"), gofakeit.IntRange(0, 999), gofakeit.IntRange(0, 9)),
		HouseCode:  fmt.Sprintf("%s-%d", letter, gofakeit.IntRange(101, 999)),
		Street:     pick(streets),
		Address:    fmt.Sprintf("%s%s%d号", pick(streets), pick(roads), gofakeit.IntRange(1, 500)),
		Occupation: pick(jobs),
		Registered: now.AddDate(0, 0, -gofakeit.IntRange(0, 1500)),
	}
}

func pick(pool []string) string {
	return pool[gofakeit.IntRange(0, len(pool)-1)]
}

func peopleHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		// delay 毫秒:测试长同步用,不影响数据源配置。
		if millis, err := strconv.Atoi(query.Get("delay")); err == nil && millis > 0 && millis <= 10000 {
			time.Sleep(time.Duration(millis) * time.Millisecond)
		}
		page := intParam(query, 1, "page", "pageNum", "pageNo", "current", "pageIndex")
		if page < 1 {
			page = 1
		}
		size := intParam(query, 20, "pageSize", "size", "limit")
		if size < 1 || size > 1000 {
			size = 20
		}
		where := "WHERE 1=1"
		args := make([]any, 0, 2)
		// 时间窗口按 updated_at 过滤,和数据源的窗口增量对得上。
		if text := firstParam(query, "startTime", "start", "beginTime", "from"); text != "" {
			if at, ok := parseTime(text); ok {
				where += " AND updated_at >= ?"
				args = append(args, at.Format(time.DateTime))
			}
		}
		if text := firstParam(query, "endTime", "end", "finishTime", "to"); text != "" {
			if at, ok := parseTime(text); ok {
				where += " AND updated_at <= ?"
				args = append(args, at.Format(time.DateTime))
			}
		}
		var total int
		if err := db.QueryRow("SELECT COUNT(*) FROM "+table+" "+where, args...).Scan(&total); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		rows, err := db.Query(
			"SELECT id, name, phone, id_card, house_code, address, street, occupation, registered, updated_at FROM "+
				table+" "+where+" ORDER BY updated_at, id LIMIT ? OFFSET ?",
			append(args, size, (page-1)*size)...,
		)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		defer rows.Close()
		items := make([]map[string]any, 0, size)
		for rows.Next() {
			var (
				id                 int64
				name, phone        string
				idCard, houseCode  string
				address, street    string
				occupation         string
				registered, update time.Time
			)
			if err = rows.Scan(&id, &name, &phone, &idCard, &houseCode, &address, &street, &occupation, &registered, &update); err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
				return
			}
			items = append(items, map[string]any{
				"id": id, "name": name, "phone": phone, "id_card": idCard, "house_code": houseCode,
				"address": address, "street": street, "occupation": occupation,
				"registered": registered.Format(time.DateTime), "updated_at": update.Format(time.DateTime),
			})
		}
		if err = rows.Err(); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"data": map[string]any{"rows": items, "total": total, "page": page, "pageSize": size},
		})
	}
}

func intParam(query map[string][]string, fallback int, names ...string) int {
	text := firstParam(query, names...)
	if text == "" {
		return fallback
	}
	value, err := strconv.Atoi(text)
	if err != nil {
		return fallback
	}
	return value
}

func firstParam(query map[string][]string, names ...string) string {
	for _, name := range names {
		if values := query[name]; len(values) > 0 && values[0] != "" {
			return values[0]
		}
	}
	return ""
}

func parseTime(text string) (time.Time, bool) {
	if seconds, err := strconv.ParseInt(text, 10, 64); err == nil {
		if seconds > 1e12 { // 毫秒时间戳
			return time.UnixMilli(seconds), true
		}
		return time.Unix(seconds, 0), true
	}
	for _, layout := range []string{time.DateTime, time.DateOnly, time.RFC3339} {
		if at, err := time.ParseInLocation(layout, text, time.Local); err == nil {
			return at, true
		}
	}
	return time.Time{}, false
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
