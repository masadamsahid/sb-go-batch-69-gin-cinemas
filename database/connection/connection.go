package connection

import (
	"database/sql"
	"fmt"
	"gin-cinema-management/config"
)

// const (
// 	host     = "localhost"
// 	port     = 5432
// 	user     = "postgres"
// 	password = "postgres"
// 	dbname   = "bioskop_db"
// )

var (
	DBconn *sql.DB
	err    error
)

func ConnectDB() {
	if config.Configurations == nil {
		config.InitConfigs()
	}

	db_cfg := config.Configurations.BioskopDB

	fmt.Printf("%+v\n", db_cfg)

	psqlInfo := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		db_cfg.HOST, db_cfg.PORT, db_cfg.USER, db_cfg.PASSWORD, db_cfg.DB_NAME,
	)

	DBconn, err = sql.Open("postgres", psqlInfo)
	if err != nil {
		fmt.Println("Failed to establish connection to DB")
		panic(err)
	}

	err = DBconn.Ping()
	if err != nil {
		panic(err)
	}
	fmt.Println("Success connecting to DB")
}

func StopDBConn() {
	DBconn.Close()
	fmt.Println("Success closing connectionto DB")
}
