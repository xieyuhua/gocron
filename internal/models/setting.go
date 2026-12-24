package models

import (
	"encoding/json"

	"github.com/ouqiang/gocron/internal/modules/logger"
)

type Setting struct {
	Id    int    `xorm:"int pk autoincr"`
	Code  string `xorm:"varchar(32) notnull"`
	Key   string `xorm:"varchar(64) notnull"`
	Value string `xorm:"varchar(4096) notnull default '' "`
}

const slackTemplate = `
任务ID:  {{.TaskId}}
任务名称: {{.TaskName}}
状态:    {{.Status}}
执行结果: {{.Result}}
备注: {{.Remark}}
`
const emailTemplate = `
任务ID:  {{.TaskId}}
任务名称: {{.TaskName}}
状态:    {{.Status}}
执行结果: {{.Result}}
备注: {{.Remark}}
`
const webhookTemplate = `
{
  "task_id": "{{.TaskId}}",
  "task_name": "{{.TaskName}}",
  "status": "{{.Status}}",
  "result": "{{.Result}}",
  "remark": "{{.Remark}}"
}
`
const weComTemplate = `
任务ID:  {{.TaskId}}
任务名称: {{.TaskName}}
状态:    {{.Status}}
执行结果: {{.Result}}
备注: {{.Remark}}
`

const (
	SlackCode        = "slack"
	SlackUrlKey      = "url"
	SlackTemplateKey = "template"
	SlackChannelKey  = "channel"
)

const (
	WeComCode        = "wecom"
	WeComUrlKey      = "url"
	WeComTemplateKey = "template"
)

const (
	MailCode        = "mail"
	MailTemplateKey = "template"
	MailServerKey   = "server"
	MailUserKey     = "user"
)

const (
	WebhookCode        = "webhook"
	WebhookTemplateKey = "template"
	WebhookUrlKey      = "url"
)

// 初始化基本字段 邮件、slack等
func (setting *Setting) InitBasicField() error {
	items := []Setting{
		{Code: SlackCode, Key: SlackUrlKey, Value: ""},
		{Code: SlackCode, Key: SlackTemplateKey, Value: slackTemplate},
		{Code: MailCode, Key: MailServerKey, Value: ""},
		{Code: MailCode, Key: MailTemplateKey, Value: emailTemplate},
		{Code: WebhookCode, Key: WebhookTemplateKey, Value: webhookTemplate},
		{Code: WebhookCode, Key: WebhookUrlKey, Value: ""},
		{Code: WeComCode, Key: WeComUrlKey, Value: ""},
		{Code: WeComCode, Key: WeComTemplateKey, Value: weComTemplate},
	}
	for i := range items {
		if _, err := Db.Insert(&items[i]); err != nil {
			return err
		}
	}

	return nil
}

// updateValues 事务内幂等更新配置项, 不存在则插入
func (setting *Setting) updateValues(code string, values map[string]string) error {
	session := Db.NewSession()
	defer session.Close()
	if err := session.Begin(); err != nil {
		return err
	}
	for key, value := range values {
		exists, err := session.Exist(&Setting{Code: code, Key: key})
		if err != nil {
			session.Rollback()
			return err
		}
		if exists {
			if _, err := session.Cols("value").Update(&Setting{Value: value}, &Setting{Code: code, Key: key}); err != nil {
				session.Rollback()
				return err
			}
			continue
		}
		if _, err := session.Insert(&Setting{Code: code, Key: key, Value: value}); err != nil {
			session.Rollback()
			return err
		}
	}
	if err := session.Commit(); err != nil {
		return err
	}

	return nil
}

// region slack配置

type Slack struct {
	Url      string    `json:"url"`
	Channels []Channel `json:"channels"`
	Template string    `json:"template"`
}

type Channel struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

func (setting *Setting) Slack() (Slack, error) {
	list := make([]Setting, 0)
	err := Db.Where("code = ?", SlackCode).Find(&list)
	slack := Slack{}
	if err != nil {
		return slack, err
	}

	setting.formatSlack(list, &slack)

	return slack, err
}

func (setting *Setting) formatSlack(list []Setting, slack *Slack) {
	for _, v := range list {
		switch v.Key {
		case SlackUrlKey:
			slack.Url = v.Value
		case SlackTemplateKey:
			slack.Template = v.Value
		default:
			slack.Channels = append(slack.Channels, Channel{
				v.Id, v.Value,
			})
		}
	}
}

func (setting *Setting) UpdateSlack(url, template string) error {
	return setting.updateValues(SlackCode, map[string]string{
		SlackUrlKey:      url,
		SlackTemplateKey: template,
	})
}

