package services

import (
	"context"

	"github.com/bennygunawan/go-template/internal/example/repository"
)

// definition
type ExampleService struct {
	ctx  context.Context
	repo repository.IExampleRepository
}

func NewExampleService(
	ctx context.Context,
	repo repository.IExampleRepository,
) IExampleService {
	return &ExampleService{
		ctx:  ctx,
		repo: repo,
	}
}

// wrapper implementation
func (x ExampleService) GetExample() error {
	return x.getExampleV2()
}
