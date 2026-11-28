// Package s2s 机器票（OAuth2 client_credentials，HS256）纯逻辑：签发 / 验签 / 调用方凭据校验。
// 与其它业务仓同构；本仓机器面受众固定为 observability:internal。
package s2s

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	jwtlib "github.com/golang-jwt/jwt/v4"
)

const (
	// S2STTL 换发的 S2S access token 默认有效期。
	S2STTL = 30 * time.Minute
	// HeaderClientID 验签通过后重建的不可伪造调用方标识头。
	HeaderClientID = "X-Client-Id"
	// Audience 本仓机器面唯一受众。
	Audience = "observability:internal"
)

// S2SClaims 是 S2S access token 的载荷。
type S2SClaims struct {
	ClientID string `json:"cid"`
	jwtlib.StandardClaims
}

// Issue 用 secret 给 clientID 签发 audience=observability:internal 的 HS256 JWT。
func Issue(secret, issuer, clientID string, ttl time.Duration) (string, error) {
	if ttl <= 0 {
		ttl = S2STTL
	}
	if secret == "" {
		return "", errors.New("S2S 密钥未配置")
	}
	now := time.Now()
	claims := S2SClaims{
		ClientID: clientID,
		StandardClaims: jwtlib.StandardClaims{
			Issuer:    issuer,
			Subject:   clientID,
			Audience:  Audience,
			ExpiresAt: now.Add(ttl).Unix(),
			IssuedAt:  now.Unix(),
			Id:        randomHex(16),
		},
	}
	return jwtlib.NewWithClaims(jwtlib.SigningMethodHS256, claims).SignedString([]byte(secret))
}

// Verify 验 HS256 JWT：签名 + 受众 + 过期，返回调用方 clientID。
func Verify(secret, raw string) (string, error) {
	if secret == "" {
		return "", errors.New("S2S 密钥未配置")
	}
	parsed, err := jwtlib.ParseWithClaims(raw, &S2SClaims{}, func(t *jwtlib.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwtlib.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("非预期签名算法: %v", t.Header["alg"])
		}
		return []byte(secret), nil
	})
	if err != nil {
		return "", err
	}
	c, ok := parsed.Claims.(*S2SClaims)
	if !ok || !parsed.Valid {
		return "", errors.New("无效的令牌")
	}
	if !c.VerifyAudience(Audience, true) {
		return "", errors.New("令牌受众不匹配")
	}
	return c.ClientID, nil
}

type ctxKey struct{}

// WithPrincipal 注入已验签的调用方 clientID。
func WithPrincipal(ctx context.Context, clientID string) context.Context {
	return context.WithValue(ctx, ctxKey{}, clientID)
}

// PrincipalFromContext 取已验签的调用方 clientID（无则空串）。
func PrincipalFromContext(ctx context.Context) string {
	if v, ok := ctx.Value(ctxKey{}).(string); ok {
		return v
	}
	return ""
}

// ClientEntry 入站注册表条目：存在即授权，条目不重复记身份。
type ClientEntry struct {
	ClientSecret string
}

// AuthenticateClient 常量时间比对调用方凭据。空 clientID / 空口令一律拒绝。
func AuthenticateClient(clients map[string]ClientEntry, clientID, clientSecret string) bool {
	if clientID == "" || clientSecret == "" {
		return false
	}
	c, ok := clients[clientID]
	if !ok || c.ClientSecret == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(clientSecret), []byte(c.ClientSecret)) == 1
}

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
