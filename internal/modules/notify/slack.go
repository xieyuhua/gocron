package notify

// 发送消息到slack

import (
	"encoding/json"
	"html"
	"strconv"
	"strings"
	"time"

	"github.com/ouqiang/gocron/internal/models"
	"github.com/ouqiang/gocron/internal/modules/httpclient"
	"github.com/ouqiang/gocron/internal/modules/logger"
	"github.com/ouqiang/gocron/internal/modules/utils"
)

type Slack struct{}

type slackMessage struct {
	Text     string `json:"text"`
	Username string `json:"username"`
	Channel  string `json:"channel"`
}

func (slack *Slack) Send(msg Message) {
	model := new(models.Setting)
	slackSetting, err := model.Slack()
	if err != nil {
		logger.Error("#slack#从数据库获取slack配置失败", err)
		return
	}
	if slackSetting.Url == "" {
		logger.Error("#slack#webhook-url为空")
		return
	}
	if len(slackSetting.Channels) == 0 {
		logger.Error("#slack#channels配置为空")
		return
	}
	channels := slack.getActiveSlackChannels(slackSetting, msg)
	if len(channels) == 0 {
		logger.Warnf("#slack#未匹配到通知渠道#task_receiver_id-%s", msg.String("task_receiver_id"))
		return
	}
	logger.Debugf("#slack#发送渠道-%v", channels)
	message := msg.Clone()
	message["content"] = html.UnescapeString(parseNotifyTemplate(slackSetting.Template, message))
	for _, channel := range channels {
		slack.send(message, slackSetting.Url, channel)
	}
}

func (slack *Slack) send(msg Message, slackUrl string, channel string) {
	formatBody, err := slack.format(msg.String("content"), channel)
	if err != nil {
		logger.Errorf("#slack#消息序列化失败#channel-%s#%s", channel, err.Error())
		return
	}
	timeout := 30
	maxTimes := 3
	for i := 0; i < maxTimes; i++ {
		resp := httpclient.PostJson(slackUrl, formatBody, timeout)
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			return
		}
		logger.Errorf("#slack#发送消息失败#channel-%s#第%d次尝试#status-%d#response-%s",
			channel, i+1, resp.StatusCode, truncateBytes(resp.Body, 256))
		if i < maxTimes-1 {
			time.Sleep(2 * time.Second)
		}
	}
}

func (slack *Slack) getActiveSlackChannels(slackSetting models.Slack, msg Message) []string {
	taskReceiverIds := strings.Split(msg.String("task_receiver_id"), ",")
	channels := make([]string, 0, len(slackSetting.Channels))
	for _, v := range slackSetting.Channels {
		if utils.InStringSlice(taskReceiverIds, strconv.Itoa(v.Id)) && v.Name != "" {
			channels = append(channels, v.Name)
		}
	}

	return channels
}

// 格式化消息内容, 使用 json.Marshal 避免特殊字符破坏 JSON 结构
func (slack *Slack) format(content string, channel string) (string, error) {
	specialChars := []string{"&", "<", ">"}
	replaceChars := []string{"&amp;", "&lt;", "&gt;"}
	content = utils.ReplaceStrings(content, specialChars, replaceChars)
	body, err := json.Marshal(slackMessage{
		Text:     content,
		Username: "gocron",
		Channel:  channel,
	})
	if err != nil {
		return "", err
	}

	return string(body), nil
}
