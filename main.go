package main

import (
	"flag"
	"fmt"
	"os"
	"runtime"

	"reminiyampet/internal/overlay"
	"reminiyampet/internal/preview"
)

func main() {
	// Win32 windows and their message queue belong to one OS thread.
	// Lock before any GUI call so the goroutine cannot migrate.
	runtime.LockOSThread()
	previewMode := flag.Bool("preview", false, "미리보기 PNG와 GIF를 저장하고 종료합니다")
	pngPath := flag.String("png", "yam_preview.png", "미리보기 PNG 경로")
	gifPath := flag.String("gif", "yam_demo.gif", "애니메이션 GIF 경로")
	chickenGIF := flag.String("chicken-gif", "", "저녁 치킨 박스 데모 GIF 경로")
	flag.Parse()

	if *chickenGIF != "" {
		if err := preview.WriteChickenDemo(*chickenGIF); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if *previewMode {
		if err := preview.Generate(*pngPath, *gifPath); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if err := overlay.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
