package models

import (
	"github.com/go-xorm/xorm"
)

// 主机
type Host struct {
	Id        int16  `json:"id" xorm:"smallint pk autoincr"`
	Name      string `json:"name" xorm:"varchar(64) notnull"`                // 主机名称
	Alias     string `json:"alias" xorm:"varchar(32) notnull default '' "`   // 主机别名
	Port      int    `json:"port" xorm:"notnull default 5921"`               // 主机端口
	Remark    string `json:"remark" xorm:"varchar(100) notnull default '' "` // 备注
	BaseModel `json:"-" xorm:"-"`
	Selected  bool `json:"-" xorm:"-"`
}

// 新增
func (host *Host) Create() (insertId int16, err error) {
	_, err = Db.Insert(host)
	if err == nil {
		insertId = host.Id
	}

	return
}

func (host *Host) UpdateBean(id int16) (int64, error) {
	return Db.ID(id).Cols("name,alias,port,remark").Update(host)
}

// 更新
func (host *Host) Update(id int, data CommonMap) (int64, error) {
	return Db.Table(host).ID(id).Update(data)
}

// 删除
func (host *Host) Delete(id int) (int64, error) {
	return Db.Id(id).Delete(new(Host))
}

func (host *Host) Find(id int) error {
	_, err := Db.Id(id).Get(host)

	return err
}

func (host *Host) NameExists(name string, id int16) (bool, error) {
	if id == 0 {
		count, err := Db.Where("name = ?", name).Count(host)
		return count > 0, err
	}

	count, err := Db.Where("name = ? AND id != ?", name, id).Count(host)
	return count > 0, err
}

func (host *Host) List(params CommonMap) ([]Host, error) {
	host.parsePageAndPageSize(params)
	list := make([]Host, 0)
	session := Db.Desc("id")
	host.parseWhere(session, params)
	err := session.Limit(host.PageSize, host.pageLimitOffset()).Find(&list)

	return list, err
}

func (host *Host) AllList() ([]Host, error) {
	list := make([]Host, 0)
	err := Db.Cols("name,port").Desc("id").Find(&list)

	return list, err
}

func (host *Host) Total(params CommonMap) (int64, error) {
	session := Db.NewSession()
	defer session.Close()
	host.parseWhere(session, params)
	return session.Count(host)
}

// CountByIds 统计存在的主机数量, 用于校验主机ID是否有效
func (host *Host) CountByIds(ids []int) (int64, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	values := make([]interface{}, len(ids))
	for i, id := range ids {
		values[i] = id
	}

	return Db.In("id", values...).Count(host)
}

// 解析where
func (host *Host) parseWhere(session *xorm.Session, params CommonMap) {
	if len(params) == 0 {
		return
	}
	if id := getIntParam(params, "Id"); id > 0 {
		session.And("id = ?", id)
	}
	if name := getStringParam(params, "Name"); name != "" {
		session.And("name = ?", name)
	}
}