// 创建slack渠道
func (setting *Setting) CreateChannel(channel string) (int64, error) {
	setting.Code = SlackCode
	setting.Key = SlackChannelKey
	setting.Value = channel

	return Db.Insert(setting)
}

func (setting *Setting) IsChannelExist(channel string) bool {
	setting.Code = SlackCode
	setting.Key = SlackChannelKey
	setting.Value = channel

	count, _ := Db.Count(setting)

	return count > 0
}

// 删除slack渠道
func (setting *Setting) RemoveChannel(id int) (int64, error) {
	setting.Code = SlackCode
	setting.Key = SlackChannelKey
	setting.Id = id
	return Db.Delete(setting)
}

// endregion

type Mail struct {
	Host      string     `json:"host"`
	Port      int        `json:"port"`
	User      string     `json:"user"`
	Password  string     `json:"password"`
	MailUsers []MailUser `json:"mail_users"`
	Template  string     `json:"template"`
}

type MailUser struct {
	Id       int    `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

// region 邮件配置
func (setting *Setting) Mail() (Mail, error) {
	list := make([]Setting, 0)
	err := Db.Where("code = ?", MailCode).Find(&list)
	mail := Mail{MailUsers: make([]MailUser, 0)}
	if err != nil {
		return mail, err
	}

	setting.formatMail(list, &mail)

	return mail, err
}

func (setting *Setting) formatMail(list []Setting, mail *Mail) {
	for _, v := range list {
		switch v.Key {
		case MailServerKey:
			if err := json.Unmarshal([]byte(v.Value), mail); err != nil {
				logger.Warnf("#setting#解析邮件服务配置失败#%s", err.Error())
			}
		case MailUserKey:
			mailUser := MailUser{}
			if err := json.Unmarshal([]byte(v.Value), &mailUser); err != nil {
				logger.Warnf("#setting#解析邮件用户配置失败#%s", err.Error())
				continue
			}
			mailUser.Id = v.Id
			mail.MailUsers = append(mail.MailUsers, mailUser)
		case MailTemplateKey:
			mail.Template = v.Value
		}

	}
}

func (setting *Setting) UpdateMail(config, template string) error {
	return setting.updateValues(MailCode, map[string]string{
		MailServerKey:   config,
		MailTemplateKey: template,
	})
}

func (setting *Setting) CreateMailUser(username, email string) (int64, error) {
	setting.Code = MailCode
	setting.Key = MailUserKey
	mailUser := MailUser{0, username, email}
	jsonByte, err := json.Marshal(mailUser)
	if err != nil {
		return 0, err
	}
	setting.Value = string(jsonByte)

	return Db.Insert(setting)
}

func (setting *Setting) RemoveMailUser(id int) (int64, error) {
	setting.Code = MailCode
	setting.Key = MailUserKey
	setting.Id = id
	return Db.Delete(setting)
}

type WebHook struct {
	Url      string `json:"url"`
	Template string `json:"template"`
}

func (setting *Setting) Webhook() (WebHook, error) {
	list := make([]Setting, 0)
	err := Db.Where("code = ?", WebhookCode).Find(&list)
	webHook := WebHook{}
	if err != nil {
		return webHook, err
	}

	setting.formatWebhook(list, &webHook)

	return webHook, err
}

func (setting *Setting) formatWebhook(list []Setting, webHook *WebHook) {
	for _, v := range list {
		switch v.Key {
		case WebhookUrlKey:
			webHook.Url = v.Value
		case WebhookTemplateKey:
			webHook.Template = v.Value
		}

	}
}

func (setting *Setting) UpdateWebHook(url, template string) error {
	return setting.updateValues(WebhookCode, map[string]string{
		WebhookUrlKey:      url,
		WebhookTemplateKey: template,
	})
}

// endregion

// region 企业微信机器人配置

type WeCom struct {
	Url      string `json:"url"`
	Template string `json:"template"`
}

func (setting *Setting) WeCom() (WeCom, error) {
	list := make([]Setting, 0)
	err := Db.Where("code = ?", WeComCode).Find(&list)
	weCom := WeCom{Template: weComTemplate}
	if err != nil {
		return weCom, err
	}

	hasTemplate := false
	for _, v := range list {
		switch v.Key {
		case WeComUrlKey:
			weCom.Url = v.Value
		case WeComTemplateKey:
			weCom.Template = v.Value
			hasTemplate = true
		}
	}
	// 兼容旧版本数据库, 缺少模板时使用默认模板(读取操作不再写库)
	if !hasTemplate {
		weCom.Template = weComTemplate
	}

	return weCom, nil
}

func (setting *Setting) UpdateWeCom(url, template string) error {
	return setting.updateValues(WeComCode, map[string]string{
		WeComUrlKey:      url,
		WeComTemplateKey: template,
	})
}

// endregion
