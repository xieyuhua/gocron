package notify

// 发送消息到企业微信机器人

import (
	"encoding/json"
	"html"
	"time"
	"unicode/utf8"

	"github.com/ouqiang/gocron/internal/models"
	"github.com/ouqiang/gocron/internal/modules/httpclient"
	"github.com/ouqiang/gocron/internal/modules/logger"
	"github.com/ouqiang/gocron/internal/modules/utils"
)

// 企业微信文本消息内容最大2048字节
const weComContentMaxBytes = 2048

type WeCom struct{}

type weComMessage struct {
	MsgType string       `json:"msgtype"`
	Text    weComContent `json:"text"`
}

type weComContent struct {
	Content string `json:"content"`
}

func (weCom *WeCom) Send(msg Message) {
	model := new(models.Setting)
	weComSetting, err := model.WeCom()
	if err != nil {
		logger.Error("#wecom#从数据库获取企业微信配置失败", err)
		return
	}
	if weComSetting.Url == "" {
		logger.Error("#wecom#webhook-url为空")
		return
	}
	if err := utils.ValidateHTTPURL(weComSetting.Url); err != nil {
		logger.Errorf("#wecom#webhook-url不合法#%s", err.Error())
		return
	}
	content := parseNotifyTemplate(weComSetting.Template, msg)
	content = html.UnescapeString(content)
	content = truncateBytes(content, weComContentMaxBytes)
	weCom.send(content, weComSetting.Url)
}

func (weCom *WeCom) send(content, url string) {
	body, err := json.Marshal(weComMessage{
		MsgType: "text",
		Text:    weComContent{Content: content},
	})
	if err != nil {
		logger.Error("#wecom#消息序列化失败", err)
		return
	}
	timeout := 30
	maxTimes := 3
	for i := 0; i < maxTimes; i++ {
		resp := httpclient.PostJson(url, string(body), timeout)
		if resp.StatusCode == 200 {
			var result struct {
				ErrCode int    `json:"errcode"`
				ErrMsg  string `json:"errmsg"`
			}
			if err := json.Unmarshal([]byte(resp.Body), &result); err == nil && result.ErrCode == 0 {
				return
			}
			logger.Errorf("#wecom#发送消息失败#第%d次尝试#响应-%s", i+1, truncateBytes(resp.Body, 256))
		} else {
			logger.Errorf("#wecom#发送消息失败#第%d次尝试#status-%d#响应-%s",
				i+1, resp.StatusCode, truncateBytes(resp.Body, 256))
		}
		if i < maxTimes-1 {
			time.Sleep(2 * time.Second)
		}
	}
}

// truncateBytes 按字节截断, 保证不截断UTF-8字符
func truncateBytes(s string, maxBytes int) string {
	if maxBytes <= 0 || s == "" {
		return ""
	}
	if len(s) <= maxBytes {
		return s
	}
	i := maxBytes
	for i > 0 && !utf8.RuneStart(s[i]) {
		i--
	}

	return s[:i]
}
