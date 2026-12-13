package overlay

import "testing"

func TestWinABI(t *testing.T) {
	if !abiOK() {
		t.Fatal("Win32 struct layout does not match the amd64 ABI")
	}
}
