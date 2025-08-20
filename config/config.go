package config

import (
	"log"

	"github.com/spf13/viper"
)

type PgConfig struct {
	HOST     string `json:"host"`
	PORT     int    `json:"port"`
	USER     string `json:"user"`
	PASSWORD string `json:"password"`
	DB_NAME  string `json:"db_name"`
}

type Configs struct {
	BioskopDB PgConfig
}

var Configurations *Configs = nil

// func NewBioskopDBConfig() *PgConfig {
// 	InitConfigs()
// 	return &
// }

func InitConfigs() {
	viper.SetConfigName(".env")
	viper.SetConfigType("env")
	viper.AddConfigPath(".")

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			// Config file not found; ignore error if you want to use only environment variables
			log.Println("No .env file found, using environment variables if set.")
		} else {
			log.Fatalf("Fatal error config file: %s \n", err)
		}
	}

	Configurations = &Configs{
		BioskopDB: PgConfig{
			HOST:     viper.GetString("DB_HOST"),
			PORT:     viper.GetInt("DB_PORT"),
			USER:     viper.GetString("DB_USER"),
			PASSWORD: viper.GetString("DB_PASSWORD"),
			DB_NAME:  viper.GetString("DB_NAME"),
		},
	}
}
