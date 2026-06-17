package handlers

import (
	"net/http"
	"path/filepath"
	"strings"

	"scvg-ops/middleware"
	"scvg-ops/services"

	"github.com/labstack/echo/v4"
)

// KBTree GET /api/kb/tree
func KBTree(c echo.Context) error {
	tree, err := services.ListKBTree()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, tree)
}

// KBGraph GET /api/kb/graph
func KBGraph(c echo.Context) error {
	graph, err := services.BuildKBGraph()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, graph)
}

// GetKBNode GET /api/kb/nodes/:path
func GetKBNode(c echo.Context) error {
	relPath := normalizeKBPath(c.Param("path"))
	content, path, err := services.ReadKBNode(relPath)
	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, echo.Map{
		"path":    path,
		"content": content,
	})
}

// normalizeKBPath 将相对路径补全为 .md 文件路径
// API :path 为节点路径如 "常见问答FAQ/入社流程"，不含 .md 后缀
func normalizeKBPath(p string) string {
	p = strings.TrimSpace(p)
	// 去掉前导斜杠
	p = strings.TrimPrefix(p, "/")
	if p == "" {
		return p
	}
	// 若已带 .md 则不重复添加
	if strings.HasSuffix(p, ".md") {
		return p
	}
	return p + ".md"
}

type kbDraftRequest struct {
	Modified    string `json:"modified"`
	Description string `json:"description"`
}

// SaveKBDraft POST /api/kb/nodes/:path/draft
func SaveKBDraft(c echo.Context) error {
	relPath := normalizeKBPath(c.Param("path"))
	var req kbDraftRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "请求格式错误"})
	}
	if req.Modified == "" {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "modified 不能为空"})
	}

	author := middleware.UserCN(c)
	if author == "" {
		author = "ai-视小姬"
	}

	id, err := services.SaveKBDraft(relPath, req.Modified, req.Description, author)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, echo.Map{
		"id":      id,
		"message": "草稿已保存",
	})
}

// SubmitKBDraft POST /api/kb/nodes/:path/submit
func SubmitKBDraft(c echo.Context) error {
	changeID, ok := parseUint(c.QueryParam("change_id"))
	if !ok {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "change_id 参数无效"})
	}
	if err := services.SubmitKBDraft(changeID); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, echo.Map{"message": "已提交审核"})
}

type createKBNodeRequest struct {
	Path        string `json:"path"`         // 相对路径
	Content     string `json:"content"`      // 初始内容
	Description string `json:"description"`
}

// CreateKBNode POST /api/kb/nodes
func CreateKBNode(c echo.Context) error {
	var req createKBNodeRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "请求格式错误"})
	}
	if req.Path == "" {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "path 不能为空"})
	}

	author := middleware.UserCN(c)
	if author == "" {
		author = "ai-视小姬"
	}

	relPath := normalizeKBPath(req.Path)
	id, err := services.CreateKBNodeDraft(relPath, req.Content, req.Description, author)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, echo.Map{
		"id":      id,
		"path":    filepath.ToSlash(relPath),
		"message": "已创建草稿，待提交审核",
	})
}

// DeleteKBNode DELETE /api/kb/nodes/:path
func DeleteKBNode(c echo.Context) error {
	relPath := normalizeKBPath(c.Param("path"))

	author := middleware.UserCN(c)
	if author == "" {
		author = "ai-视小姬"
	}

	id, err := services.DeleteKBNodeDraft(relPath, "删除节点", author)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, echo.Map{
		"id":      id,
		"message": "已创建删除草稿，待提交审核",
	})
}
