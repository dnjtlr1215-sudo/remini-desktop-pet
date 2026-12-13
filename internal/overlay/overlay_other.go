//go:build !windows

package overlay

import "errors"

// Run is the desktop loop. On this OS the pet is previewed with -preview.
func Run() error {
	return errors.New("데스크탑 오버레이는 Windows에서 실행됩니다. 그림 미리보기는 -preview 를 사용하세요")
}
