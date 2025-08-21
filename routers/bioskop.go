package routers

import (
	"gin-cinema-management/controllers"

	"github.com/gin-gonic/gin"
)

func BioskopRoutes(router *gin.Engine) {

	rg := router.Group("/bioskop")

	rg.POST("/", controllers.CreateBioskop)
	rg.GET("/", controllers.GetAllBioskop)
	rg.GET("/:id", controllers.GetBioskopByID)
	rg.PUT("/:id", controllers.UpdateBioskopByID)
	rg.DELETE("/:id", controllers.DeleteBioskopByID)

}
