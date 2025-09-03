# generate_similar_address

基于 Go 的 TRON 地址生成器：多线程生成地址，命中“尾部连续相同 N 个字符”的条件时，将地址与私钥保存到 MySQL 表 `tron_addresses` 中（自动迁移建表）。

## 功能
- 多线程生成 TRON 地址（默认线程数为 CPU 核心数，可配置）
- 命中尾部连续相同字符数量 ≥ N（默认 6，可配置）即入库
- 使用 GORM 自动迁移创建表 `tron_addresses`
- 支持命令行参数或环境变量配置 MySQL 连接（DSN 可拆分参数自动拼接）

## 表结构与模型
表：`tron_addresses`
- `id` bigint 自增 主键
- `address` varchar(64) 唯一
- `private_key` char(64)
- `tail_length` int（尾部连续长度）
- `tail_type` enum('digit','letter','mixed')
- `created_at` timestamp 默认 CURRENT_TIMESTAMP
- `remark` varchar(255)

模型：`model/TronAddress`

## 运行要求
- Go 1.20+（建议）
- MySQL 实例可连接，并提前创建数据库（例如 `tron_address`）
- 若 Windows 无 gcc，请设置 CGO_ENABLED=0 或仅使用 mysql 驱动（项目已仅 MySQL）

## 安装依赖
```bash
go mod tidy
```

## 启动（命令行参数）
支持完整 DSN 或拆分参数拼接，二者任选其一（完整 DSN 优先）。

常用参数：
- 数据库连接
  - -db-driver: 默认 `mysql`
  - -db-dsn: 完整 DSN，如 `root:pass@tcp(127.0.0.1:3306)/tron_address?charset=utf8mb4&parseTime=True&loc=Local`
  - -db-user: 默认 `root`
  - -db-pass: 默认空
  - -db-host: 默认 `127.0.0.1`
  - -db-port: 默认 `3306`
  - -db-name: 默认 `testdb`
  - -db-charset: 默认 `utf8mb4`
  - -db-parse-time: 默认 `True`
  - -db-loc: 默认 `Local`
  - -db-extra-params: 追加的查询参数，如 `tls=true&timeout=5s`
- 生成行为
  - -workers: 线程数。默认 0 表示使用 `runtime.NumCPU()`
  - -n: 尾号连续相同阈值，默认 6（满足 “≥n” 即命中）

环境变量作为默认值（可选）：`DB_DRIVER, DB_DSN, DB_USER, DB_PASS, DB_HOST, DB_PORT, DB_NAME, DB_CHARSET, DB_PARSE_TIME, DB_LOC, DB_EXTRA_PARAMS, DB_MAX_IDLE_CONNS, DB_MAX_OPEN_CONNS, DB_CONN_MAX_LIFETIME_MIN, WORKERS, SUFFIX_N`

### Windows PowerShell（推荐）
```powershell
go run . `
  -db-user=root `
  -db-pass=root `
  -db-host="127.0.0.1" `
  -db-port=3306 `
  -db-name=tron_address `
  -workers=0 `
  -n=6
```

### Windows CMD
```cmd
go run . -db-user=root -db-pass=root -db-host=127.0.0.1 -db-port=3306 -db-name=tron_address -workers=0 -n=6
```

### Linux / macOS
```bash
go run . \
  -db-user=root \
  -db-pass=root \
  -db-host=127.0.0.1 \
  -db-port=3306 \
  -db-name=tron_address \
  -workers=0 \
  -n=6
```

## 代码结构
- `main.go`: 程序入口，参数解析、DB 初始化、并发调度与命中入库
- `config/`: 配置解析（命令行参数与环境变量）
- `util/gormx/`: GORM 初始化封装（MySQL）
- `util/address/`: 地址生成与命中规则（含尾部统计）
- `model/`: GORM 模型定义（`TronAddress`）

## 注意事项
- 程序会对 `tron_addresses` 表执行 AutoMigrate（仅新增/变更，不会删除数据）。
- 请先在 MySQL 中创建数据库（如 `tron_address`），并赋予账号写入权限。
- 密码存在特殊字符时请用引号包裹或进行 URL 编码。
