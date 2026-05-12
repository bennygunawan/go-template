package postgres

import (
	"context"
	"database/sql"

	"github.com/bennygunawan/go-template/internal/example/repository"
)

// definition
type ExampleRepository struct {
	ctx context.Context
	dbw *sql.DB
	dbr *sql.DB
}

func NewExamplePostgresRepository(
	ctx context.Context,
	dbw *sql.DB,
	dbr *sql.DB,
) repository.IExampleRepository {
	return &ExampleRepository{
		ctx: ctx,
		dbw: dbw,
		dbr: dbr,
	}
}

// wrapper implementation
func (r ExampleRepository) GetExample() error {
	return r.getExampleV2()
}
