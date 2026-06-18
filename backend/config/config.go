package config

import (
	"os"
	"strconv"
)

// 全局配置，由 .env 加载
var (
	// JWTSecret 与主站保持一致，用于验证主站签发的 JWT
	// 主站硬编码为 "seventhcentury-secret-key"
	JWTSecret = []byte("seventhcentury-secret-key")

	// OPSAPIKey 视小姬调用 OPS API 的密钥
	OPSAPIKey = "ops-ai-api-key-change-me"

	// AdminCNs 管理员名单（逗号分隔）
	AdminCNs = ""

	// 服务端口
	BackendPort = "7779"

	// 主项目路径
	MainProjectPath   = "../SeventhCenturyVideoGroup"
	MainFrontendPath  = "../SeventhCenturyVideoGroup/frontend"
	MainKBPath        = "../SeventhCenturyVideoGroup/backend/AI-data-source"
)

// LoadConfig 从环境变量加载配置（.env 已由 main.go 的 godotenv 加载到进程）
func LoadConfig() {
	if v := os.Getenv("JWT_SECRET"); v != "" {
		JWTSecret = []byte(v)
	}
	if v := os.Getenv("OPS_API_KEY"); v != "" {
		OPSAPIKey = v
	}
	if v := os.Getenv("ADMIN_CNS"); v != "" {
		AdminCNs = v
	}
	if v := os.Getenv("OPS_BACKEND_PORT"); v != "" {
		BackendPort = v
	}
	if v := os.Getenv("MAIN_PROJECT_PATH"); v != "" {
		MainProjectPath = v
	}
	if v := os.Getenv("MAIN_FRONTEND_PATH"); v != "" {
		MainFrontendPath = v
	}
	if v := os.Getenv("MAIN_KB_PATH"); v != "" {
		MainKBPath = v
	}

	// 端口校验
	if _, err := strconv.Atoi(BackendPort); err != nil {
		BackendPort = "7779"
	}
}

// IsAdmin 判断 cn 是否在管理员名单内
func IsAdmin(cn string) bool {
	if cn == "super-admin" {
		return true
	}
	if AdminCNs == "" {
		return false
	}
	for _, a := range splitCSV(AdminCNs) {
		if a == cn {
			return true
		}
	}
	return false
}

func splitCSV(s string) []string {
	var out []string
	cur := ""
	for _, r := range s {
		if r == ',' {
			if cur != "" {
				out = append(out, cur)
			}
			cur = ""
		} else {
			cur += string(r)
		}
	}
	if cur != "" {
		out = append(out, cur)
	}
	return out
}
