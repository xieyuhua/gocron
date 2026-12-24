package notify

import (
	"strconv"
	"strings"
	"time"

	"github.com/go-gomail/gomail"
	"github.com/ouqiang/gocron/internal/models"
	"github.com/ouqiang/gocron/internal/modules/logger"
	"github.com/ouqiang/gocron/internal/modules/utils"
)

// @author qiang.ou<qingqianludao@gmail.com>
// @date 2017/5/1-00:19

type Mail struct {
}

func (mail *Mail) Send(msg Message) {
	model := new(models.Setting)
	mailSetting, err := model.Mail()
	if err != nil {
		logger.Error("#mail#从数据库获取mail配置失败", err)
		return
	}
	if mailSetting.Host == "" {
		logger.Error("#mail#Host为空")
		return
	}
	if mailSetting.Port == 0 {
		logger.Error("#mail#Port为空")
		return
	}
	if mailSetting.User == "" {
		logger.Error("#mail#User为空")
		return
	}
	if mailSetting.Password == "" {
		logger.Error("#mail#Password为空")
		return
	}
	toUsers := mail.getActiveMailUsers(mailSetting, msg)
	if len(toUsers) == 0 {
		logger.Warnf("#mail#未匹配到通知接收人#task_receiver_id-%s", msg.String("task_receiver_id"))
		return
	}
	message := msg.Clone()
	message["content"] = parseNotifyTemplate(mailSetting.Template, message)
	mail.send(mailSetting, toUsers, message)
}

func (mail *Mail) send(mailSetting models.Mail, toUsers []string, msg Message) {
	body := msg.String("content")
	body = strings.ReplaceAll(body, "\n", "<br>")
	gomailMessage := gomail.NewMessage()
	gomailMessage.SetHeader("From", mailSetting.User)
	gomailMessage.SetHeader("To", toUsers...)
	gomailMessage.SetHeader("Subject", "gocron-定时任务通知")
	gomailMessage.SetBody("text/html", body)
	mailer := gomail.NewDialer(mailSetting.Host, mailSetting.Port,
		mailSetting.User, mailSetting.Password)
	maxTimes := 3
	for i := 0; i < maxTimes; i++ {
		err := mailer.DialAndSend(gomailMessage)
		if err == nil {
			return
		}
		logger.Errorf("#mail#发送消息失败#第%d次尝试#%s", i+1, err.Error())
		if i < maxTimes-1 {
			time.Sleep(2 * time.Second)
		}
	}
}

func (mail *Mail) getActiveMailUsers(mailSetting models.Mail, msg Message) []string {
	taskReceiverIds := strings.Split(msg.String("task_receiver_id"), ",")
	users := make([]string, 0, len(mailSetting.MailUsers))
	for _, v := range mailSetting.MailUsers {
		if utils.InStringSlice(taskReceiverIds, strconv.Itoa(v.Id)) && v.Email != "" {
			users = append(users, v.Email)
		}
	}

	return users
}
