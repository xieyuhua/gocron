package manage

import (
	"encoding/json"
	"fmt"
	"net/mail"
	"strings"

	"github.com/ouqiang/gocron/internal/models"
	"github.com/ouqiang/gocron/internal/modules/logger"
	"github.com/ouqiang/gocron/internal/modules/utils"
	"gopkg.in/macaron.v1"
)

const (
	maxSettingValueLength = 4096 // 与 setting.value 字段长度一致
	maxSlackChannelLength = 100
)

func validateTemplate(template string) error {
	if strings.TrimSpace(template) == "" {
		return fmt.Errorf("通知模板不能为空")
	}
	if len(template) > maxSettingValueLength {
		return fmt.Errorf("通知模板长度不能超过%d个字节", maxSettingValueLength)
	}

	return nil
}

func validateNotifyConfig(url, template string) error {
	if err := utils.ValidateHTTPURL(url); err != nil {
		return err
	}

	return validateTemplate(template)
}

func Slack(ctx *macaron.Context) string {
	settingModel := new(models.Setting)
	slack, err := settingModel.Slack()
	jsonResp := utils.JsonResponse{}
	if err != nil {
		logger.Error(err)
		return jsonResp.Success(utils.SuccessContent, nil)

	}

	return jsonResp.Success(utils.SuccessContent, slack)
}

func UpdateSlack(ctx *macaron.Context) string {
	url := ctx.QueryTrim("url")
	template := ctx.QueryTrim("template")
	jsonResp := utils.JsonResponse{}
	if err := validateNotifyConfig(url, template); err != nil {
		return jsonResp.CommonFailure(err.Error())
	}
	settingModel := new(models.Setting)
	err := settingModel.UpdateSlack(url, template)

	return utils.JsonResponseByErr(err)
}

func CreateSlackChannel(ctx *macaron.Context) string {
	channel := ctx.QueryTrim("channel")
	jsonResp := utils.JsonResponse{}
	if channel == "" {
		return jsonResp.CommonFailure("Channel不能为空")
	}
	if len(channel) > maxSlackChannelLength {
		return jsonResp.CommonFailure(fmt.Sprintf("Channel长度不能超过%d个字符", maxSlackChannelLength))
	}
	settingModel := new(models.Setting)
	if settingModel.IsChannelExist(channel) {
		return jsonResp.CommonFailure("Channel已存在")
	}
	_, err := settingModel.CreateChannel(channel)

	return utils.JsonResponseByErr(err)
}

func RemoveSlackChannel(ctx *macaron.Context) string {
	id := ctx.ParamsInt(":id")
	settingModel := new(models.Setting)
	_, err := settingModel.RemoveChannel(id)

	return utils.JsonResponseByErr(err)
}

// endregion

// region 邮件
func Mail(ctx *macaron.Context) string {
	settingModel := new(models.Setting)
	mail, err := settingModel.Mail()
	jsonResp := utils.JsonResponse{}
	if err != nil {
		logger.Error(err)
		return jsonResp.Success(utils.SuccessContent, nil)
	}

	return jsonResp.Success("", mail)
}

type MailServerForm struct {
	Host     string `binding:"Required;MaxSize(100)"`
	Port     int    `binding:"Required;Range(1,65535)"`
	User     string `binding:"Required;MaxSize(64);Email"`
	Password string `binding:"Required;MaxSize(64)"`
}

func UpdateMail(ctx *macaron.Context, form MailServerForm) string {
	jsonResp := utils.JsonResponse{}
	template := ctx.QueryTrim("template")
	if err := validateTemplate(template); err != nil {
		return jsonResp.CommonFailure(err.Error())
	}
	jsonByte, err := json.Marshal(form)
	if err != nil {
		logger.Errorf("序列化邮件配置失败: %s", err.Error())
		return jsonResp.CommonFailure("保存失败")
	}
	settingModel := new(models.Setting)
	err = settingModel.UpdateMail(string(jsonByte), template)

	return utils.JsonResponseByErr(err)
}

func CreateMailUser(ctx *macaron.Context) string {
	username := ctx.QueryTrim("username")
	email := ctx.QueryTrim("email")
	jsonResp := utils.JsonResponse{}
	if username == "" || email == "" {
		return jsonResp.CommonFailure("用户名、邮箱均不能为空")
	}
	if len(username) > 64 || len(email) > 100 {
		return jsonResp.CommonFailure("用户名或邮箱长度超出限制")
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return jsonResp.CommonFailure("邮箱格式不正确")
	}
	settingModel := new(models.Setting)
	_, err = settingModel.CreateMailUser(username, email)

	return utils.JsonResponseByErr(err)
}

func RemoveMailUser(ctx *macaron.Context) string {
	id := ctx.ParamsInt(":id")
	settingModel := new(models.Setting)
	_, err := settingModel.RemoveMailUser(id)

	return utils.JsonResponseByErr(err)
}

func WebHook(ctx *macaron.Context) string {
	settingModel := new(models.Setting)
	webHook, err := settingModel.Webhook()
	jsonResp := utils.JsonResponse{}
	if err != nil {
		logger.Error(err)
		return jsonResp.Success(utils.SuccessContent, nil)
	}

	return jsonResp.Success("", webHook)
}

func UpdateWebHook(ctx *macaron.Context) string {
	url := ctx.QueryTrim("url")
	template := ctx.QueryTrim("template")
	jsonResp := utils.JsonResponse{}
	if err := validateNotifyConfig(url, template); err != nil {
		return jsonResp.CommonFailure(err.Error())
	}
	settingModel := new(models.Setting)
	err := settingModel.UpdateWebHook(url, template)

	return utils.JsonResponseByErr(err)
}

// endregion

// region 企业微信机器人
func WeCom(ctx *macaron.Context) string {
	settingModel := new(models.Setting)
	weCom, err := settingModel.WeCom()
	jsonResp := utils.JsonResponse{}
	if err != nil {
		logger.Error(err)
		return jsonResp.Success(utils.SuccessContent, nil)
	}

	return jsonResp.Success("", weCom)
}

func UpdateWeCom(ctx *macaron.Context) string {
	url := ctx.QueryTrim("url")
	template := ctx.QueryTrim("template")
	jsonResp := utils.JsonResponse{}
	if err := validateNotifyConfig(url, template); err != nil {
		return jsonResp.CommonFailure(err.Error())
	}
	settingModel := new(models.Setting)
	err := settingModel.UpdateWeCom(url, template)

	return utils.JsonResponseByErr(err)
}

// endregion
