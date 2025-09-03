package config

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// AppConfig 保存应用配置
type AppConfig struct {
	DBDriver          string
	DBDsn             string
	DBLogLevel        string
	DBMaxIdleConns    int
	DBMaxOpenConns    int
	DBConnMaxLifetime time.Duration
	Workers           int
	SuffixN           int
}

// FromFlags 通过命令行参数解析配置
func FromFlags() *AppConfig {
	driver := flag.String("db-driver", getEnv("DB_DRIVER", "mysql"), "数据库驱动，默认 mysql")
	// 若提供完整 DSN 则优先使用
	dsn := flag.String("db-dsn", getEnv("DB_DSN", ""), "完整 DSN，若提供则覆盖拆分参数")

	// 拆分参数（带默认值）
	user := flag.String("db-user", getEnv("DB_USER", "root"), "数据库用户名")
	pass := flag.String("db-pass", getEnv("DB_PASS", ""), "数据库密码")
	host := flag.String("db-host", getEnv("DB_HOST", "127.0.0.1"), "数据库主机")
	port := flag.Int("db-port", getEnvAsInt("DB_PORT", 3306), "数据库端口")
	name := flag.String("db-name", getEnv("DB_NAME", "testdb"), "数据库名")
	charset := flag.String("db-charset", getEnv("DB_CHARSET", "utf8mb4"), "连接字符集")
	parseTime := flag.String("db-parse-time", getEnv("DB_PARSE_TIME", "True"), "parseTime 参数 True/False")
	loc := flag.String("db-loc", getEnv("DB_LOC", "Local"), "时区 loc 参数，如 Local/Asia%2FShanghai")
	extra := flag.String("db-extra-params", getEnv("DB_EXTRA_PARAMS", ""), "附加查询参数，形如 a=b&c=d")

	logLevel := flag.String("db-log-level", getEnv("DB_LOG_LEVEL", "warn"), "GORM 日志级别：silent|error|warn|info")
	maxIdle := flag.Int("db-max-idle", getEnvAsInt("DB_MAX_IDLE_CONNS", 5), "连接池最大空闲连接数")
	maxOpen := flag.Int("db-max-open", getEnvAsInt("DB_MAX_OPEN_CONNS", 10), "连接池最大打开连接数")
	maxLifeMin := flag.Int("db-conn-max-life-min", getEnvAsInt("DB_CONN_MAX_LIFETIME_MIN", 30), "单连接最大生命周期（分钟）")

	// 生成参数
	workers := flag.Int("workers", getEnvAsInt("WORKERS", 0), "并发线程数，默认=CPU 核心数")
	suffixN := flag.Int("n", getEnvAsInt("SUFFIX_N", 6), "尾号连续相同阈值，默认 6")

	flag.Parse()

	finalDSN := strings.TrimSpace(*dsn)
	if finalDSN == "" {
		// 以拆分参数拼接 MySQL DSN
		auth := *user
		if *pass != "" {
			auth = fmt.Sprintf("%s:%s", *user, *pass)
		}
		queryParts := []string{
			fmt.Sprintf("charset=%s", *charset),
			fmt.Sprintf("parseTime=%s", *parseTime),
			fmt.Sprintf("loc=%s", *loc),
		}
		if ep := strings.TrimSpace(*extra); ep != "" {
			queryParts = append(queryParts, ep)
		}
		finalDSN = fmt.Sprintf("%s@tcp(%s:%d)/%s?%s", auth, *host, *port, *name, strings.Join(queryParts, "&"))
		fmt.Println("当前连接数据库 finalDSN", finalDSN)
	}

	return &AppConfig{
		DBDriver:          *driver,
		DBDsn:             finalDSN,
		DBLogLevel:        *logLevel,
		DBMaxIdleConns:    *maxIdle,
		DBMaxOpenConns:    *maxOpen,
		DBConnMaxLifetime: time.Duration(*maxLifeMin) * time.Minute,
		Workers:           *workers,
		SuffixN:           *suffixN,
	}
}

func getEnv(key, defVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defVal
}

func getEnvAsInt(key string, defVal int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return defVal
}
