// Package jwt 封装 JWT 签发与解析，区分 access / refresh 令牌类型。
package jwt

import (
	"errors"
	"fmt"
	"time"

	jwtlib "github.com/golang-jwt/jwt/v5"
)

// 令牌类型
const (
	TypeAccess  = "access"
	TypeRefresh = "refresh"
)

// Claims 自定义载荷
type Claims struct {
	UserID   uint   `json:"uid"`
	Username string `json:"username"`
	Type     string `json:"type"`
	jwtlib.RegisteredClaims
}

// Manager JWT 管理器
type Manager struct {
	secret     []byte
	accessTTL  time.Duration
	refreshTTL time.Duration
	issuer     string
}

// New 创建 JWT 管理器
func New(secret string, accessTTL, refreshTTL time.Duration, issuer string) *Manager {
	return &Manager{secret: []byte(secret), accessTTL: accessTTL, refreshTTL: refreshTTL, issuer: issuer}
}

// AccessTTL 返回 access 令牌有效期
func (m *Manager) AccessTTL() time.Duration { return m.accessTTL }

// TokenPair 令牌对
type TokenPair struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	ExpiresIn    int64  `json:"expiresIn"`
}

// GeneratePair 生成 access + refresh 令牌
func (m *Manager) GeneratePair(userID uint, username string) (*TokenPair, error) {
	access, err := m.generate(userID, username, TypeAccess, m.accessTTL)
	if err != nil {
		return nil, err
	}
	refresh, err := m.generate(userID, username, TypeRefresh, m.refreshTTL)
	if err != nil {
		return nil, err
	}
	return &TokenPair{AccessToken: access, RefreshToken: refresh, ExpiresIn: int64(m.accessTTL.Seconds())}, nil
}

func (m *Manager) generate(userID uint, username, tokenType string, ttl time.Duration) (string, error) {
	now := time.Now()
	claims := Claims{
		UserID:   userID,
		Username: username,
		Type:     tokenType,
		RegisteredClaims: jwtlib.RegisteredClaims{
			Issuer:    m.issuer,
			Subject:   username,
			IssuedAt:  jwtlib.NewNumericDate(now),
			ExpiresAt: jwtlib.NewNumericDate(now.Add(ttl)),
		},
	}
	return jwtlib.NewWithClaims(jwtlib.SigningMethodHS256, claims).SignedString(m.secret)
}

// Parse 解析并校验令牌类型
func (m *Manager) Parse(token, expectedType string) (*Claims, error) {
	claims := &Claims{}
	parsed, err := jwtlib.ParseWithClaims(token, claims, func(t *jwtlib.Token) (any, error) {
		if _, ok := t.Method.(*jwtlib.SigningMethodHMAC); !ok {
			return nil, errors.New("非法的签名算法")
		}
		return m.secret, nil
	})
	if err != nil || !parsed.Valid {
		return nil, fmt.Errorf("令牌无效或已过期: %w", err)
	}
	if claims.Type != expectedType {
		return nil, errors.New("令牌类型不匹配")
	}
	return claims, nil
}
