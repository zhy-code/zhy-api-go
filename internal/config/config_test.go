package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadExampleFile(t *testing.T) {
	cfg, err := Load("../../config.example.json")
	if err != nil {
		t.Fatalf("Load example: %v", err)
	}
	if cfg.HTTPAddr != ":8080" || cfg.LogLevel.String() != "INFO" {
		t.Fatalf("example = %+v", cfg)
	}
}

func TestLoadDefaults(t *testing.T) {
	path := writeConfig(t, `{}`)
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.HTTPAddr != ":8080" {
		t.Fatalf("HTTPAddr = %q", cfg.HTTPAddr)
	}
	if cfg.LogLevel.String() != "INFO" {
		t.Fatalf("LogLevel = %s", cfg.LogLevel)
	}
}

func TestLoadRejectsBadLogLevel(t *testing.T) {
	path := writeConfig(t, `{"log_level":"verbose"}`)
	if _, err := Load(path); err == nil {
		t.Fatal("expected error")
	}
}

func TestLoadRejectsUnknownField(t *testing.T) {
	path := writeConfig(t, `{"token":"x"}`)
	if _, err := Load(path); err == nil {
		t.Fatal("expected error")
	}
}

func TestLoadWorkApp(t *testing.T) {
	path := writeConfig(t, `{
		"token_secret": "new-secret",
		"wechat": {
			"mini_program": {"app_id": "wx1"},
			"work": {"notice": {"agent_id": 1000002, "secret": "sec"}}
		}
	}`)
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Wechat.Work.Notice.AgentID != 1000002 || cfg.Wechat.Work.Notice.Secret != "sec" {
		t.Fatalf("notice app = %+v", cfg.Wechat.Work.Notice)
	}
	if cfg.Wechat.MiniProgram.AppID != "wx1" {
		t.Fatalf("mini app id = %q", cfg.Wechat.MiniProgram.AppID)
	}
	if cfg.TokenSecret != "new-secret" {
		t.Fatalf("TokenSecret = %q", cfg.TokenSecret)
	}
}

func TestLoadPoetryDB(t *testing.T) {
	path := writeConfig(t, `{
		"mysql": {
			"host": "10.0.0.8",
			"port": "3307",
			"username": "poem",
			"password": "secret",
			"databases": {"poetry": "poetry"}
		}
	}`)
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !cfg.PoetryDB.Enabled() {
		t.Fatal("expected poetry database to be enabled")
	}
	if cfg.PoetryDB.Host != "10.0.0.8" || cfg.PoetryDB.Port != "3307" || cfg.PoetryDB.Database != "poetry" {
		t.Fatalf("poetry = %+v", cfg.PoetryDB)
	}
	if cfg.AmapDB.Enabled() {
		t.Fatal("amap database should stay disabled")
	}
}

func TestPickConfig(t *testing.T) {
	exists := map[string]bool{
		filepath.Join("/opt/zhy", "config.json"): true,
		filepath.Join("/work", "config.json"):    true,
	}
	got, err := pickConfig("", "/opt/zhy", "/work", func(path string) bool { return exists[path] })
	if err != nil {
		t.Fatal(err)
	}
	if got != filepath.Join("/opt/zhy", "config.json") {
		t.Fatalf("got %s", got)
	}

	got, err = pickConfig("/etc/zhy.json", "/opt/zhy", "/work", func(string) bool { return true })
	if err != nil || got != "/etc/zhy.json" {
		t.Fatalf("explicit = %s err=%v", got, err)
	}
	if _, err := pickConfig("/missing.json", "", "", func(string) bool { return false }); err == nil {
		t.Fatal("expected missing explicit path to fail")
	}
	if _, err := pickConfig("", "/opt/zhy", "/work", func(string) bool { return false }); err == nil {
		t.Fatal("expected missing default files to fail")
	}
}

func writeConfig(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}
