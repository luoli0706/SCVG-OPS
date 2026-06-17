package handlers

import (
	"net/http"

	"scvg-ops/services"

	"github.com/labstack/echo/v4"
)

// ListChanges GET /api/changes
func ListChanges(c echo.Context) error {
	filter := services.ListChangesFilter{
		Status: c.QueryParam("status"),
		Type:   c.QueryParam("type"),
		Author: c.QueryParam("author"),
	}
	changes, err := services.ListChanges(filter)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, echo.Map{"changes": changes})
}

// GetChange GET /api/changes/:id
func GetChange(c echo.Context) error {
	id, ok := parseUint(c.Param("id"))
	if !ok {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "id 无效"})
	}
	detail, err := services.GetChange(id)
	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, detail)
}

// GetChangePreview GET /api/changes/:id/preview
func GetChangePreview(c echo.Context) error {
	id, ok := parseUint(c.Param("id"))
	if !ok {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "id 无效"})
	}
	preview, err := services.GetChangePreview(id)
	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, preview)
}

type reviewRequest struct {
	Action  string `json:"action"`  // approved | rejected
	Comment string `json:"comment"`
}

// ReviewChange POST /api/changes/:id/review
func ReviewChange(c echo.Context) error {
	id, ok := parseUint(c.Param("id"))
	if !ok {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "id 无效"})
	}
	var req reviewRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "请求格式错误"})
	}
	if req.Action != "approved" && req.Action != "rejected" {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "action 必须是 approved 或 rejected"})
	}

	reviewer := c.Get("user_cn").(string)
	if err := services.ReviewChange(id, req.Action, reviewer, req.Comment); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, echo.Map{"message": "审核完成"})
}

// ApplyChange POST /api/changes/:id/apply
func ApplyChange(c echo.Context) error {
	id, ok := parseUint(c.Param("id"))
	if !ok {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "id 无效"})
	}
	if err := services.ApplyChange(id); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, echo.Map{"message": "变更已应用"})
}
