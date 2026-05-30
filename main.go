package main

import (
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

func main() {
	port := flag.Int("port", 6300, "server port")
	flag.Parse()

	var err error
	db, err = initDB("shooting_range.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	mux := http.NewServeMux()
	fs := http.FileServer(http.Dir("static"))

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" || r.URL.Path == "/students" || r.URL.Path == "/sessions" || r.URL.Path == "/ammo" || r.URL.Path == "/trend" {
			http.ServeFile(w, r, "static/index.html")
			return
		}
		fs.ServeHTTP(w, r)
	})

	mux.HandleFunc("/api/dashboard", handleDashboard)
	mux.HandleFunc("/api/students", handleStudents)
	mux.HandleFunc("/api/students/", handleStudentByID)
	mux.HandleFunc("/api/sessions", handleSessions)
	mux.HandleFunc("/api/sessions/", handleSessionByID)
	mux.HandleFunc("/api/ammo", handleAmmo)
	mux.HandleFunc("/api/ammo/", handleAmmoByID)
	mux.HandleFunc("/api/trend/", handleTrend)

	addr := fmt.Sprintf(":%d", *port)
	log.Printf("射击训练场管理系统启动于 http://localhost%s", addr)
	log.Fatal(http.ListenAndServe(addr, corsMiddleware(mux)))
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func initDB(dbPath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", dbPath+"?_journal_mode=WAL&_foreign_keys=1")
	if err != nil {
		return nil, err
	}

	schema := `
	CREATE TABLE IF NOT EXISTS students (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		nickname TEXT NOT NULL,
		id_last_four TEXT NOT NULL CHECK(length(id_last_four) = 4),
		license_type TEXT NOT NULL CHECK(license_type IN ('competitive', 'hunting', 'none')),
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	CREATE TABLE IF NOT EXISTS ammo (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		caliber TEXT NOT NULL UNIQUE,
		stock INTEGER NOT NULL DEFAULT 0 CHECK(stock >= 0),
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	CREATE TABLE IF NOT EXISTS sessions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		student_id INTEGER NOT NULL,
		date TEXT NOT NULL,
		firearm_model TEXT NOT NULL,
		target_number INTEGER NOT NULL,
		rounds INTEGER NOT NULL CHECK(rounds > 0),
		ammo_used INTEGER NOT NULL CHECK(ammo_used > 0),
		avg_score REAL NOT NULL CHECK(avg_score >= 0 AND avg_score <= 10.0),
		caliber TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE
	);
	INSERT OR IGNORE INTO ammo (caliber, stock) VALUES ('5.56mm', 500);
	INSERT OR IGNORE INTO ammo (caliber, stock) VALUES ('7.62mm', 300);
	INSERT OR IGNORE INTO ammo (caliber, stock) VALUES ('9mm', 200);
	INSERT OR IGNORE INTO ammo (caliber, stock) VALUES ('.45 ACP', 100);
	INSERT OR IGNORE INTO ammo (caliber, stock) VALUES ('.308 Win', 80);
	`

	_, err = db.Exec(schema)
	if err != nil {
		return nil, fmt.Errorf("初始化数据库失败: %w", err)
	}
	return db, nil
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func handleDashboard(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, 405, "方法不允许")
		return
	}

	var totalStudents, monthlySessions, totalAmmoStock int
	db.QueryRow("SELECT COUNT(*) FROM students").Scan(&totalStudents)
	db.QueryRow("SELECT COUNT(*) FROM sessions WHERE strftime('%Y-%m', date) = strftime('%Y-%m', 'now')").Scan(&monthlySessions)
	db.QueryRow("SELECT COALESCE(SUM(stock), 0) FROM ammo").Scan(&totalAmmoStock)

	rows, err := db.Query("SELECT id, caliber, stock FROM ammo WHERE stock < 50")
	if err != nil {
		writeError(w, 500, "查询警告数据失败")
		return
	}
	defer rows.Close()

	type AmmoWarning struct {
		ID      int    `json:"id"`
		Caliber string `json:"caliber"`
		Stock   int    `json:"stock"`
	}
	var warnings []AmmoWarning
	for rows.Next() {
		var a AmmoWarning
		rows.Scan(&a.ID, &a.Caliber, &a.Stock)
		warnings = append(warnings, a)
	}
	if warnings == nil {
		warnings = []AmmoWarning{}
	}

	writeJSON(w, 200, map[string]interface{}{
		"total_students":   totalStudents,
		"monthly_sessions": monthlySessions,
		"total_ammo_stock": totalAmmoStock,
		"warnings":         warnings,
	})
}

