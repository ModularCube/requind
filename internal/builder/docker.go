package builder

import (
	"context"

	"github.com/ModularCube/requind/internal/config"
)

type DockerDriver struct{}

func (d *DockerDriver) Name() string {
	return "docker-driver"
}

func (d *DockerDriver) Validate(cfg *config.BuildConfig) error {
	return nil
}

func (d *DockerDriver) Build(ctx context.Context, req BuildRequest) (*BuildResult, error) {
	return nil, nil
}
