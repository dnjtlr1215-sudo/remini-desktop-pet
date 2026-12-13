package overlay

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Config is the portable settings file saved next to the executable.
type Config struct {
	X            int     `json:"x"`
	Y            int     `json:"y"`
	Scale        float64 `json:"scale"`
	Opacity      int     `json:"opacity"`
	AlwaysOnTop  bool    `json:"alwaysOnTop"`
	ClickThrough bool    `json:"clickThrough"`
	Skin         string  `json:"skin"`
	DeskProp     string  `json:"deskProp"`
	ScalePercent int     `json:"scalePercent"`
}

// DefaultConfig places the pet automatically, full size, always on top.
func DefaultConfig() Config {
	return Config{
		X:            -1,
		Y:            -1,
		Scale:        1,
		Opacity:      255,
		AlwaysOnTop:  true,
		ClickThrough: false,
		Skin:         "yam",
		DeskProp:     "auto",
	}
}

// LoadConfig reads path, or returns defaults if the file is missing or invalid.
func LoadConfig(path string) Config {
	cfg := DefaultConfig()
	b, err := os.ReadFile(path)
	if err != nil {
		return cfg
	}
	if err := json.Unmarshal(b, &cfg); err != nil {
		return DefaultConfig()
	}
	if cfg.ScalePercent >= minScalePct && cfg.ScalePercent <= maxScalePct {
		cfg.Scale = float64(cfg.ScalePercent) / 100
	} else {
		cfg.ScalePercent = ScalePercent(cfg.Scale)
		cfg.Scale = float64(cfg.ScalePercent) / 100
	}
	if cfg.Opacity < 30 || cfg.Opacity > 255 {
		cfg.Opacity = 255
	}
	if cfg.Skin == "" {
		cfg.Skin = "yam"
	}
	switch cfg.DeskProp {
	case "auto", "coffee", "chicken":
	default:
		cfg.DeskProp = "auto"
	}
	return cfg
}

// SaveConfig writes pretty JSON, creating the parent directory when needed.
func SaveConfig(path string, cfg Config) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	return os.WriteFile(path, b, 0o644)
}

// ConfigPath prefers a file beside the executable so the pet stays portable.
func ConfigPath() string {
	if exe, err := os.Executable(); err == nil {
		return filepath.Join(filepath.Dir(exe), "yam-pet-config.json")
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "yam-pet-config.json"
	}
	return filepath.Join(dir, "ReminiYamPet", "config.json")
}

// SkinDirs are the folders scanned for extra characters.
func SkinDirs() []string {
	var dirs []string
	if exe, err := os.Executable(); err == nil {
		dirs = append(dirs, filepath.Join(filepath.Dir(exe), "skins"))
	}
	if wd, err := os.Getwd(); err == nil {
		dirs = append(dirs, filepath.Join(wd, "skins"))
	}
	return dirs
}
