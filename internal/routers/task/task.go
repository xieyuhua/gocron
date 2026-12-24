package task

import (
	"errors"
	"strconv"
	"strings"

	"github.com/ouqiang/goutil"

	"github.com/go-macaron/binding"
	"github.com/jakecoffman/cron"
	"github.com/ouqiang/gocron/internal/models"
	"github.com/ouqiang/gocron/internal/modules/logger"
	"github.com/ouqiang/gocron/internal/modules/utils"
	"github.com/ouqiang/gocron/internal/routers/base"
	"github.com/ouqiang/gocron/internal/service"
	"gopkg.in/macaron.v1"
)

type TaskForm struct {
	Id               int
	Level            models.TaskLevel `binding:"Required;In(1,2)"`
	DependencyStatus models.TaskDependencyStatus
	DependencyTaskId string `binding:"MaxSize(64)"`
	Name             string `binding:"Required;MaxSize(32)"`
	Spec             string `binding:"MaxSize(64)"`
	Protocol         models.TaskProtocol   `binding:"In(1,2)"`
	Command          string                `binding:"Required;MaxSize(256)"`
	HttpMethod       models.TaskHTTPMethod `binding:"In(1,2)"`
	Timeout          int                   `binding:"Range(0,86400)"`
	Multi            int8                  `binding:"In(1,2)"`
	RetryTimes       int8
	RetryInterval    int16
	HostId           string
	Tag              string `binding:"MaxSize(32)"`
	Remark           string `binding:"MaxSize(100)"`
	NotifyStatus     int8   `binding:"In(1,2,3,4)"`
	NotifyType       int8   `binding:"In(1,2,3,4,5)"`
	NotifyReceiverId string `binding:"MaxSize(256)"`
	NotifyKeyword    string `binding:"MaxSize(128)"`
}

func (f TaskForm) Error(ctx *macaron.Context, errs binding.Errors) {
	if len(errs) == 0 {
		return
	}
	json := utils.JsonResponse{}
	content := json.CommonFailure("表单验证失败, 请检测输入")

	ctx.Resp.Write([]byte(content))
}

// 首页
func Index(ctx *macaron.Context) string {
	jsonResp := utils.JsonResponse{}
	taskModel := new(models.Task)
	queryParams := parseQueryParams(ctx)
	total, err := taskModel.Total(queryParams)
	if err != nil {
		logger.Error(err)
		return jsonResp.CommonFailure("获取任务列表失败", err)
	}
	tasks, err := taskModel.List(queryParams)
	if err != nil {
		logger.Error(err)
		return jsonResp.CommonFailure("获取任务列表失败", err)
	}
	for i, item := range tasks {
		tasks[i].NextRunTime = service.ServiceTask.NextRunTime(item)
	}

	return jsonResp.Success(utils.SuccessContent, map[string]interface{}{
		"total": total,
		"data":  tasks,
	})
}

// Detail 任务详情
func Detail(ctx *macaron.Context) string {
	id := ctx.ParamsInt(":id")
	taskModel := new(models.Task)
	task, err := taskModel.Detail(id)
	jsonResp := utils.JsonResponse{}
	if err != nil || task.Id == 0 {
		logger.Errorf("编辑任务#获取任务详情失败#任务ID-%d", id)
		return jsonResp.Success(utils.SuccessContent, nil)
	}

	return jsonResp.Success(utils.SuccessContent, task)
}