func handleStudents(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		rows, err := db.Query("SELECT id, nickname, id_last_four, license_type, created_at FROM students ORDER BY id DESC")
		if err != nil {
			writeError(w, 500, "查询学员失败")
			return
		}
		defer rows.Close()

		type Student struct {
			ID         int    `json:"id"`
			Nickname   string `json:"nickname"`
			IDLastFour string `json:"id_last_four"`
			LicenseType string `json:"license_type"`
			CreatedAt  string `json:"created_at"`
		}
		var students []Student
		for rows.Next() {
			var s Student
			rows.Scan(&s.ID, &s.Nickname, &s.IDLastFour, &s.LicenseType, &s.CreatedAt)
			students = append(students, s)
		}
		if students == nil {
			students = []Student{}
		}
		writeJSON(w, 200, students)

	case http.MethodPost:
		var input struct {
			Nickname    string `json:"nickname"`
			IDLastFour  string `json:"id_last_four"`
			LicenseType string `json:"license_type"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			writeError(w, 400, "请求格式错误")
			return
		}
		if input.Nickname == "" || len(input.IDLastFour) != 4 || !isValidLicense(input.LicenseType) {
			writeError(w, 400, "参数校验失败：昵称不能为空、证件号后四位必须4位、许可类型无效")
			return
		}

		result, err := db.Exec("INSERT INTO students (nickname, id_last_four, license_type) VALUES (?, ?, ?)",
			input.Nickname, input.IDLastFour, input.LicenseType)
		if err != nil {
			writeError(w, 500, "新增学员失败")
			return
		}
		id, _ := result.LastInsertId()
		writeJSON(w, 201, map[string]interface{}{"id": id, "nickname": input.Nickname, "id_last_four": input.IDLastFour, "license_type": input.LicenseType})

	default:
		writeError(w, 405, "方法不允许")
	}
}

func handleStudentByID(w http.ResponseWriter, r *http.Request) {
	id, err := extractID(r.URL.Path, "/api/students/")
	if err != nil {
		writeError(w, 400, "无效的学员ID")
		return
	}

	switch r.Method {
	case http.MethodPut:
		var input struct {
			Nickname    string `json:"nickname"`
			IDLastFour  string `json:"id_last_four"`
			LicenseType string `json:"license_type"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			writeError(w, 400, "请求格式错误")
			return
		}
		if input.Nickname == "" || len(input.IDLastFour) != 4 || !isValidLicense(input.LicenseType) {
			writeError(w, 400, "参数校验失败")
			return
		}

		_, err := db.Exec("UPDATE students SET nickname=?, id_last_four=?, license_type=? WHERE id=?",
			input.Nickname, input.IDLastFour, input.LicenseType, id)
		if err != nil {
			writeError(w, 500, "更新学员失败")
			return
		}
		writeJSON(w, 200, map[string]interface{}{"id": id, "nickname": input.Nickname, "id_last_four": input.IDLastFour, "license_type": input.LicenseType})

	case http.MethodDelete:
		_, err := db.Exec("DELETE FROM students WHERE id=?", id)
		if err != nil {
			writeError(w, 500, "删除学员失败")
			return
		}
		writeJSON(w, 200, map[string]string{"message": "删除成功"})

	default:
		writeError(w, 405, "方法不允许")
	}
}

