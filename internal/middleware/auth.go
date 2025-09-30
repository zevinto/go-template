package middleware

import (
	"context"
	"encoding/json"
	"errors"
	"go-template/pkg/jwtx"
	"net/http"
)

// contextKey 定义上下文键类型
type contextKey string

const (
	UserClaimsKey contextKey = "user_claims"
	UserInfoKey   contextKey = "user_info"
)

// AuthMiddleware JWT 认证中间件
type AuthMiddleware struct {
	jwtManager *jwtx.JWTManager
}

// NewAuthMiddleware 创建认证中间件
func NewAuthMiddleware(jwtManager *jwtx.JWTManager) *AuthMiddleware {
	return &AuthMiddleware{
		jwtManager: jwtManager,
	}
}

// Authenticate 认证中间件
func (m *AuthMiddleware) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 提取 token
		token, err := m.extractToken(r)
		if err != nil {
			m.writeErrorResponse(w, http.StatusUnauthorized, "Missing or invalid authorization header", err)
			return
		}

		// 验证 access token
		claims, err := m.jwtManager.ValidateAccessToken(token)
		if err != nil {
			m.writeErrorResponse(w, http.StatusUnauthorized, "Invalid access token", err)
			return
		}

		// 将用户信息添加到上下文
		ctx := context.WithValue(r.Context(), UserClaimsKey, claims)
		ctx = context.WithValue(ctx, UserInfoKey, claims.GetUserInfo())

		// 继续处理请求
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// OptionalAuth 可选认证中间件（不强制要求认证）
func (m *AuthMiddleware) OptionalAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, err := m.extractToken(r)
		if err == nil {
			if claims, err := m.jwtManager.ValidateAccessToken(token); err == nil {
				ctx := context.WithValue(r.Context(), UserClaimsKey, claims)
				ctx = context.WithValue(ctx, UserInfoKey, claims.GetUserInfo())
				r = r.WithContext(ctx)
			}
		}

		next.ServeHTTP(w, r)
	})
}

// RefreshToken 刷新令牌端点
func (m *AuthMiddleware) RefreshToken(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		m.writeErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed", nil)
		return
	}

	var req struct {
		RefreshToken string `json:"refresh_token"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		m.writeErrorResponse(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	tokenPair, err := m.jwtManager.RefreshAccessToken(req.RefreshToken)
	if err != nil {
		m.writeErrorResponse(w, http.StatusUnauthorized, "Invalid refresh token", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    tokenPair,
	})
}

// extractToken 提取令牌
func (m *AuthMiddleware) extractToken(r *http.Request) (string, error) {
	// 首先从 Header 中提取
	authHeader := r.Header.Get("Authorization")
	if authHeader != "" {
		return jwtx.ExtractTokenFromHeader(authHeader)
	}

	// 从 Query 参数中提取（适用于 WebSocket 等场景）
	token := r.URL.Query().Get("token")
	if token != "" {
		return token, nil
	}

	// 从 Cookie 中提取
	if cookie, err := r.Cookie("access_token"); err == nil {
		return cookie.Value, nil
	}

	return "", errors.New("no token found")
}

// writeErrorResponse 写入错误响应
func (m *AuthMiddleware) writeErrorResponse(w http.ResponseWriter, statusCode int, message string, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := map[string]interface{}{
		"success": false,
		"message": message,
	}

	if err != nil && statusCode >= 500 {
		// 只在服务器错误时返回详细错误信息
		response["error"] = err.Error()
	}

	json.NewEncoder(w).Encode(response)
}

// 上下文辅助函数

// GetUserClaims 从上下文中获取用户声明
func GetUserClaims(ctx context.Context) (*jwtx.Claims, bool) {
	claims, ok := ctx.Value(UserClaimsKey).(*jwtx.Claims)
	return claims, ok
}

// GetUserInfo 从上下文中获取用户信息
func GetUserInfo(ctx context.Context) (*jwtx.UserInfo, bool) {
	userInfo, ok := ctx.Value(UserInfoKey).(*jwtx.UserInfo)
	return userInfo, ok
}

// MustGetUserClaims 从上下文中获取用户声明（必须存在）
func MustGetUserClaims(ctx context.Context) *jwtx.Claims {
	claims, ok := GetUserClaims(ctx)
	if !ok {
		panic("user claims not found in context")
	}
	return claims
}

// MustGetUserInfo 从上下文中获取用户信息（必须存在）
func MustGetUserInfo(ctx context.Context) *jwtx.UserInfo {
	userInfo, ok := GetUserInfo(ctx)
	if !ok {
		panic("user info not found in context")
	}
	return userInfo
}

// GetCurrentUserID 获取当前用户ID
func GetCurrentUserID(ctx context.Context) (uint, bool) {
	if claims, ok := GetUserClaims(ctx); ok {
		return claims.UserID, true
	}
	return 0, false
}

// IsAuthenticated 检查是否已认证
func IsAuthenticated(ctx context.Context) bool {
	_, ok := GetUserClaims(ctx)
	return ok
}
