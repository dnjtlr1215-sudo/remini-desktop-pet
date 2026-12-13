package preview

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLabelFontEmbedded(t *testing.T) {
	if len(labelFont) < 1000 {
		t.Fatalf("label font was not embedded, got %d bytes", len(labelFont))
	}
}

func TestGenerateFiles(t *testing.T) {
	dir := t.TempDir()
	pngPath := filepath.Join(dir, "p.png")
	gifPath := filepath.Join(dir, "d.gif")
	if err := Generate(pngPath, gifPath); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{pngPath, gifPath} {
		st, err := os.Stat(p)
		if err != nil || st.Size() < 1000 {
			t.Fatalf("%s missing or tiny", p)
		}
	}
}
