package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/shanhuayuan/database"
	"github.com/shanhuayuan/gopher_town/handler/api"
	"github.com/shanhuayuan/gopher_town/model"
	"github.com/shanhuayuan/gopher_town/repository"
)

type createTenantRequest struct {
	Name string `json:"name"`
}

type tenantIdUri struct {
	Id string `uri:"id"`
}

func (t tenantIdUri) isValid() bool {
	return t.Id != ""
}

type updateTenantRequest struct {
	Name   *string `json:"name"`
	Status *bool   `json:"status"`
}

type listTenantsQuery struct {
	Page int `form:"page"`
	Size int `form:"size"`
}

func CreateTenant(ctx *gin.Context) {
	var request createTenantRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		api.BadRequestError(ctx, err.Error())
		return
	}

	m := model.Tenant{
		Name:   request.Name,
		Status: true,
	}

	if err := repository.CreateTenant(&m); err != nil {
		api.InternalServerError(ctx, err.Error())
		return
	}

	api.Ok(ctx, m)
}

func DeleteTenant(ctx *gin.Context) {
	var uri tenantIdUri

	if err := ctx.ShouldBindUri(&uri); err != nil {
		api.BadRequestError(ctx, err.Error())
		return
	}

	if valid := uri.isValid(); !valid {
		api.BadRequestError(ctx, "id is invalid.")
		return
	}

	m := model.Tenant{Id: uri.Id}

	if err := repository.DeleteTenant(&m); err != nil {
		api.InternalServerError(ctx, err.Error())
		return
	}

	api.Ok(ctx, nil)
}

func UpdateTenant(ctx *gin.Context) {
	var (
		uri     tenantIdUri
		request updateTenantRequest
		t       model.Tenant
	)

	if err := ctx.ShouldBindUri(&uri); err != nil {
		api.BadRequestError(ctx, err.Error())
		return
	}

	if valid := uri.isValid(); !valid {
		api.BadRequestError(ctx, "id is invalid.")
		return
	}

	t.Id = uri.Id
	if err := repository.GetTenant(&t); err != nil {
		api.InternalServerError(ctx, err.Error())
		return
	}

	if err := ctx.ShouldBindJSON(&request); err != nil {
		api.BadRequestError(ctx, err.Error())
		return
	}

	if request.Name != nil {
		t.Name = *request.Name
	}

	if request.Status != nil {
		t.Status = *request.Status
	}

	if err := repository.UpdateTenant(&t); err != nil {
		api.InternalServerError(ctx, err.Error())
		return
	}

	api.Ok(ctx, t)
}

func GetTenant(ctx *gin.Context) {
	var uri tenantIdUri

	if err := ctx.ShouldBindUri(&uri); err != nil {
		api.BadRequestError(ctx, err.Error())
		return
	}

	if uri.Id == "" {
		api.BadRequestError(ctx, "id is invalid")
		return
	}

	m := model.Tenant{Id: uri.Id}
	if err := repository.GetTenant(&m); err != nil {
		api.InternalServerError(ctx, err.Error())
		return
	}

	api.Ok(ctx, m)
}

func ListTenants(ctx *gin.Context) {
	var query listTenantsQuery

	if err := ctx.ShouldBindQuery(&query); err != nil {
		api.BadRequestError(ctx, err.Error())
		return
	}

	pageOption := database.PageOption{
		Page: query.Page,
		Size: query.Size,
	}

	pageData, err := repository.ListTenants(&model.Tenant{}, &model.Tenant{}, pageOption)
	if err != nil {
		api.InternalServerError(ctx, err.Error())
		return
	}

	api.Ok(ctx, pageData)
}
