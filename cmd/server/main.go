package main

import (
	"fmt"

	"github.com/shanhuayuan/gopher_town/cmd/router"
	"github.com/shanhuayuan/gopher_town/global"
	"github.com/shanhuayuan/gopher_town/model"
)

func main() {
	// 加载配置
	if err := global.OverallRuntime.Load(); err != nil {
		panic("failed to load runtime from the config.")
	}

	// 迁移表
	if err := model.MigrateTables(global.OverallRuntime.Db); err != nil {
		panic("failed to migrate tables.")
	}

	// 路由
	r := router.SetupRouter()
	if err := r.Run(global.OverallRuntime.Config.App.Port); err != nil {
		panic("failed to setup router.")
	}

	fmt.Printf("System is running...")
}
