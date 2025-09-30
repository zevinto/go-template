// pkg/jwtx/jwt.go
package jwtx

import (
	"errors"
	"fmt"
	"go-template/pkg/configx"
	"go-template/pkg/utils"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// TokenType 定义 Token 类型
type TokenType string

const (
	AccessToken  TokenType = "access"
	RefreshToken TokenType = "refresh"

	BearerPrefix = "Bearer "
)

// Claims JWT 声明
type Claims struct {
	UserID    uint      `json:"user_id"`
	Username  string    `json:"username"`
	Email     string    `json:"email,omitempty"`
	TokenType TokenType `json:"token_type"`
	jwt.RegisteredClaims
}

// TokenPair 访问令牌对
type TokenPair struct {
	AccessToken           string    `json:"access_token"`
	RefreshToken          string    `json:"refresh_token"`
	AccessTokenExpiresAt  time.Time `json:"access_token_expires_at"`
	RefreshTokenExpiresAt time.Time `json:"refresh_token_expires_at"`
	TokenType             string    `json:"token_type"`
}

// JWTManager JWT 管理器
type JWTManager struct {
	secret          []byte
	issuer          string
	accessTokenTTL  time.Duration
	refreshTokenTTL time.Duration
	signingMethod   jwt.SigningMethod
}

// NewJWTManager 创建 JWT 管理器
func NewJWTManager(config *configx.JWTConfig) (*JWTManager, error) {
	if config == nil {
		return nil, errors.New("config cannot be nil")
	}

	if len(config.Secret) < 32 {
		return nil, errors.New("secret must be at least 32 characters")
	}

	if config.Issuer == "" {
		return nil, errors.New("issuer cannot be empty")
	}

	if config.AccessTTL <= 0 {
		config.AccessTTL = 15 * time.Minute
	}

	if config.RefreshTTL <= 0 {
		config.RefreshTTL = 7 * 24 * time.Hour
	}

	return &JWTManager{
		secret:          []byte(config.Secret),
		issuer:          config.Issuer,
		accessTokenTTL:  config.AccessTTL,
		refreshTokenTTL: config.RefreshTTL,
		signingMethod:   jwt.GetSigningMethod(config.SigningMethod),
	}, nil
}

// UserInfo 用户信息
type UserInfo struct {
	UserID   uint   `json:"user_id"`
	Username string `json:"username"`
	Email    string `json:"email,omitempty"`
}

// GenerateTokenPair 生成访问令牌对
func (j *JWTManager) GenerateTokenPair(user *UserInfo) (*TokenPair, error) {
	if user == nil {
		return nil, errors.New("user info cannot be nil")
	}

	if user.UserID == 0 {
		return nil, errors.New("user ID cannot be zero")
	}

	if user.Username == "" {
		return nil, errors.New("username cannot be empty")
	}

	now := time.Now()

	// 生成访问令牌
	accessToken, accessExp, err := j.generateToken(user, AccessToken, now, j.accessTokenTTL)
	if err != nil {
		return nil, fmt.Errorf("generate access token: %w", err)
	}

	// 生成刷新令牌
	refreshToken, refreshExp, err := j.generateToken(user, RefreshToken, now, j.refreshTokenTTL)
	if err != nil {
		return nil, fmt.Errorf("generate refresh token: %w", err)
	}

	return &TokenPair{
		AccessToken:           accessToken,
		RefreshToken:          refreshToken,
		AccessTokenExpiresAt:  accessExp,
		RefreshTokenExpiresAt: refreshExp,
		TokenType:             "Bearer",
	}, nil
}

// generateToken 生成令牌
func (j *JWTManager) generateToken(user *UserInfo, tokenType TokenType, issuedAt time.Time, ttl time.Duration) (string, time.Time, error) {
	exp := issuedAt.Add(ttl)

	jti, err := utils.GenerateUUID()

	if err != nil {
		return "", time.Time{}, err
	}

	claims := &Claims{
		UserID:    user.UserID,
		Username:  user.Username,
		Email:     user.Email,
		TokenType: tokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    j.issuer,
			Subject:   fmt.Sprintf("%d", user.UserID),
			Audience:  jwt.ClaimStrings{j.issuer},
			ExpiresAt: jwt.NewNumericDate(exp),
			IssuedAt:  jwt.NewNumericDate(issuedAt),
			NotBefore: jwt.NewNumericDate(issuedAt),
			ID:        jti, // JWT ID
		},
	}

	token := jwt.NewWithClaims(j.signingMethod, claims)
	tokenString, err := token.SignedString(j.secret)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("sign token: %w", err)
	}

	return tokenString, exp, nil
}

