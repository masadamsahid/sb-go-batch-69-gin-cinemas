package routers

import (
	"gin-cinema-management/controllers"

	"github.com/gin-gonic/gin"
)

func BioskopRoutes(router *gin.Engine) {

	rg := router.Group("/bioskop")

	rg.POST("/", controllers.CreateBioskop)

}
