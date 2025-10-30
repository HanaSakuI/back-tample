package db

import (
	"LedgerDuck/config"
	"LedgerDuck/utils"
	"database/sql"
	"go.uber.org/zap"
	"sync"
)

var DB *sql.DB

func InitMYSQL() {
	cfg := config.GetConfig()
	var err error

	syn := sync.Once{}
	syn.Do(func() {
		DB, err = sql.Open("mysql", cfg.Mysql.DSN)
		if err != nil {
			panic("数据库连接失败" + err.Error())
		}
	})

	DB.SetMaxOpenConns(cfg.Mysql.MaxOpenConns)
	DB.SetMaxIdleConns(cfg.Mysql.MaxIdleConns)

	if err := DB.Ping(); err != nil {
		utils.Fatal("数据库访问失败", zap.Error(err))
	}
	utils.Info("服务器启动成功")
}