// ParseToken 解析令牌
func (j *JWTManager) ParseToken(tokenString string) (*Claims, error) {
	if tokenString == "" {
		return nil, errors.New("token cannot be empty")
	}

	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		// 验证签名方法是否与 JWT 管理器中配置的一致
		if token.Method.Alg() != j.signingMethod.Alg() {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return j.secret, nil
	}, jwt.WithIssuer(j.issuer)) // 增加签发者验证

	if err != nil {
		return nil, fmt.Errorf("parse token: %w", err)
	}

	claims, ok := token.Claims.(*Claims)
	if !ok {
		return nil, errors.New("invalid token claims")
	}

	if !token.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}

// ValidateAccessToken 验证访问令牌
func (j *JWTManager) ValidateAccessToken(tokenString string) (*Claims, error) {
	claims, err := j.ParseToken(tokenString)
	if err != nil {
		return nil, err
	}

	if claims.TokenType != AccessToken {
		return nil, errors.New("invalid token type, expected access token")
	}

	return claims, nil
}

// ValidateRefreshToken 验证刷新令牌
func (j *JWTManager) ValidateRefreshToken(tokenString string) (*Claims, error) {
	claims, err := j.ParseToken(tokenString)
	if err != nil {
		return nil, err
	}

	if claims.TokenType != RefreshToken {
		return nil, errors.New("invalid token type, expected refresh token")
	}

	return claims, nil
}

// RefreshAccessToken 刷新访问令牌
func (j *JWTManager) RefreshAccessToken(refreshTokenString string) (*TokenPair, error) {
	// 验证刷新令牌
	claims, err := j.ValidateRefreshToken(refreshTokenString)
	if err != nil {
		return nil, fmt.Errorf("invalid refresh token: %w", err)
	}

	// 生成新的令牌对
	user := &UserInfo{
		UserID:   claims.UserID,
		Username: claims.Username,
		Email:    claims.Email,
	}

	return j.GenerateTokenPair(user)
}

// ExtractTokenFromHeader 从 Authorization header 中提取 token
func ExtractTokenFromHeader(authHeader string) (string, error) {
	if authHeader == "" {
		return "", errors.New("authorization header is empty")
	}

	token := strings.TrimPrefix(authHeader, BearerPrefix)
	if token == authHeader || token == "" {
		return "", errors.New("invalid authorization header format or token is empty")
	}

	return token, nil
}

// GetRemainingTime 获取令牌剩余有效时间
func (c *Claims) GetRemainingTime() time.Duration {
	if c.ExpiresAt == nil {
		return 0
	}

	remaining := time.Until(c.ExpiresAt.Time)
	if remaining < 0 {
		return 0
	}

	return remaining
}

// IsExpired 检查令牌是否过期
func (c *Claims) IsExpired() bool {
	if c.ExpiresAt == nil {
		return true
	}
	return c.ExpiresAt.Time.Before(time.Now())
}

// GetUserInfo 从 Claims 中获取用户信息
func (c *Claims) GetUserInfo() *UserInfo {
	return &UserInfo{
		UserID:   c.UserID,
		Username: c.Username,
		Email:    c.Email,
	}
}