// 保存任务  todo 拆分为多个方法
func Store(ctx *macaron.Context, form TaskForm) string {
	json := utils.JsonResponse{}
	form.Name = strings.TrimSpace(form.Name)
	form.Tag = strings.TrimSpace(form.Tag)
	form.Command = strings.TrimSpace(form.Command)
	form.Remark = strings.TrimSpace(form.Remark)
	form.DependencyTaskId = strings.TrimSpace(form.DependencyTaskId)
	form.NotifyReceiverId = strings.TrimSpace(form.NotifyReceiverId)
	form.NotifyKeyword = strings.TrimSpace(form.NotifyKeyword)
	if form.Id < 0 {
		return json.CommonFailure("参数错误")
	}
	if form.Name == "" {
		return json.CommonFailure("任务名称不能为空")
	}
	if form.Command == "" {
		return json.CommonFailure("任务命令不能为空")
	}

	taskModel := models.Task{}
	var id = form.Id
	if id > 0 {
		exists, err := taskModel.Exist(id)
		if err != nil {
			return json.CommonFailure("查询任务失败", err)
		}
		if !exists {
			return json.CommonFailure("任务不存在")
		}
	}
	nameExists, err := taskModel.NameExist(form.Name, form.Id)
	if err != nil {
		return json.CommonFailure(utils.FailureContent, err)
	}
	if nameExists {
		return json.CommonFailure("任务名称已存在")
	}

	var hostIds []int
	if form.Protocol == models.TaskRPC {
		if strings.TrimSpace(form.HostId) == "" {
			return json.CommonFailure("请选择主机名")
		}
		hostIds, err = parseHostIds(form.HostId)
		if err != nil {
			return json.CommonFailure(err.Error())
		}
		hostCount, err := new(models.Host).CountByIds(hostIds)
		if err != nil {
			return json.CommonFailure("校验主机失败", err)
		}
		if hostCount != int64(len(hostIds)) {
			return json.CommonFailure("所选主机不存在")
		}
	}

	taskModel.Name = form.Name
	taskModel.Protocol = form.Protocol
	taskModel.Command = form.Command
	taskModel.Timeout = form.Timeout
	taskModel.Tag = form.Tag
	taskModel.Remark = form.Remark
	taskModel.Multi = form.Multi
	taskModel.RetryTimes = form.RetryTimes
	taskModel.RetryInterval = form.RetryInterval
	if taskModel.Multi != 1 {
		taskModel.Multi = 0
	}
	taskModel.NotifyStatus = form.NotifyStatus - 1
	taskModel.NotifyType = form.NotifyType - 1
	taskModel.NotifyReceiverId = form.NotifyReceiverId
	taskModel.NotifyKeyword = form.NotifyKeyword
	taskModel.Spec = strings.TrimSpace(form.Spec)
	taskModel.Level = form.Level
	taskModel.DependencyStatus = form.DependencyStatus
	taskModel.DependencyTaskId = form.DependencyTaskId
	if taskModel.NotifyStatus == 3 && taskModel.NotifyKeyword == "" {
		return json.CommonFailure("请输入任务执行输出关键字")
	}
	if taskModel.NotifyStatus > 0 && taskModel.NotifyType != 3 && taskModel.NotifyType != 4 && taskModel.NotifyReceiverId == "" {
		return json.CommonFailure("至少选择一个通知接收者")
	}
	taskModel.HttpMethod = form.HttpMethod
	if taskModel.Protocol == models.TaskHTTP {
		if err := utils.ValidateHTTPURL(taskModel.Command); err != nil {
			return json.CommonFailure("请输入正确的URL地址", err)
		}
		if taskModel.Timeout > 300 {
			return json.CommonFailure("HTTP任务超时时间不能超过300秒")
		}
	}

	if taskModel.RetryTimes > 10 || taskModel.RetryTimes < 0 {
		return json.CommonFailure("任务重试次数取值0-10")
	}

	if taskModel.RetryInterval > 3600 || taskModel.RetryInterval < 0 {
		return json.CommonFailure("任务重试间隔时间取值0-3600")
	}

	if taskModel.DependencyStatus != models.TaskDependencyStatusStrong &&
		taskModel.DependencyStatus != models.TaskDependencyStatusWeak {
		return json.CommonFailure("请选择依赖关系")
	}

	if taskModel.Level == models.TaskLevelParent {
		err = goutil.PanicToError(func() {
			cron.Parse(taskModel.Spec)
		})
		if err != nil {
			return json.CommonFailure("crontab表达式解析失败", err)
		}
		dependencyTaskId, err := normalizeTaskIds(taskModel.DependencyTaskId)
		if err != nil {
			return json.CommonFailure(err.Error())
		}
		taskModel.DependencyTaskId = dependencyTaskId
	} else {
		taskModel.DependencyTaskId = ""
		taskModel.Spec = ""
	}

	if id > 0 && taskModel.DependencyTaskId != "" {
		dependencyTaskIds := strings.Split(taskModel.DependencyTaskId, ",")
		if utils.InStringSlice(dependencyTaskIds, strconv.Itoa(id)) {
			return json.CommonFailure("不允许设置当前任务为子任务")
		}
	}

	if id == 0 {
		// 任务添加后开始调度执行
		taskModel.Status = models.Running
		id, err = taskModel.Create()
	} else {
		_, err = taskModel.UpdateBean(id)
	}

	if err != nil {
		return json.CommonFailure("保存失败", err)
	}

	taskHostModel := new(models.TaskHost)
	if form.Protocol == models.TaskRPC {
		if err = taskHostModel.Add(id, hostIds); err != nil {
			return json.CommonFailure("保存任务主机失败", err)
		}
	} else {
		if err = taskHostModel.Remove(id); err != nil {
			return json.CommonFailure("保存任务主机失败", err)
		}
	}

	status, err := taskModel.GetStatus(id)
	if err != nil {
		logger.Errorf("获取任务状态失败#任务ID-%d#%s", id, err.Error())
		service.ServiceTask.Remove(id)
	} else if status == models.Enabled {
		if taskModel.Level == models.TaskLevelParent {
			addTaskToTimer(id)
		} else {
			service.ServiceTask.Remove(id)
		}
	}

	return json.Success("保存成功", nil)
}

