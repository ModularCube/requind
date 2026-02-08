package builder

import (
	"context"
	"time"

	"github.com/ModularCube/requind/internal/config"
)

type Driver interface {
	Name() string
	Validate(cfg *config.BuildConfig) error
	Build(ctx context.Context, req BuildRequest) (*BuildResult, error)
}

type BuildRequest struct {
	BuildCfg   *config.BuildConfig
	AppName    string
	SourcePath string
	OutputDir  string
}

type BuildResult struct {
	BuildID      string
	ArtifactPath string
	Duration     time.Duration
}
