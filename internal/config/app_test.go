package config

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_LoadAppConfig(t *testing.T) {
	testCases := []struct {
		name     string
		path     string
		expected *AppConfig
		wantErr  bool
	}{
		{
			name: "valid go config",
			path: "testdata/go_config.yaml",
			expected: &AppConfig{
				Name: "api-server",
				Build: BuildConfig{
					Driver:     "docker",
					Dockerfile: "Dockerfile",
					Target:     "builder",
					Extract: []ExtractPath{
						{
							Source: "/app/server",
							Dest:   "server",
							Mode:   "0755",
						},
					},
				},
				Runtime: RuntimeConfig{
					Entrypoint: "./server",
					Env: map[string]string{
						"PORT": "8080",
					},
				},
			},
		},
		{
			name: "valid python config",
			path: "testdata/python_config.yaml",
			expected: &AppConfig{
				Name: "backend",
				Build: BuildConfig{
					Driver:     "docker",
					Dockerfile: "Dockerfile",
					Extract: []ExtractPath{
						{Source: "/app", Dest: "app"},
						{Source: "/deps", Dest: "site-packages"},
						{Source: "/usr/local/bin/python3", Dest: "python3", Mode: "0755"},
					},
				},
				Runtime: RuntimeConfig{
					Entrypoint: "./python3",
					Args:       []string{"-m", "uvicorn", "app.main:app", "--host", "0.0.0.0"},
					Env: map[string]string{
						"PYTHONPATH": "${RELEASE_PATH}/artifact/site-packages",
						"PORT":       "8000",
					},
					EnvFile: "shared/secrets.env",
					User:    "backend",
					Group:   "backend",
				},
			},
		},
		{
			name: "valid nodejs config",
			path: "testdata/nodejs_config.yaml",
			expected: &AppConfig{
				Name: "web-app",
				Build: BuildConfig{
					Driver:     "docker",
					Dockerfile: "Dockerfile",
					Extract: []ExtractPath{
						{Source: "/app/dist", Dest: "dist"},
						{Source: "/app/node_modules", Dest: "node_modules"},
					},
					Timeout: "15m",
					BuildArgs: map[string]string{
						"NODE_ENV": "production",
					},
				},
				Runtime: RuntimeConfig{
					Entrypoint: "node",
					Args:       []string{"dist/index.js"},
					WorkingDir: ".",
					Env: map[string]string{
						"NODE_ENV": "production",
						"PORT":     "3000",
					},
				},
				Deploy: DeployConfig{
					Verify: VerifyConfig{
						Type:    "http",
						Timeout: "30s",
					},
					KeepReleases: 5,
				},
			},
		},
		{
			name: "valid java config",
			path: "testdata/java_config.yaml",
			expected: &AppConfig{
				Name: "order-service",
				Build: BuildConfig{
					Driver:     "docker",
					Dockerfile: "Dockerfile",
					Target:     "builder",
					Extract: []ExtractPath{
						{Source: "/app/target/app.jar", Dest: "app.jar"},
					},
				},
				Runtime: RuntimeConfig{
					Entrypoint: "java",
					Args:       []string{"-jar", "app.jar", "--spring.profiles.active=prod"},
					Env: map[string]string{
						"JAVA_OPTS": "-Xmx512m",
					},
					Capabilities: []string{"CAP_NET_BIND_SERVICE"},
				},
				Shared: []string{"logs", "data"},
			},
		},
		{
			name: "minimal config",
			path: "testdata/minimal_config.yaml",
			expected: &AppConfig{
				Name: "minimal-app",
				Build: BuildConfig{
					Driver:     "docker",
					Dockerfile: "Dockerfile",
					Extract: []ExtractPath{
						{Source: "/app/bin"},
					},
				},
				Runtime: RuntimeConfig{
					Entrypoint: "./bin",
				},
			},
		},
		{
			name:     "invalid yaml",
			path:     "testdata/invalid.yaml",
			expected: nil,
			wantErr:  true,
		},
		{
			name:     "file not found",
			path:     "testdata/nonexistent.yaml",
			expected: nil,
			wantErr:  true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := LoadAppConfig(tc.path)
			if tc.wantErr {
				require.Error(t, err)
				require.Nil(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.expected, got)
			}
		})
	}
}
