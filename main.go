package main

import (
	"fmt"
	"log"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"generate_similar_address/config"
	"generate_similar_address/model"
	"generate_similar_address/util/address"
	"generate_similar_address/util/gormx"
)

// Worker：委托 util/address 实现
func worker(wg *sync.WaitGroup, found chan<- string, privFound chan<- string, counter *uint64, n int) {
	address.Worker(wg, found, privFound, counter, n)
}

func main() {
	cfg := config.FromFlags()

	var dbSaver func(string, string) error

	if cfg.DBDriver == "mysql" && cfg.DBDsn != "" {
		db, err := gormx.New(gormx.Options{
			Driver:          cfg.DBDriver,
			Dsn:             cfg.DBDsn,
			LogLevel:        cfg.DBLogLevel,
			MaxIdleConns:    cfg.DBMaxIdleConns,
			MaxOpenConns:    cfg.DBMaxOpenConns,
			ConnMaxLifetime: cfg.DBConnMaxLifetime,
		})
		if err != nil {
			log.Fatalf("数据库初始化失败: %v", err)
		}
		if sqlDB, e := db.DB(); e == nil {
			if e = sqlDB.Ping(); e != nil {
				log.Fatalf("数据库连接不可用: %v", e)
			}
		}
		fmt.Println("数据库连接初始化成功")
		if err := db.AutoMigrate(&model.TronAddress{}); err != nil {
			log.Fatalf("AutoMigrate tron_addresses 失败: %v", err)
		}

		dbSaver = func(addr string, priv string) error {
			tailLen := address.CountSameSuffixRun(addr)
			rec := model.TronAddress{
				Address:    addr,
				PrivateKey: priv,
				TailLength: tailLen,
				TailType:   model.TailType(address.SuffixType(addr)),
			}
			return db.Create(&rec).Error
		}
	} else {
		fmt.Println("请配置数据库参数")
		return
	}

	workers := cfg.Workers
	if workers <= 0 {
		workers = runtime.NumCPU()
	}
	fmt.Printf("启动 %d 个线程生成地址...\n", workers)

	found := make(chan string)
	privFound := make(chan string)

	start := time.Now()
	var wg sync.WaitGroup
	var counter uint64

	n := cfg.SuffixN
	if n <= 0 {
		n = 6
	}

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go worker(&wg, found, privFound, &counter, n)
	}

	// 每秒打印速率
	go func() {
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()
		var last uint64
		for range ticker.C {
			cur := atomic.LoadUint64(&counter)
			speed := cur - last
			fmt.Printf("[统计] 已生成 %d 个地址，速率: %d addr/s\n", cur, speed)
			last = cur
		}
	}()

	// 主循环：每命中一次就写入数据库
	for {
		addr := <-found
		priv := <-privFound

		elapsed := time.Since(start)
		fmt.Println("\n=== 命中地址 ===")
		fmt.Println("地址:", addr)
		fmt.Println("私钥(hex):", priv)
		fmt.Println("耗时:", elapsed)

		if err := dbSaver(addr, priv); err != nil {
			log.Printf("写入数据库失败: %v\n", err)
		} else {
			fmt.Println("结果已保存到数据库: tron_addresses")
		}
	}
}
