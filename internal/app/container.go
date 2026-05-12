package app

import (
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

type Database interface {
	Dbw() *sqlx.DB
	Dbr() *sqlx.DB
	Dbt() *sqlx.DB
}

type Container struct {
	ctx      context.Context
	Database *Database
	logger   *logrus.Entry
	config   *viper.Viper
}

func NewContainer() *Container {
	newCtx := context.Background()
	app := &Container{
		ctx: newCtx,
	}
	// init app
	app.InitConfig()
	app.InitLogger()
	return app
}

func (c *Container) SetDatabase(db *Database) {
	c.Database = db
}
