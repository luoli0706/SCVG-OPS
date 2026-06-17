package main

import (
	"fmt"
	"os"

	"scvg-ops/config"
	"scvg-ops/routes"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	// 加载.env文件（支持多个位置）
	envPaths := []string{
		".env",
		"../.env",
		"../../.env",
	}

	for _, envPath := range envPaths {
		if err := godotenv.Load(envPath); err == nil {
			fmt.Printf("✓ 成功加载.env文件: %s\n", envPath)
			break
		}
	}

	// 从环境变量加载配置
	config.LoadConfig()

	// 打印当前环境信息
	fmt.Printf("当前工作目录: %s\n", os.Getenv("PWD"))
	if wd, err := os.Getwd(); err == nil {
		fmt.Printf("实际工作目录: %s\n", wd)
	}
	fmt.Printf("主站前端路径: %s\n", config.MainFrontendPath)
	fmt.Printf("知识库路径: %s\n", config.MainKBPath)

	e := echo.New()

	// 中间件配置
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{echo.GET, echo.PUT, echo.POST, echo.DELETE, echo.OPTIONS},
		AllowHeaders: []string{
			echo.HeaderOrigin,
			echo.HeaderContentType,
			echo.HeaderAccept,
			echo.HeaderAuthorization,
			"X-OPS-API-Key",
		},
	}))

	// 初始化数据库
	config.InitDB()

	// 注册路由
	routes.InitRoutes(e)

	// 启动服务
	port := fmt.Sprintf(":%s", config.BackendPort)
	fmt.Printf("✓ SCVG-OPS 后端启动于端口 %s\n", config.BackendPort)
	e.Logger.Fatal(e.Start(port))
}
