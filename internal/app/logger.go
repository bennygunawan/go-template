package app

import (
	"context"
	"os"

	"github.com/sirupsen/logrus"
)

func (con *Container) InitLogger() {
	var log = &logrus.Logger{
		Out:       os.Stderr,
		Formatter: new(logrus.JSONFormatter),
		Hooks:     make(logrus.LevelHooks),
	}

	// 	// log level by config or env
	var loglevel string
	loglevel = con.GetConfig().GetString("log.level")
	if loglevel == "" {
		loglevel = GetEnv("LOGLEVEL", "debug")
	}

	level, err := logrus.ParseLevel(loglevel)
	if err != nil {
		// level = logrus.DebugLevel
		level = logrus.InfoLevel
	}
	log.SetLevel(level)

	con.logger = log.WithContext(context.Background())
}

// func (con *Container) UpdateLogger(updatedLogger *logrus.Entry) {
// 	con.Logrus = updatedLogger
// }

func (con *Container) GetLogger() *logrus.Entry {
	if con.logger == nil {
		con.InitLogger()
	}
	return con.logger
}
