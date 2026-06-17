package handlers

import (
	"net/http"

	"scvg-ops/services"

	"github.com/labstack/echo/v4"
)

// AI 接口为视小姬专用，走 VerifyAPIKey 中间件
// author 统一记为 "ai-视小姬"

const aiAuthor = "ai-视小姬"

// AIGetParam 从 body 取参数
type aiComponentParams struct {
	Name        string `json:"name"`
	Modified    string `json:"modified"`
	Description string `json:"description"`
}

// AIListComponents POST /api/ai/tools/list_components
func AIListComponents(c echo.Context) error {
	comps, err := services.ListComponentList()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, echo.Map{"components": comps})
}

// AIReadComponent POST /api/ai/tools/read_component
func AIReadComponent(c echo.Context) error {
	var req aiComponentParams
	if err := c.Bind(&req); err != nil || req.Name == "" {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "name 不能为空"})
	}
	content, path, err := services.ReadComponentSource(req.Name)
	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, echo.Map{
		"name":    req.Name,
		"path":    path,
		"content": content,
	})
}

// AIUpdateComponent POST /api/ai/tools/update_component
func AIUpdateComponent(c echo.Context) error {
	var req aiComponentParams
	if err := c.Bind(&req); err != nil || req.Name == "" {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "name 不能为空"})
	}
	if req.Modified == "" {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "modified 不能为空"})
	}
	id, err := services.SaveComponentDraft(req.Name, req.Modified, req.Description, aiAuthor)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, echo.Map{
		"id":      id,
		"message": "草稿已创建，待提交审核",
	})
}

type aiKBParams struct {
	Path        string `json:"path"`
	Modified    string `json:"modified"`
	Description string `json:"description"`
}

// AIListKBNodes POST /api/ai/tools/list_kb_nodes
func AIListKBNodes(c echo.Context) error {
	tree, err := services.ListKBTree()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, tree)
}

// AIReadKBNode POST /api/ai/tools/read_kb_node
func AIReadKBNode(c echo.Context) error {
	var req aiKBParams
	if err := c.Bind(&req); err != nil || req.Path == "" {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "path 不能为空"})
	}
	relPath := normalizeKBPath(req.Path)
	content, path, err := services.ReadKBNode(relPath)
	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, echo.Map{
		"path":    path,
		"content": content,
	})
}

// AIUpdateKBNode POST /api/ai/tools/update_kb_node
func AIUpdateKBNode(c echo.Context) error {
	var req aiKBParams
	if err := c.Bind(&req); err != nil || req.Path == "" {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "path 不能为空"})
	}
	if req.Modified == "" {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "modified 不能为空"})
	}
	relPath := normalizeKBPath(req.Path)
	id, err := services.SaveKBDraft(relPath, req.Modified, req.Description, aiAuthor)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, echo.Map{
		"id":      id,
		"message": "草稿已创建，待提交审核",
	})
}

// AIListPending POST /api/ai/tools/list_pending
func AIListPending(c echo.Context) error {
	var req struct {
		Status string `json:"status"`
	}
	_ = c.Bind(&req)
	changes, err := services.ListChanges(services.ListChangesFilter{Status: req.Status})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, echo.Map{"changes": changes})
}

// AIReviewChange POST /api/ai/tools/review_change
// 视小姬携带管理员 cn 时可用（body 中 admin_cn 校验）
func AIReviewChange(c echo.Context) error {
	var req struct {
		ChangeID uint   `json:"change_id"`
		Action   string `json:"action"`
		Comment  string `json:"comment"`
		AdminCN  string `json:"admin_cn"`
	}
	if err := c.Bind(&req); err != nil || req.ChangeID == 0 {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "change_id 不能为空"})
	}
	// 视小姬不可直接审核，必须由管理员授权（携带 admin_cn）
	// 实际部署中应进一步校验 admin_cn 合法性，这里要求非空且为管理员
	if req.AdminCN == "" {
		return c.JSON(http.StatusForbidden, echo.Map{"error": "审核需管理员授权"})
	}
	if err := services.ReviewChange(req.ChangeID, req.Action, req.AdminCN, req.Comment); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, echo.Map{"message": "审核完成"})
}
