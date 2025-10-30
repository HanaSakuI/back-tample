package main

import (
	"LedgerDuck/config"
	"LedgerDuck/pkg/db"
	"LedgerDuck/router"
	"LedgerDuck/utils"
	"fmt"
	"go.uber.org/zap"
)

func main() {
	//初始化配置
	config.GetConfig()
	//初始化日志
	utils.InitLogger()

	db.InitMYSQL()

	r := router.SetupRouter()
	port := config.GetConfig().App.Port
	utils.Info("服务启动成功", zap.Int("port", port))
	if err := r.Run(fmt.Sprintf(":%d", port)); err != nil {
		utils.Fatal("服务启动失败", zap.Error(err))
	}
}
