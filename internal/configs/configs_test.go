package configs_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/amirhnajafiz/bedrock-api/internal/configs"
)

func TestAPIConfigMetricsDefaults(t *testing.T) {
	cfg := configs.DefaultAPIConfig()
	if !cfg.MetricsEnabled {
		t.Errorf("MetricsEnabled default = false, want true")
	}
	if cfg.MetricsHost != "127.0.0.1" {
		t.Errorf("MetricsHost default = %q, want 127.0.0.1", cfg.MetricsHost)
	}
	if cfg.MetricsPort != 9090 {
		t.Errorf("MetricsPort default = %d, want 9090", cfg.MetricsPort)
	}
}

func TestLoadConfigParsesMetricsFields(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, "c.yaml")
	contents := []byte(`api:
  log_level: info
  http_host: 127.0.0.1
  http_port: 8080
  socket_host: 127.0.0.1
  socket_port: 8081
  socket_handlers: 1
  dockerd_health_check_interval: 15s
  session_status_check_interval: 10s
  metrics_enabled: false
  metrics_host: 0.0.0.0
  metrics_port: 9191
`)
	if err := os.WriteFile(path, contents, 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := configs.LoadConfig(path)
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	if cfg.API.MetricsEnabled {
		t.Errorf("MetricsEnabled = true, want false")
	}
	if cfg.API.MetricsHost != "0.0.0.0" {
		t.Errorf("MetricsHost = %q, want 0.0.0.0", cfg.API.MetricsHost)
	}
	if cfg.API.MetricsPort != 9191 {
		t.Errorf("MetricsPort = %d, want 9191", cfg.API.MetricsPort)
	}
}

func TestLoadConfigRejectsInvalidMetricsPort(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, "c.yaml")
	contents := []byte(`api:
  log_level: info
  http_host: 127.0.0.1
  http_port: 8080
  socket_host: 127.0.0.1
  socket_port: 8081
  socket_handlers: 1
  dockerd_health_check_interval: 15s
  session_status_check_interval: 10s
  metrics_enabled: true
  metrics_host: 127.0.0.1
  metrics_port: 70000
`)
	if err := os.WriteFile(path, contents, 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := configs.LoadConfig(path); err == nil {
		t.Fatal("LoadConfig: want error for out-of-range metrics_port, got nil")
	}
}

func TestLoadConfigRejectsInvalidMetricsHost(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, "c.yaml")
	contents := []byte(`api:
  log_level: info
  http_host: 127.0.0.1
  http_port: 8080
  socket_host: 127.0.0.1
  socket_port: 8081
  socket_handlers: 1
  dockerd_health_check_interval: 15s
  session_status_check_interval: 10s
  metrics_enabled: true
  metrics_host: not-an-ip
  metrics_port: 9090
`)
	if err := os.WriteFile(path, contents, 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := configs.LoadConfig(path); err == nil {
		t.Fatal("LoadConfig: want error for invalid metrics_host, got nil")
	}
}
