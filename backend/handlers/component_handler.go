package handlers

import (
	"net/http"

	"scvg-ops/middleware"
	"scvg-ops/services"

	"github.com/labstack/echo/v4"
)

// ListComponents GET /api/components
func ListComponents(c echo.Context) error {
	comps, err := services.ListComponentList()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, echo.Map{"components": comps})
}

// GetComponent GET /api/components/:name
func GetComponent(c echo.Context) error {
	name := c.Param("name")
	content, path, err := services.ReadComponentSource(name)
	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, echo.Map{
		"name":    name,
		"path":    path,
		"content": content,
	})
}

type draftRequest struct {
	Modified    string `json:"modified"`
	Description string `json:"description"`
}

// SaveComponentDraft POST /api/components/:name/draft
func SaveComponentDraft(c echo.Context) error {
	name := c.Param("name")
	var req draftRequest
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

	id, err := services.SaveComponentDraft(name, req.Modified, req.Description, author)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, echo.Map{
		"id":      id,
		"message": "草稿已保存",
	})
}

// SubmitComponentDraft POST /api/components/:name/submit
func SubmitComponentDraft(c echo.Context) error {
	// 通过 query 参数 change_id 提交
	changeID, ok := parseUint(c.QueryParam("change_id"))
	if !ok {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "change_id 参数无效"})
	}
	if err := services.SubmitComponentDraft(changeID); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, echo.Map{"message": "已提交审核"})
}