func handleSessions(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		rows, err := db.Query(`
			SELECT s.id, s.student_id, st.nickname, s.date, s.firearm_model, 
			       s.target_number, s.rounds, s.ammo_used, s.avg_score, s.caliber, s.created_at
			FROM sessions s JOIN students st ON s.student_id = st.id
			ORDER BY s.date DESC, s.id DESC`)
		if err != nil {
			writeError(w, 500, "查询训练记录失败")
			return
		}
		defer rows.Close()

		type Session struct {
			ID             int     `json:"id"`
			StudentID      int     `json:"student_id"`
			StudentNickname string `json:"student_nickname"`
			Date           string  `json:"date"`
			FirearmModel   string  `json:"firearm_model"`
			TargetNumber   int     `json:"target_number"`
			Rounds         int     `json:"rounds"`
			AmmoUsed       int     `json:"ammo_used"`
			AvgScore       float64 `json:"avg_score"`
			Caliber        string  `json:"caliber"`
			CreatedAt      string  `json:"created_at"`
		}
		var sessions []Session
		for rows.Next() {
			var s Session
			rows.Scan(&s.ID, &s.StudentID, &s.StudentNickname, &s.Date, &s.FirearmModel,
				&s.TargetNumber, &s.Rounds, &s.AmmoUsed, &s.AvgScore, &s.Caliber, &s.CreatedAt)
			sessions = append(sessions, s)
		}
		if sessions == nil {
			sessions = []Session{}
		}
		writeJSON(w, 200, sessions)

	case http.MethodPost:
		var input struct {
			StudentID    int     `json:"student_id"`
			Date         string  `json:"date"`
			FirearmModel string  `json:"firearm_model"`
			TargetNumber int     `json:"target_number"`
			Rounds       int     `json:"rounds"`
			AmmoUsed     int     `json:"ammo_used"`
			AvgScore     float64 `json:"avg_score"`
			Caliber      string  `json:"caliber"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			writeError(w, 400, "请求格式错误")
			return
		}

		if input.StudentID <= 0 || input.Date == "" || input.FirearmModel == "" ||
			input.TargetNumber <= 0 || input.Rounds <= 0 || input.AmmoUsed <= 0 ||
			input.AvgScore < 0 || input.AvgScore > 10.0 || input.Caliber == "" {
			writeError(w, 400, "参数校验失败：平均环数必须在0-10之间，其他字段不能为空")
			return
		}

		tx, err := db.Begin()
		if err != nil {
			writeError(w, 500, "启动事务失败")
			return
		}
		defer tx.Rollback()

		var currentStock int
		err = tx.QueryRow("SELECT stock FROM ammo WHERE caliber=?", input.Caliber).Scan(&currentStock)
		if err != nil {
			if err == sql.ErrNoRows {
				writeError(w, 400, "未找到口径为 "+input.Caliber+" 的弹药库存")
				return
			}
			writeError(w, 500, "查询弹药库存失败")
			return
		}
		if currentStock < input.AmmoUsed {
			writeError(w, 400, fmt.Sprintf("弹药库存不足：当前库存 %d 发，需要 %d 发", currentStock, input.AmmoUsed))
			return
		}

		_, err = tx.Exec("UPDATE ammo SET stock = stock - ? WHERE caliber = ?", input.AmmoUsed, input.Caliber)
		if err != nil {
			writeError(w, 500, "扣减弹药库存失败")
			return
		}

		result, err := tx.Exec(`INSERT INTO sessions (student_id, date, firearm_model, target_number, rounds, ammo_used, avg_score, caliber)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			input.StudentID, input.Date, input.FirearmModel, input.TargetNumber,
			input.Rounds, input.AmmoUsed, input.AvgScore, input.Caliber)
		if err != nil {
			writeError(w, 500, "新增训练记录失败")
			return
		}

		if err := tx.Commit(); err != nil {
			writeError(w, 500, "提交事务失败")
			return
		}

		id, _ := result.LastInsertId()
		writeJSON(w, 201, map[string]interface{}{
			"id": id, "student_id": input.StudentID, "date": input.Date,
			"firearm_model": input.FirearmModel, "target_number": input.TargetNumber,
			"rounds": input.Rounds, "ammo_used": input.AmmoUsed,
			"avg_score": input.AvgScore, "caliber": input.Caliber,
		})

	default:
		writeError(w, 405, "方法不允许")
	}
}

