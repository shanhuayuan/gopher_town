package repository

import (
	"github.com/shanhuayuan/database"
	"github.com/shanhuayuan/gopher_town/global"
	"github.com/shanhuayuan/gopher_town/model"
)

func CreateTenant(t *model.Tenant) error {
	return global.OverallRuntime.Db.Create(t).Error
}

func DeleteTenant(t *model.Tenant) error {
	return global.OverallRuntime.Db.Delete(t).Error
}

func UpdateTenant(t *model.Tenant) error {
	return global.OverallRuntime.Db.Model(t).Where("id = ?", t.Id).Updates(
		map[string]any{"name": t.Name, "status": t.Status},
	).Error
}

func GetTenant(t *model.Tenant) error {
	return global.OverallRuntime.Db.Take(t).Error
}

func ListTenants(query any, t *model.Tenant, option database.PageOption, args ...any) (*database.PageData, error) {
	offset := option.Offset()

	var total int64
	data := make([]*model.Tenant, 0)

	if err := global.OverallRuntime.Db.Model(t).Where(query, args...).Count(&total).Offset(offset).Limit(option.Size).Find(&data).Error; err != nil {
		return nil, err
	}

	pageData := database.NewPageData(data, option.Page, total, option.TotalPage(total), option.Size)

	return pageData, nil
}
