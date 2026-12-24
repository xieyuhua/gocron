package user

import (
	"testing"
	"time"

	"github.com/dgrijalva/jwt-go"
	"github.com/ouqiang/gocron/internal/modules/app"
	"github.com/ouqiang/gocron/internal/modules/setting"
)

func TestParseAuthToken(t *testing.T) {
	oldSetting := app.Setting
	app.Setting = &setting.Setting{AuthSecret: "unit-test-secret"}
	defer func() { app.Setting = oldSetting }()

	claims := jwt.MapClaims{
		"exp":      time.Now().Add(time.Hour).Unix(),
		"uid":      1,
		"username": "admin",
		"is_admin": 1,
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(app.Setting.AuthSecret))
	if err != nil {
		t.Fatalf("签名失败: %s", err)
	}
	parsed, err := parseAuthToken(signed)
	if err != nil {
		t.Fatalf("解析有效token失败: %s", err)
	}
	uid, ok := parseIntClaim(parsed["uid"])
	if !ok || uid != 1 {
		t.Fatalf("uid 解析错误: %v, ok=%v", parsed["uid"], ok)
	}
	if name, ok := parsed["username"].(string); !ok || name != "admin" {
		t.Fatalf("username 解析错误: %v", parsed["username"])
	}

	// 错误签名密钥
	token = jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	badSigned, _ := token.SignedString([]byte("wrong-secret"))
	if _, err := parseAuthToken(badSigned); err == nil {
		t.Fatalf("错误签名应解析失败")
	}

	// 过期token
	expiredClaims := jwt.MapClaims{
		"exp":      time.Now().Add(-time.Hour).Unix(),
		"uid":      1,
		"username": "admin",
		"is_admin": 1,
	}
	token = jwt.NewWithClaims(jwt.SigningMethodHS256, expiredClaims)
	expired, _ := token.SignedString([]byte(app.Setting.AuthSecret))
	if _, err := parseAuthToken(expired); err == nil {
		t.Fatalf("过期token应解析失败")
	}

	// 不安全的none算法
	noneToken := jwt.NewWithClaims(jwt.SigningMethodNone, claims)
	noneSigned, err := noneToken.SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err == nil {
		if _, err := parseAuthToken(noneSigned); err == nil {
			t.Fatalf("none算法token应解析失败")
		}
	}

	if _, err := parseAuthToken("not-a-jwt"); err == nil {
		t.Fatalf("非法token应解析失败")
	}
}

func TestValidatePassword(t *testing.T) {
	if err := validatePassword("12345"); err == nil {
		t.Errorf("5位密码应校验失败")
	}
	if err := validatePassword("123456"); err != nil {
		t.Errorf("6位密码应校验成功: %s", err)
	}
	if err := validatePassword(string(make([]byte, 64))); err != nil {
		t.Errorf("64位密码应校验成功: %s", err)
	}
	if err := validatePassword(string(make([]byte, 65))); err == nil {
		t.Errorf("65位密码应校验失败")
	}
}

func TestParseIntClaim(t *testing.T) {
	valid := []interface{}{float64(1), 1, int64(2)}
	for _, v := range valid {
		if _, ok := parseIntClaim(v); !ok {
			t.Errorf("parseIntClaim(%v) 应解析成功", v)
		}
	}
	invalid := []interface{}{1.5, "1", nil, float64(1 << 40), int64(1 << 40)}
	for _, v := range invalid {
		if _, ok := parseIntClaim(v); ok {
			t.Errorf("parseIntClaim(%v) 不应解析成功", v)
		}
	}
}
