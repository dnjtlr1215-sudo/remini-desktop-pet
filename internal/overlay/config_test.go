package overlay

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfigRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sub", "yam-pet-config.json")
	cfg := DefaultConfig()
	cfg.X, cfg.Y = 40, 80
	cfg.Scale = 0.75
	cfg.Opacity = 178
	cfg.ClickThrough = true
	cfg.Skin = "yam"
	if err := SaveConfig(path, cfg); err != nil {
		t.Fatal(err)
	}
	got := LoadConfig(path)
	if got.X != 40 || got.Scale != 0.75 || !got.ClickThrough || got.Opacity != 178 || got.DeskProp != "auto" {
		t.Fatalf("%+v", got)
	}
	if err := os.WriteFile(path, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	bad := LoadConfig(path)
	if bad.Skin != "yam" || bad.Scale != 1 {
		t.Fatalf("invalid file should fall back, got %+v", bad)
	}
}