func handleSessionByID(w http.ResponseWriter, r *http.Request) {
	id, err := extractID(r.URL.Path, "/api/sessions/")
	if err != nil {
		writeError(w, 400, "无效的训练记录ID")
		return
	}

	if r.Method == http.MethodDelete {
		tx, err := db.Begin()
		if err != nil {
			writeError(w, 500, "启动事务失败")
			return
		}
		defer tx.Rollback()

		var ammoUsed int
		var caliber string
		err = tx.QueryRow("SELECT ammo_used, caliber FROM sessions WHERE id=?", id).Scan(&ammoUsed, &caliber)
		if err != nil {
			if err == sql.ErrNoRows {
				writeError(w, 404, "训练记录不存在")
				return
			}
			writeError(w, 500, "查询训练记录失败")
			return
		}

		_, err = tx.Exec("UPDATE ammo SET stock = stock + ? WHERE caliber = ?", ammoUsed, caliber)
		if err != nil {
			writeError(w, 500, "恢复弹药库存失败")
			return
		}

		_, err = tx.Exec("DELETE FROM sessions WHERE id=?", id)
		if err != nil {
			writeError(w, 500, "删除训练记录失败")
			return
		}

		if err := tx.Commit(); err != nil {
			writeError(w, 500, "提交事务失败")
			return
		}
		writeJSON(w, 200, map[string]string{"message": "删除成功，弹药已归还库存"})
	} else {
		writeError(w, 405, "方法不允许")
	}
}

func handleAmmo(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		rows, err := db.Query("SELECT id, caliber, stock, created_at FROM ammo ORDER BY caliber")
		if err != nil {
			writeError(w, 500, "查询弹药库存失败")
			return
		}
		defer rows.Close()

		type AmmoItem struct {
			ID        int    `json:"id"`
			Caliber   string `json:"caliber"`
			Stock     int    `json:"stock"`
			Warning   bool   `json:"warning"`
			CreatedAt string `json:"created_at"`
		}
		var items []AmmoItem
		for rows.Next() {
			var a AmmoItem
			rows.Scan(&a.ID, &a.Caliber, &a.Stock, &a.CreatedAt)
			a.Warning = a.Stock < 50
			items = append(items, a)
		}
		if items == nil {
			items = []AmmoItem{}
		}
		writeJSON(w, 200, items)

	case http.MethodPost:
		var input struct {
			Caliber string `json:"caliber"`
			Stock   int    `json:"stock"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			writeError(w, 400, "请求格式错误")
			return
		}
		if input.Caliber == "" || input.Stock < 0 {
			writeError(w, 400, "口径不能为空，库存不能为负")
			return
		}

		result, err := db.Exec("INSERT INTO ammo (caliber, stock) VALUES (?, ?)", input.Caliber, input.Stock)
		if err != nil {
			writeError(w, 400, "新增弹药类型失败，口径可能已存在")
			return
		}
		id, _ := result.LastInsertId()
		writeJSON(w, 201, map[string]interface{}{"id": id, "caliber": input.Caliber, "stock": input.Stock})

	default:
		writeError(w, 405, "方法不允许")
	}
}

func handleAmmoByID(w http.ResponseWriter, r *http.Request) {
	id, err := extractID(r.URL.Path, "/api/ammo/")
	if err != nil {
		writeError(w, 400, "无效的弹药ID")
		return
	}

	switch r.Method {
	case http.MethodPut:
		var input struct {
			StockDelta int `json:"stock_delta"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			writeError(w, 400, "请求格式错误")
			return
		}

		tx, err := db.Begin()
		if err != nil {
			writeError(w, 500, "启动事务失败")
			return
		}
		defer tx.Rollback()

		var currentStock int
		var caliber string
		err = tx.QueryRow("SELECT stock, caliber FROM ammo WHERE id=?", id).Scan(&currentStock, &caliber)
		if err != nil {
			writeError(w, 404, "弹药类型不存在")
			return
		}

		newStock := currentStock + input.StockDelta
		if newStock < 0 {
			writeError(w, 400, "库存不能为负")
			return
		}

		_, err = tx.Exec("UPDATE ammo SET stock=? WHERE id=?", newStock, id)
		if err != nil {
			writeError(w, 500, "更新弹药库存失败")
			return
		}

		if err := tx.Commit(); err != nil {
			writeError(w, 500, "提交事务失败")
			return
		}
		writeJSON(w, 200, map[string]interface{}{"id": id, "caliber": caliber, "stock": newStock})

	case http.MethodDelete:
		_, err := db.Exec("DELETE FROM ammo WHERE id=?", id)
		if err != nil {
			writeError(w, 500, "删除弹药类型失败")
			return
		}
		writeJSON(w, 200, map[string]string{"message": "删除成功"})

	default:
		writeError(w, 405, "方法不允许")
	}
}

