package notify

// 发送消息到企业微信机器人

import (
	"encoding/json"
	"html"
	"time"

	"github.com/ouqiang/gocron/internal/models"
	"github.com/ouqiang/gocron/internal/modules/httpclient"
	"github.com/ouqiang/gocron/internal/modules/logger"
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
	logger.Debugf("%+v", weComSetting)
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
	i := 0
	for i < maxTimes {
		resp := httpclient.PostJson(url, string(body), timeout)
		if resp.StatusCode == 200 {
			var result struct {
				ErrCode int    `json:"errcode"`
				ErrMsg  string `json:"errmsg"`
			}
			if err := json.Unmarshal([]byte(resp.Body), &result); err == nil && result.ErrCode == 0 {
				break
			}
			logger.Errorf("wecom#发送消息失败#%s#消息内容-%s", resp.Body, content)
		} else {
			logger.Errorf("wecom#发送消息失败#%s#消息内容-%s", resp.Body, content)
		}
		i += 1
		if i < maxTimes {
			time.Sleep(2 * time.Second)
		}
	}
}

// truncateBytes 按字节截断, 保证不截断UTF-8字符
func truncateBytes(s string, maxBytes int) string {
	if len(s) <= maxBytes {
		return s
	}
	i := maxBytes
	for i > 0 && s[i]&0xC0 == 0x80 {
		i--
	}

	return s[:i]
}
