package app

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

func (conn *Container) InitConfig() {
	// init error
	var err error

	// read default env
	err = godotenv.Load()
	if err != nil {
		// log.Fatal("godotenv.Load() is error")
		log.Print("godotenv.Load() is error")
	}

	// read default config
	vip := viper.New()

	if os.Getenv("READ_REMOTE") == "" {
		// local config
		vip.SetConfigFile(GetEnv("CONSUL_FILENAME", "config.yaml"))
		vip.SetConfigType(GetEnv("CONSUL_TYPE", "yaml"))
		vip.AddConfigPath(".")
		err = vip.ReadInConfig()
		if err != nil {
			log.Fatal(err)
		}
	} else {
		// remote config
	}
	conn.config = vip
}

func (con *Container) GetConfig() *viper.Viper {
	if con.config == nil {
		con.InitConfig()
	}
	return con.config
}

func GetEnv(envName string, DefaultValue string) string {
	if env, ok := os.LookupEnv(envName); ok {
		return env
	}
	return DefaultValue
}
