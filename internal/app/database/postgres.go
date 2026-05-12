package database

import (
	"github.com/bennygunawan/go-template/internal/app"
	"github.com/jmoiron/sqlx"
)

type postgres struct {
	dbw *sqlx.DB // read-write
	dbr *sqlx.DB // read-only
	dbt *sqlx.DB // temp-db or local
}

func NewPostgresDatabase() *app.Database {
	return nil
}

func (p postgres) Dbw() *sqlx.DB {
	return nil
}
func (p postgres) Dbr() *sqlx.DB {
	return nil
}
func (p postgres) Dbt() *sqlx.DB {
	return nil
}