func handleTrend(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, 405, "方法不允许")
		return
	}

	studentIDStr := strings.TrimPrefix(r.URL.Path, "/api/trend/")
	studentID, err := strconv.Atoi(studentIDStr)
	if err != nil {
		writeError(w, 400, "无效的学员ID")
		return
	}

	var nickname, idLastFour, licenseType string
	err = db.QueryRow("SELECT nickname, id_last_four, license_type FROM students WHERE id=?", studentID).
		Scan(&nickname, &idLastFour, &licenseType)
	if err != nil {
		if err == sql.ErrNoRows {
			writeError(w, 404, "学员不存在")
			return
		}
		writeError(w, 500, "查询学员失败")
		return
	}

	rows, err := db.Query(`
		SELECT date, avg_score FROM sessions 
		WHERE student_id=? 
		ORDER BY date DESC, id DESC LIMIT 10`, studentID)
	if err != nil {
		writeError(w, 500, "查询成绩趋势失败")
		return
	}
	defer rows.Close()

	type ScorePoint struct {
		Date     string  `json:"date"`
		AvgScore float64 `json:"avg_score"`
	}
	var scores []ScorePoint
	for rows.Next() {
		var s ScorePoint
		rows.Scan(&s.Date, &s.AvgScore)
		scores = append(scores, s)
	}
	if scores == nil {
		scores = []ScorePoint{}
	}

	for i, j := 0, len(scores)-1; i < j; i, j = i+1, j-1 {
		scores[i], scores[j] = scores[j], scores[i]
	}

	writeJSON(w, 200, map[string]interface{}{
		"student": map[string]interface{}{
			"id":           studentID,
			"nickname":     nickname,
			"id_last_four": idLastFour,
			"license_type": licenseType,
		},
		"scores": scores,
	})
}

func extractID(path, prefix string) (int64, error) {
	idStr := strings.TrimPrefix(path, prefix)
	if idStr == "" {
		return 0, fmt.Errorf("缺少ID")
	}
	return strconv.ParseInt(idStr, 10, 64)
}

func isValidLicense(t string) bool {
	return t == "competitive" || t == "hunting" || t == "none"
}

func ensureDir(dir string) {
	os.MkdirAll(dir, 0755)
}

func init() {
	ensureDir("static")
	_ = time.Now()
	_ = filepath.Join("", "")
}