// 删除任务
func Remove(ctx *macaron.Context) string {
	id := ctx.ParamsInt(":id")
	json := utils.JsonResponse{}
	if id <= 0 {
		return json.CommonFailure("参数错误")
	}
	taskModel := new(models.Task)
	_, err := taskModel.Delete(id)
	if err != nil {
		return json.CommonFailure(utils.FailureContent, err)
	}

	taskHostModel := new(models.TaskHost)
	if err = taskHostModel.Remove(id); err != nil {
		logger.Errorf("删除任务主机关联失败#任务ID-%d#%s", id, err.Error())
	}

	service.ServiceTask.Remove(id)

	return json.Success(utils.SuccessContent, nil)
}

// 激活任务
func Enable(ctx *macaron.Context) string {
	return changeStatus(ctx, models.Enabled)
}

// 暂停任务
func Disable(ctx *macaron.Context) string {
	return changeStatus(ctx, models.Disabled)
}

// 手动运行任务
func Run(ctx *macaron.Context) string {
	id := ctx.ParamsInt(":id")
	json := utils.JsonResponse{}
	taskModel := new(models.Task)
	task, err := taskModel.Detail(id)
	if err != nil || task.Id <= 0 {
		return json.CommonFailure("获取任务详情失败", err)
	}

	task.Spec = "手动运行"
	service.ServiceTask.Run(task)

	return json.Success("任务已开始运行, 请到任务日志中查看结果", nil)
}

// 改变任务状态
func changeStatus(ctx *macaron.Context, status models.Status) string {
	id := ctx.ParamsInt(":id")
	json := utils.JsonResponse{}
	if id <= 0 {
		return json.CommonFailure("参数错误")
	}
	taskModel := new(models.Task)
	exists, err := taskModel.Exist(id)
	if err != nil {
		return json.CommonFailure(utils.FailureContent, err)
	}
	if !exists {
		return json.CommonFailure("任务不存在")
	}
	_, err = taskModel.Update(id, models.CommonMap{
		"status": status,
	})
	if err != nil {
		return json.CommonFailure(utils.FailureContent, err)
	}

	if status == models.Enabled {
		addTaskToTimer(id)
	} else {
		service.ServiceTask.Remove(id)
	}

	return json.Success(utils.SuccessContent, nil)
}

// 添加任务到定时器
func addTaskToTimer(id int) {
	taskModel := new(models.Task)
	task, err := taskModel.Detail(id)
	if err != nil || task.Id <= 0 {
		logger.Errorf("添加任务到定时器失败#任务ID-%d#获取任务失败-%v", id, err)
		return
	}

	service.ServiceTask.RemoveAndAdd(task)
}

// 解析并校验主机ID列表, 去重并限制在int16范围内
func parseHostIds(hostIdStr string) ([]int, error) {
	parts := strings.Split(hostIdStr, ",")
	ids := make([]int, 0, len(parts))
	seen := make(map[int]struct{}, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		id, err := strconv.Atoi(part)
		if err != nil || id <= 0 || id > 32767 {
			return nil, errors.New("主机参数错误")
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return nil, errors.New("请选择主机名")
	}

	return ids, nil
}

// 校验并规范化以逗号分隔的任务ID
func normalizeTaskIds(ids string) (string, error) {
	if strings.TrimSpace(ids) == "" {
		return "", nil
	}
	result := make([]string, 0)
	seen := make(map[string]struct{})
	for _, part := range strings.Split(ids, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		id, err := strconv.Atoi(part)
		if err != nil || id <= 0 {
			return "", errors.New("子任务ID格式不正确")
		}
		key := strconv.Itoa(id)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, key)
	}

	return strings.Join(result, ","), nil
}

// 解析查询参数
func parseQueryParams(ctx *macaron.Context) models.CommonMap {
	var params models.CommonMap = models.CommonMap{}
	params["Id"] = ctx.QueryInt("id")
	params["HostId"] = ctx.QueryInt("host_id")
	params["Name"] = ctx.QueryTrim("name")
	params["Protocol"] = ctx.QueryInt("protocol")
	params["Tag"] = ctx.QueryTrim("tag")
	status := ctx.QueryInt("status")
	if status >= 0 {
		status -= 1
	}
	params["Status"] = status
	base.ParsePageAndPageSize(ctx, params)

	return params
}
