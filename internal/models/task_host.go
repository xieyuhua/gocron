package models

type TaskHost struct {
	Id     int   `json:"id" xorm:"int pk autoincr"`
	TaskId int   `json:"task_id" xorm:"int not null index"`
	HostId int16 `json:"host_id" xorm:"smallint not null index"`
}

type TaskHostDetail struct {
	TaskHost `xorm:"extends"`
	Name     string `json:"name"`
	Port     int    `json:"port"`
	Alias    string `json:"alias"`
}

func (TaskHostDetail) TableName() string {
	return TablePrefix + "task_host"
}

func hostTableName() []string {
	return []string{TablePrefix + "host", "h"}
}

func (th *TaskHost) Remove(taskId int) error {
	_, err := Db.Where("task_id = ?", taskId).Delete(new(TaskHost))

	return err
}

func (th *TaskHost) Add(taskId int, hostIds []int) error {
	session := Db.NewSession()
	defer session.Close()
	if err := session.Begin(); err != nil {
		return err
	}
	if _, err := session.Where("task_id = ?", taskId).Delete(new(TaskHost)); err != nil {
		session.Rollback()
		return err
	}
	if len(hostIds) > 0 {
		taskHosts := make([]TaskHost, 0, len(hostIds))
		seen := make(map[int16]struct{}, len(hostIds))
		for _, value := range hostIds {
			hostId := int16(value)
			if hostId <= 0 {
				continue
			}
			if _, ok := seen[hostId]; ok {
				continue
			}
			seen[hostId] = struct{}{}
			taskHosts = append(taskHosts, TaskHost{
				TaskId: taskId,
				HostId: hostId,
			})
		}
		if len(taskHosts) > 0 {
			if _, err := session.Insert(&taskHosts); err != nil {
				session.Rollback()
				return err
			}
		}
	}
	if err := session.Commit(); err != nil {
		return err
	}

	return nil
}

func (th *TaskHost) GetHostIdsByTaskId(taskId int) ([]TaskHostDetail, error) {
	list := make([]TaskHostDetail, 0)
	fields := "th.id,th.task_id,th.host_id,h.alias,h.name,h.port"
	err := Db.Alias("th").
		Join("LEFT", hostTableName(), "th.host_id=h.id").
		Where("th.task_id = ?", taskId).
		Cols(fields).
		Find(&list)

	return list, err
}

// GetHostIdsByTaskIds 批量查询任务关联的主机, 避免N+1查询
func (th *TaskHost) GetHostIdsByTaskIds(taskIds []int) (map[int][]TaskHostDetail, error) {
	result := make(map[int][]TaskHostDetail, len(taskIds))
	if len(taskIds) == 0 {
		return result, nil
	}
	ids := make([]interface{}, len(taskIds))
	for i, id := range taskIds {
		ids[i] = id
	}
	list := make([]TaskHostDetail, 0)
	fields := "th.id,th.task_id,th.host_id,h.alias,h.name,h.port"
	err := Db.Alias("th").
		Join("LEFT", hostTableName(), "th.host_id=h.id").
		In("th.task_id", ids...).
		Cols(fields).
		Find(&list)
	if err != nil {
		return nil, err
	}
	for _, item := range list {
		result[item.TaskId] = append(result[item.TaskId], item)
	}

	return result, nil
}

func (th *TaskHost) GetTaskIdsByHostId(hostId int16) ([]interface{}, error) {
	list := make([]TaskHost, 0)
	err := Db.Where("host_id = ?", hostId).Cols("task_id").Find(&list)
	if err != nil {
		return nil, err
	}

	taskIds := make([]interface{}, len(list))
	for i, value := range list {
		taskIds[i] = value.TaskId
	}

	return taskIds, err
}

// 判断主机id是否有引用
func (th *TaskHost) HostIdExist(hostId int16) (bool, error) {
	count, err := Db.Where("host_id = ?", hostId).Count(th)

	return count > 0, err
}
