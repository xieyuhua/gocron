package utils

import (
	"crypto/md5"
	crand "crypto/rand"
	"encoding/hex"
	"fmt"
	"math/big"
	"math/rand"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/Tang-RoseChild/mahonia"
)

func RandAuthToken() string {
	buf := make([]byte, 32)
	_, err := crand.Read(buf)
	if err != nil {
		return RandString(64)
	}

	return fmt.Sprintf("%x", buf)
}

// 生成长度为length的随机字符串, 使用加密安全随机数(密码盐值等场景)
func RandString(length int64) string {
	if length <= 0 {
		return ""
	}
	sources := []byte("0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ")
	sourceLength := int64(len(sources))
	result := make([]byte, 0, length)
	max := big.NewInt(sourceLength)
	for int64(len(result)) < length {
		n, err := crand.Int(crand.Reader, max)
		if err != nil {
			break
		}
		result = append(result, sources[n.Int64()])
	}
	if int64(len(result)) == length {
		return string(result)
	}

	// 加密随机数不可用时降级
	result = result[:0]
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	for int64(len(result)) < length {
		result = append(result, sources[r.Intn(int(sourceLength))])
	}

	return string(result)
}

// ValidateHTTPURL 校验HTTP/HTTPS URL, 空字符串表示未配置
func ValidateHTTPURL(rawURL string) error {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return nil
	}
	if len(rawURL) > 2048 {
		return fmt.Errorf("URL长度不能超过2048个字符")
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("URL格式不正确")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("URL必须以http://或https://开头")
	}
	if u.Host == "" {
		return fmt.Errorf("URL缺少主机名")
	}

	return nil
}

// 生成32位MD5摘要
func Md5(str string) string {
	m := md5.New()
	m.Write([]byte(str))

	return hex.EncodeToString(m.Sum(nil))
}

// 生成0-max之间随机数
func RandNumber(max int) int {
	if max <= 0 {
		return 0
	}
	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	return r.Intn(max)
}

// GBK编码转换为UTF8
func GBK2UTF8(s string) (string, bool) {
	dec := mahonia.NewDecoder("gbk")

	return dec.ConvertStringOK(s)
}

// 批量替换字符串
func ReplaceStrings(s string, old []string, replace []string) string {
	if s == "" {
		return s
	}
	if len(old) != len(replace) {
		return s
	}

	for i, v := range old {
		s = strings.Replace(s, v, replace[i], 1000)
	}

	return s
}

func InStringSlice(slice []string, element string) bool {
	element = strings.TrimSpace(element)
	for _, v := range slice {
		if strings.TrimSpace(v) == element {
			return true
		}
	}

	return false
}

// 转义json特殊字符
func EscapeJson(s string) string {
	specialChars := []string{"\\", "\b", "\f", "\n", "\r", "\t", "\""}
	replaceChars := []string{"\\\\", "\\b", "\\f", "\\n", "\\r", "\\t", "\\\""}

	return ReplaceStrings(s, specialChars, replaceChars)
}

// 判断文件是否存在及是否有权限访问
func FileExist(file string) bool {
	_, err := os.Stat(file)
	if os.IsNotExist(err) {
		return false
	}
	if os.IsPermission(err) {
		return false
	}

	return true
}
