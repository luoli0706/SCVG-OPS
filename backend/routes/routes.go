package routes

import (
	"scvg-ops/handlers"
	"scvg-ops/middleware"

	"github.com/labstack/echo/v4"
)

// InitRoutes 注册全部路由
func InitRoutes(e *echo.Echo) {
	api := e.Group("/api")

	// 健康检查（无需鉴权）
	api.GET("/health", func(c echo.Context) error {
		return c.JSON(200, echo.Map{"status": "ok", "service": "scvg-ops-backend"})
	})

	// ---- 组件样式（需成员权限）----
	comp := api.Group("/components", middleware.RequireMember)
	comp.GET("", handlers.ListComponents)
	comp.GET("/:name", handlers.GetComponent)
	comp.POST("/:name/draft", handlers.SaveComponentDraft)
	comp.POST("/:name/submit", handlers.SubmitComponentDraft)

	// ---- 知识库（需成员权限）----
	kb := api.Group("/kb", middleware.RequireMember)
	kb.GET("/tree", handlers.KBTree)
	kb.GET("/graph", handlers.KBGraph)
	kb.GET("/nodes/:path", handlers.GetKBNode)
	kb.POST("/nodes/:path/draft", handlers.SaveKBDraft)
	kb.POST("/nodes/:path/submit", handlers.SubmitKBDraft)
	kb.POST("/nodes", handlers.CreateKBNode)
	kb.DELETE("/nodes/:path", handlers.DeleteKBNode)

	// ---- 变更管理 ----
	// 列表与详情：成员可查看
	api.GET("/changes", handlers.ListChanges, middleware.RequireMember)
	api.GET("/changes/:id", handlers.GetChange, middleware.RequireMember)
	api.GET("/changes/:id/preview", handlers.GetChangePreview, middleware.RequireMember)
	// 审核与应用：仅管理员
	api.POST("/changes/:id/review", handlers.ReviewChange, middleware.RequireAdmin)
	api.POST("/changes/:id/apply", handlers.ApplyChange, middleware.RequireAdmin)

	// ---- AI 接口（视小姬专用，API Key 鉴权）----
	ai := api.Group("/ai/tools", middleware.VerifyAPIKey)
	ai.POST("/list_components", handlers.AIListComponents)
	ai.POST("/read_component", handlers.AIReadComponent)
	ai.POST("/update_component", handlers.AIUpdateComponent)
	ai.POST("/list_kb_nodes", handlers.AIListKBNodes)
	ai.POST("/read_kb_node", handlers.AIReadKBNode)
	ai.POST("/update_kb_node", handlers.AIUpdateKBNode)
	ai.POST("/list_pending", handlers.AIListPending)
	ai.POST("/review_change", handlers.AIReviewChange)
}
