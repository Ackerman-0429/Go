package token

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

const cookieName = "goshop_token"
const lifetime = 2 * time.Hour

var localKey = func() []byte {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		panic(err)
	}
	return key
}()

func Key(ctx context.Context) []byte {
	secret := g.Cfg().MustGet(ctx, "auth.jwtSecret", "").String()
	if len(secret) >= 32 {
		return []byte(secret)
	}
	return localKey
}

const header = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9"

type claims struct {
	PasswordVersion string `json:"pv"`
	Issuer          string `json:"iss"`
	Subject         string `json:"sub"`
	Expiration      int64  `json:"exp"`
}

func sign(ctx context.Context, data string) []byte {
	mac := hmac.New(sha256.New, Key(ctx))
	mac.Write([]byte(data))
	return mac.Sum(nil)
}

func PasswordVersion(ctx context.Context, hash string) string {
	mac := hmac.New(sha256.New, Key(ctx))
	mac.Write([]byte("password-version:" + hash))
	return hex.EncodeToString(mac.Sum(nil))
}

func Issue(ctx context.Context, id uint64, hash string) (string, error) {
	body, err := json.Marshal(claims{PasswordVersion(ctx, hash), "goshop", strconv.FormatUint(id, 10), time.Now().Add(lifetime).Unix()})
	if err != nil {
		return "", err
	}
	data := header + "." + base64.RawURLEncoding.EncodeToString(body)
	return data + "." + base64.RawURLEncoding.EncodeToString(sign(ctx, data)), nil
}

func Read(r *http.Request) (uint64, string) {
	var raw string
	if header := r.Header.Get("Authorization"); header != "" {
		scheme, value, ok := strings.Cut(header, " ")
		if !ok || !strings.EqualFold(scheme, "Bearer") {
			return 0, ""
		}
		raw = value
	} else if cookie, err := r.Cookie(cookieName); err == nil {
		raw = cookie.Value
	}
	parts := strings.Split(raw, ".")
	if len(parts) != 3 || parts[0] != header {
		return 0, ""
	}
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || !hmac.Equal(signature, sign(r.Context(), parts[0]+"."+parts[1])) {
		return 0, ""
	}
	body, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return 0, ""
	}
	var data claims
	if json.Unmarshal(body, &data) != nil || data.Issuer != "goshop" || time.Now().Unix() >= data.Expiration {
		return 0, ""
	}
	id, _ := strconv.ParseUint(data.Subject, 10, 64)
	return id, data.PasswordVersion
}

func SetCookie(w http.ResponseWriter, r *http.Request, value string) {
	maxAge := int(lifetime.Seconds())
	if value == "" {
		maxAge = -1
	}
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: value, Path: "/", HttpOnly: true,
		Secure:   r.TLS != nil || g.Cfg().MustGet(r.Context(), "auth.secureCookie", false).Bool(),
		SameSite: http.SameSiteStrictMode, MaxAge: maxAge})
}
