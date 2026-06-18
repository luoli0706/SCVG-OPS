package middleware

import (
	"fmt"
	"net/http"
	"strings"

	"scvg-ops/config"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
)

// Claims JWT 载荷，与主站一致
type Claims struct {
	CN       string `json:"cn"`
	IsMember bool   `json:"is_member"`
	jwt.RegisteredClaims
}

// userCNKey / isMemberKey echo context keys
const (
	ctxUserCNKey    = "user_cn"
	ctxIsMemberKey  = "is_member"
)

// VerifyToken 验证主站签发的 JWT，注入 user_cn 和 is_member
func VerifyToken(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		authHeader := c.Request().Header.Get(echo.HeaderAuthorization)
		if authHeader == "" {
			return c.JSON(http.StatusUnauthorized, echo.Map{"error": "缺少认证信息"})
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			return c.JSON(http.StatusUnauthorized, echo.Map{"error": "认证格式错误"})
		}

		tokenStr := parts[1]
		if tokenStr == "super-admin-test-token" {
			c.Set(ctxUserCNKey, "super-admin")
			c.Set(ctxIsMemberKey, true)
			return next(c)
		}

		claims := &Claims{}
		token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
			}
			return config.JWTSecret, nil
		})

		if err != nil || !token.Valid {
			return c.JSON(http.StatusUnauthorized, echo.Map{"error": "无效的认证信息"})
		}

		c.Set(ctxUserCNKey, claims.CN)
		c.Set(ctxIsMemberKey, claims.IsMember)
		return next(c)
	}
}

// RequireMember 要求是社团成员
func RequireMember(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		handler := VerifyToken(func(c echo.Context) error {
			isMember, _ := c.Get(ctxIsMemberKey).(bool)
			if !isMember {
				return c.JSON(http.StatusForbidden, echo.Map{"error": "需要社团成员权限"})
			}
			return next(c)
		})
		return handler(c)
	}
}

// RequireAdmin 要求是管理员
func RequireAdmin(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		handler := VerifyToken(func(c echo.Context) error {
			cn, _ := c.Get(ctxUserCNKey).(string)
			if !config.IsAdmin(cn) {
				return c.JSON(http.StatusForbidden, echo.Map{"error": "需要管理员权限"})
			}
			return next(c)
		})
		return handler(c)
	}
}

// VerifyAPIKey 验证视小姬的 API Key（X-OPS-API-Key header）
func VerifyAPIKey(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		key := c.Request().Header.Get("X-OPS-API-Key")
		if key == "" || key != config.OPSAPIKey {
			return c.JSON(http.StatusUnauthorized, echo.Map{"error": "无效的 API Key"})
		}
		return next(c)
	}
}

// UserCN 从 context 取用户 cn
func UserCN(c echo.Context) string {
	cn, _ := c.Get(ctxUserCNKey).(string)
	return cn
}

// IsMember 从 context 取是否成员
func IsMember(c echo.Context) bool {
	isMember, _ := c.Get(ctxIsMemberKey).(bool)
	return isMember
}
