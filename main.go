package main

import (
	dbconn "gin-cinema-management/database/connection"
	"gin-cinema-management/routers"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

func main() {
	// Postgres
	dbconn.ConnectDB()
	defer dbconn.StopDBConn()

	// Gin
	PORT := ":8080"
	StartGinServer().Run(PORT)
}

func StartGinServer() *gin.Engine {

	router := gin.Default()

	routers.BioskopRoutes(router)

	return router
}
