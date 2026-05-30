## 1. 架构设计

```mermaid
flowchart TB
    subgraph "前端 - 原生JS"
        A["HTML/CSS/JS 单页应用"]
    end
    subgraph "后端 - Go"
        B["HTTP服务器 :6300"]
        C["API路由处理"]
        D["业务逻辑层"]
        E["数据访问层"]
    end
    subgraph "数据层"
        F["SQLite 数据库文件"]
    end
    A -->|"REST API"| B
    B --> C
    C --> D
    D --> E
    E --> F
```

## 2. 技术说明

- 前端：原生 HTML + CSS + JavaScript（无框架）
- 后端：Go + go-sqlite3 驱动 + 标准库 net/http
- 数据库：SQLite（单文件，go-sqlite3 CGO驱动）
- 启动方式：`go run main.go --port 6300`
- 前端由Go服务器直接托管静态文件

## 3. 路由定义

| 路由 | 方法 | 用途 |
|------|------|------|
| / | GET | 管理面板首页 |
| /students | GET | 学员档案页面 |
| /sessions | GET | 训练记录页面 |
| /ammo | GET | 弹药库存页面 |
| /trend | GET | 成绩趋势页面 |
| /api/students | GET | 获取学员列表 |
| /api/students | POST | 新增学员 |
| /api/students/:id | PUT | 编辑学员 |
| /api/students/:id | DELETE | 删除学员 |
| /api/sessions | GET | 获取训练记录列表 |
| /api/sessions | POST | 新增训练记录（自动扣减弹药） |
| /api/sessions/:id | DELETE | 删除训练记录 |
| /api/ammo | GET | 获取弹药库存列表 |
| /api/ammo | POST | 新增弹药类型 |
| /api/ammo/:id | PUT | 更新弹药库存（入库） |
| /api/ammo/:id | DELETE | 删除弹药类型 |
| /api/trend/:studentId | GET | 获取学员成绩趋势（最近10次） |
| /api/dashboard | GET | 获取面板数据（统计+警告） |

## 4. API定义

### 学员相关

```typescript
interface Student {
  id: number
  nickname: string
  id_last_four: string
  license_type: "competitive" | "hunting" | "none"
  created_at: string
}

// POST /api/students
// Request: { nickname, id_last_four, license_type }
// Response: Student

// PUT /api/students/:id
// Request: { nickname, id_last_four, license_type }
// Response: Student

// GET /api/students
// Response: Student[]
```

### 训练记录相关

```typescript
interface Session {
  id: number
  student_id: number
  student_nickname: string
  date: string
  firearm_model: string
  target_number: number
  rounds: number
  ammo_used: number
  avg_score: number
  created_at: string
}

// POST /api/sessions
// Request: { student_id, date, firearm_model, target_number, rounds, ammo_used, avg_score, caliber }
// Response: Session（同时自动扣减弹药库存）

// GET /api/sessions
// Response: Session[]
```

### 弹药库存相关

```typescript
interface Ammo {
  id: number
  caliber: string
  stock: number
  created_at: string
}

// GET /api/ammo
// Response: Ammo[]（每条包含 warning: stock < 50）

// PUT /api/ammo/:id
// Request: { stock_delta: number }（正数为入库）
// Response: Ammo
```

### 成绩趋势

```typescript
// GET /api/trend/:studentId
// Response: { student: Student, scores: { date: string, avg_score: number }[] }
```

### 面板数据

```typescript
// GET /api/dashboard
// Response: {
//   total_students: number,
//   monthly_sessions: number,
//   total_ammo_stock: number,
//   warnings: Ammo[]（库存<50的弹药列表）
// }
```

## 5. 服务器架构图

```mermaid
flowchart LR
    A["main.go"] --> B["路由分发"]
    B --> C["学员处理器"]
    B --> D["训练记录处理器"]
    B --> E["弹药库存处理器"]
    B --> F["趋势处理器"]
    B --> G["面板处理器"]
    C --> H["数据库操作"]
    D --> H
    E --> H
    F --> H
    G --> H
```

## 6. 数据模型

### 6.1 数据模型定义

```mermaid
erDiagram
    "students" {
        int id PK
        string nickname
        string id_last_four
        string license_type
        datetime created_at
    }
    "sessions" {
        int id PK
        int student_id FK
        string date
        string firearm_model
        int target_number
        int rounds
        int ammo_used
        float avg_score
        string caliber
        datetime created_at
    }
    "ammo" {
        int id PK
        string caliber
        int stock
        datetime created_at
    }
    "students" ||--o{ "sessions" : "has"
    "ammo" ||--o{ "sessions" : "caliber"
```

### 6.2 数据定义语言

```sql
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
    avg_score REAL NOT NULL CHECK(avg_score >= 0 AND avg_score <= 10.9),
    caliber TEXT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE
);

-- 初始弹药数据
INSERT OR IGNORE INTO ammo (caliber, stock) VALUES ('5.56mm', 500);
INSERT OR IGNORE INTO ammo (caliber, stock) VALUES ('7.62mm', 300);
INSERT OR IGNORE INTO ammo (caliber, stock) VALUES ('9mm', 200);
INSERT OR IGNORE INTO ammo (caliber, stock) VALUES ('.45 ACP', 100);
INSERT OR IGNORE INTO ammo (caliber, stock) VALUES ('.308 Win', 80);
```
