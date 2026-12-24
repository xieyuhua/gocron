package notify

import (
	"html"
	"time"

	"github.com/ouqiang/gocron/internal/models"
	"github.com/ouqiang/gocron/internal/modules/httpclient"
	"github.com/ouqiang/gocron/internal/modules/logger"
	"github.com/ouqiang/gocron/internal/modules/utils"
)

type WebHook struct{}

func (webHook *WebHook) Send(msg Message) {
	model := new(models.Setting)
	webHookSetting, err := model.Webhook()
	if err != nil {
		logger.Error("#webHook#从数据库获取webHook配置失败", err)
		return
	}
	if webHookSetting.Url == "" {
		logger.Error("#webHook#webhook-url为空")
		return
	}
	if err := utils.ValidateHTTPURL(webHookSetting.Url); err != nil {
		logger.Errorf("#webHook#webhook-url不合法#%s", err.Error())
		return
	}
	message := msg.Clone()
	message["name"] = utils.EscapeJson(message.String("name"))
	message["output"] = utils.EscapeJson(message.String("output"))
	message["content"] = html.UnescapeString(parseNotifyTemplate(webHookSetting.Template, message))
	webHook.send(message, webHookSetting.Url)
}

func (webHook *WebHook) send(msg Message, url string) {
	content := msg.String("content")
	timeout := 30
	maxTimes := 3
	for i := 0; i < maxTimes; i++ {
		resp := httpclient.PostJson(url, content, timeout)
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			return
		}
		logger.Errorf("#webHook#发送消息失败#第%d次尝试#status-%d#response-%s",
			i+1, resp.StatusCode, truncateBytes(resp.Body, 256))
		if i < maxTimes-1 {
			time.Sleep(2 * time.Second)
		}
	}
}
