package overlay

import "unsafe"

// Win32 layouts below match the amd64 Windows ABI. Sizes are checked on Linux
// too, because the field alignment is the same.

type wndClassEx struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     uintptr
	HIcon         uintptr
	HCursor       uintptr
	HbrBackground uintptr
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       uintptr
}

type winMsg struct {
	Hwnd    uintptr
	Message uint32
	Wparam  uintptr
	Lparam  uintptr
	Time    uint32
	PtX     int32
	PtY     int32
}

type winPoint struct {
	X, Y int32
}

type winSize struct {
	CX, CY int32
}

type winRect struct {
	Left, Top, Right, Bottom int32
}

type blendFunc struct {
	Op, Flags, Alpha, Format byte
}

type bitmapInfoHeader struct {
	Size          uint32
	Width         int32
	Height        int32
	Planes        uint16
	BitCount      uint16
	Compression   uint32
	SizeImage     uint32
	XPelsPerMeter int32
	YPelsPerMeter int32
	ClrUsed       uint32
	ClrImportant  uint32
}

type notifyIcon struct {
	CbSize           uint32
	HWnd             uintptr
	UID              uint32
	UFlags           uint32
	UCallbackMessage uint32
	HIcon            uintptr
	SzTip            [128]uint16
}

func abiOK() bool {
	return unsafe.Sizeof(uintptr(0)) == 8 &&
		unsafe.Sizeof(wndClassEx{}) == 80 &&
		unsafe.Sizeof(winMsg{}) == 48 &&
		unsafe.Sizeof(bitmapInfoHeader{}) == 40 &&
		unsafe.Sizeof(blendFunc{}) == 4 &&
		unsafe.Sizeof(winRect{}) == 16 &&
		unsafe.Sizeof(winPoint{}) == 8 &&
		unsafe.Sizeof(notifyIcon{}) == 296 &&
		unsafe.Offsetof(winMsg{}.Wparam) == 16 &&
		unsafe.Offsetof(winMsg{}.PtX) == 36
}
