package notify

import (
	"bytes"
	"fmt"
	"html/template"
	"strings"
	"time"

	"github.com/ouqiang/gocron/internal/modules/logger"
)

type Message map[string]interface{}

type Notifiable interface {
	Send(msg Message)
}

var queue = make(chan Message, 100)

func init() {
	go run()
}

// 把消息推入队列
func Push(msg Message) {
	if msg == nil {
		logger.Error("#notify#推送了空消息")
		return
	}
	queue <- msg
}

// String 安全获取消息中的字符串字段, 避免类型断言 panic
func (msg Message) String(key string) string {
	value, ok := msg[key]
	if !ok || value == nil {
		return ""
	}
	if str, ok := value.(string); ok {
		return str
	}

	return fmt.Sprint(value)
}

// Clone 复制消息, 避免各通知发送器并发修改同一 map
func (msg Message) Clone() Message {
	clone := make(Message, len(msg))
	for key, value := range msg {
		clone[key] = value
	}

	return clone
}

func run() {
	for msg := range queue {
		// 根据任务配置发送通知
		dispatch(msg)
		time.Sleep(1 * time.Second)
	}
}

func dispatch(msg Message) {
	taskType, taskTypeOk := int8Value(msg, "task_type")
	_, taskReceiverIdOk := msg["task_receiver_id"]
	name, nameOk := msg["name"]
	output, outputOk := msg["output"]
	status, statusOk := msg["status"]
	if !taskTypeOk || !taskReceiverIdOk || !nameOk || !outputOk || !statusOk {
		logger.Errorf("#notify#参数不完整#task_type-%v#name-%v", msg["task_type"], name)
		return
	}
	message := msg.Clone()
	message["content"] = fmt.Sprintf("============\n============\n============\n任务名称: %v\n状态: %v\n输出:\n %v\n", name, status, output)
	// 仅记录任务标识, 不输出可能包含敏感信息的任务输出
	logger.Debugf("#notify#分发通知#task_type-%d#task_id-%v#task_name-%v", taskType, msg["task_id"], name)
	switch taskType {
	case 1:
		// 邮件
		mail := Mail{}
		go mail.Send(message)
	case 2:
		// Slack
		slack := Slack{}
		go slack.Send(message)
	case 3:
		// WebHook
		webHook := WebHook{}
		go webHook.Send(message)
	case 4:
		// 企业微信机器人
		weCom := WeCom{}
		go weCom.Send(message)
	default:
		logger.Warnf("#notify#未知通知类型#%d", taskType)
	}
}

func int8Value(msg Message, key string) (int8, bool) {
	value, ok := msg[key]
	if !ok || value == nil {
		return 0, false
	}
	switch v := value.(type) {
	case int8:
		return v, true
	case int:
		if v < -128 || v > 127 {
			return 0, false
		}
		return int8(v), true
	case int16:
		if v < -128 || v > 127 {
			return 0, false
		}
		return int8(v), true
	case int32:
		if v < -128 || v > 127 {
			return 0, false
		}
		return int8(v), true
	case int64:
		if v < -128 || v > 127 {
			return 0, false
		}
		return int8(v), true
	case uint8:
		if v > 127 {
			return 0, false
		}
		return int8(v), true
	default:
		return 0, false
	}
}

func parseNotifyTemplate(notifyTemplate string, msg Message) string {
	if strings.TrimSpace(notifyTemplate) == "" {
		return fmt.Sprintf("任务名称: %s\n状态: %s\n输出:\n %s\n", msg.String("name"), msg.String("status"), msg.String("output"))
	}
	tmpl, err := template.New("notify").Parse(notifyTemplate)
	if err != nil {
		return fmt.Sprintf("解析通知模板失败: %s", err)
	}
	var buf bytes.Buffer
	err = tmpl.Execute(&buf, map[string]interface{}{
		"TaskId":   msg["task_id"],
		"TaskName": msg["name"],
		"Status":   msg["status"],
		"Result":   msg["output"],
		"Remark":   msg["remark"],
	})
	if err != nil {
		return fmt.Sprintf("渲染通知模板失败: %s", err)
	}

	return buf.String()
}
