package router

import (
	"github.com/gin-gonic/gin"
	"github.com/shanhuayuan/gopher_town/handler"
)

func SetupRouter() *gin.Engine {
	router := gin.Default()

	api := router.Group("/api")

	tenant := api.Group("/tenant")
	tenant.POST("/create", handler.CreateTenant)
	tenant.DELETE("/:id/delete", handler.DeleteTenant)
	tenant.PUT("/:id/update", handler.UpdateTenant)
	tenant.GET("/:id/info", handler.GetTenant)
	tenant.GET("/list", handler.ListTenants)

	return router
}
