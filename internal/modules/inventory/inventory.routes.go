package inventory

import "github.com/gin-gonic/gin"

func RegisterRoutes(router *gin.Engine, controller *Controller) {
	group := router.Group("/api/inventory")
	{
		group.POST("/", controller.CreateItem)
		group.GET("/", controller.GetItems)
		group.GET("/:id", controller.GetItem)
		group.PUT("/:id", controller.UpdateItem)
		group.DELETE("/:id", controller.DeleteItem)
	}
}
