//go:build windows

package overlay

import (
	"encoding/binary"
	"fmt"
	"image"
	"image/draw"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"reminiyampet/internal/gfx"
	"reminiyampet/internal/input"
	"reminiyampet/internal/pet"
)

const (
	wsPopup         = 0x80000000
	wsExLayered     = 0x00080000
	wsExTopmost     = 0x00000008
	wsExToolwindow  = 0x00000080
	wsExTransparent = 0x00000020
	wsExNoactivate  = 0x08000000

	swShowNoActivate = 4
	swpNoSize        = 0x0001
	swpNoMove        = 0x0002
	swpNoZOrder      = 0x0004
	swpNoActivate    = 0x0010
	swpFrameChanged  = 0x0020

	wmDestroy     = 0x0002
	wmClose       = 0x0010
	wmSetCursor   = 0x0020
	wmMouseMove   = 0x0200
	wmLButtonDown = 0x0201
	wmLButtonUp   = 0x0202
	wmRButtonUp   = 0x0205
	wmMouseWheel  = 0x020A
	wmInput       = 0x00FF
	wmTimer       = 0x0113
	wmApp         = 0x8000

	mfString    = 0x0000
	mfGrayed    = 0x0001
	mfChecked   = 0x0008
	mfPopup     = 0x0010
	mfSeparator = 0x0800

	tpmReturnCmd   = 0x0100
	tpmRightButton = 0x0002
	tpmNoNotify    = 0x0080

	nimAdd     = 0
	nimModify  = 1
	nimDelete  = 2
	nifMessage = 1
	nifIcon    = 2
	nifTip     = 4

	ulwAlpha   = 2
	acSrcAlpha = 1
	pmRemove   = 1
	wmQuit     = 0x0012
	idcArrow   = 32512

	trayMsg = wmApp + 1

	cmdTop        = 1
	cmdSize40     = 30
	cmdSize60     = 31
	cmdSize75     = 32
	cmdSize100    = 33
	cmdSize130    = 34
	cmdOp100      = 5
	cmdOp85       = 6
	cmdOp70       = 7
	cmdOp50       = 8
	cmdClick      = 9
	cmdQuit       = 10
	cmdPropAuto   = 20
	cmdPropCoffee = 21
	cmdPropChick  = 22
	cmdSkin       = 100
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	gdi32    = windows.NewLazySystemDLL("gdi32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")
	winmm    = windows.NewLazySystemDLL("winmm.dll")

	pRegisterClassExW              = user32.NewProc("RegisterClassExW")
	pCreateWindowExW               = user32.NewProc("CreateWindowExW")
	pDefWindowProcW                = user32.NewProc("DefWindowProcW")
	pDestroyWindow                 = user32.NewProc("DestroyWindow")
	pShowWindow                    = user32.NewProc("ShowWindow")
	pGetMessageW                   = user32.NewProc("GetMessageW")
	pPeekMessageW                  = user32.NewProc("PeekMessageW")
	pSetTimer                      = user32.NewProc("SetTimer")
	pKillTimer                     = user32.NewProc("KillTimer")
	pSystemParametersInfoW         = user32.NewProc("SystemParametersInfoW")
	pFindWindowW                   = user32.NewProc("FindWindowW")
	pGetWindowRect                 = user32.NewProc("GetWindowRect")
	pTranslateMessage              = user32.NewProc("TranslateMessage")
	pDispatchMessageW              = user32.NewProc("DispatchMessageW")
	pPostQuitMessage               = user32.NewProc("PostQuitMessage")
	pPostMessageW                  = user32.NewProc("PostMessageW")
	pGetSystemMetrics              = user32.NewProc("GetSystemMetrics")
	pLoadCursorW                   = user32.NewProc("LoadCursorW")
	pSetCursor                     = user32.NewProc("SetCursor")
	pGetCursorPos                  = user32.NewProc("GetCursorPos")
	pWindowFromPoint               = user32.NewProc("WindowFromPoint")
	pRegisterRawInputDevices       = user32.NewProc("RegisterRawInputDevices")
	pGetRawInputData               = user32.NewProc("GetRawInputData")
	pSetWindowPos                  = user32.NewProc("SetWindowPos")
	pGetWindowLongPtrW             = user32.NewProc("GetWindowLongPtrW")
	pSetWindowLongPtrW             = user32.NewProc("SetWindowLongPtrW")
	pSetCapture                    = user32.NewProc("SetCapture")
	pReleaseCapture                = user32.NewProc("ReleaseCapture")
	pSetForegroundWindow           = user32.NewProc("SetForegroundWindow")
	pCreatePopupMenu               = user32.NewProc("CreatePopupMenu")
	pAppendMenuW                   = user32.NewProc("AppendMenuW")
	pTrackPopupMenu                = user32.NewProc("TrackPopupMenu")
	pDestroyMenu                   = user32.NewProc("DestroyMenu")
	pSetWindowRgn                  = user32.NewProc("SetWindowRgn")
	pUpdateLayeredWindow           = user32.NewProc("UpdateLayeredWindow")
	pGetAsyncKeyState              = user32.NewProc("GetAsyncKeyState")
	pGetDC                         = user32.NewProc("GetDC")
	pReleaseDC                     = user32.NewProc("ReleaseDC")
	pMessageBoxW                   = user32.NewProc("MessageBoxW")
	pSetProcessDpiAwarenessContext = user32.NewProc("SetProcessDpiAwarenessContext")
	pSetProcessDPIAware            = user32.NewProc("SetProcessDPIAware")
	pCreateIconFromResourceEx      = user32.NewProc("CreateIconFromResourceEx")
	pDestroyIcon                   = user32.NewProc("DestroyIcon")

	pCreateCompatibleDC = gdi32.NewProc("CreateCompatibleDC")
	pDeleteDC           = gdi32.NewProc("DeleteDC")
	pCreateDIBSection   = gdi32.NewProc("CreateDIBSection")
	pSelectObject       = gdi32.NewProc("SelectObject")
	pDeleteObject       = gdi32.NewProc("DeleteObject")
	pExtCreateRegion    = gdi32.NewProc("ExtCreateRegion")

	pGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")
	pSetLastError     = kernel32.NewProc("SetLastError")
	pCreateMutexW     = kernel32.NewProc("CreateMutexW")
	pReleaseMutex     = kernel32.NewProc("ReleaseMutex")
	pCloseHandle      = kernel32.NewProc("CloseHandle")
	pShellNotifyIconW = shell32.NewProc("Shell_NotifyIconW")
	pTimeBeginPeriod  = winmm.NewProc("timeBeginPeriod")
	pTimeEndPeriod    = winmm.NewProc("timeEndPeriod")
)

var (
	globalApp  *app
	wndProcPtr uintptr
)

type app struct {
	hwnd         uintptr
	x, y         int32
	w, h         int32
	cfg          Config
	cfgPath      string
	lib          *pet.Library
	renderer     *pet.Renderer
	anim         *pet.Anim
	keys         *input.Poller
	mouse        input.Mouse
	cursor       uintptr
	dragging     bool
	dragDX       int32
	dragDY       int32
	inMenu       bool
	wheel        Wheel
	lastPose     pet.Pose
	lastWheel    time.Time
	lastDelta    int
	hdcMem       uintptr
	hbm          uintptr
	bits         []byte
	hIcon        uintptr
	logf         *os.File
	regionDirty  bool
	presentFails int
	mutexHandle  uintptr
	lastTick     time.Time
}

// Run opens the borderless layered window and animates until the user quits.
// The caller must be the OS thread that will own the window. Run locks that
// thread for the whole lifetime of the message loop.
func Run() error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if !abiOK() {
		return fmt.Errorf("unexpected pointer size")
	}
	a := &app{
		cfg:     LoadConfig(ConfigPath()),
		cfgPath: ConfigPath(),
		anim:    pet.NewAnim(),
		keys:    input.NewPoller(),
	}
	globalApp = a
	a.openLog()
	defer a.closeLog()
	defer func() {
		if rec := recover(); rec != nil {
			a.logfPrintf("panic: %v\n%s", rec, debug.Stack())
			a.fail(fmt.Errorf("얌이 예기치 않게 종료되었습니다: %v", rec))
		}
	}()
	a.logfPrintf("start v2")
	if !a.claimInstance() {
		return nil
	}
	defer a.releaseMutex()

	pSetProcessDpiAwarenessContext.Call(^uintptr(3)) // PER_MONITOR_AWARE_V2 == -4
	pSetProcessDPIAware.Call()
	pTimeBeginPeriod.Call(1)
	defer pTimeEndPeriod.Call(1)

	lib, err := pet.LoadLibrary(SkinDirs())
	if err != nil {
		a.fail(err)
		return err
	}
	a.lib = lib
	skin := lib.Get(a.cfg.Skin)
	a.cfg.Skin = skin.ID
	a.renderer = pet.NewRenderer(skin, a.cfg.Scale)
	a.renderer.SetChicken(pet.ChickenActive(a.cfg.DeskProp, time.Now().Hour()))

	if err := a.openWindow(); err != nil {
		a.fail(err)
		return err
	}
	defer a.cleanup()

	// Ignore keys already held and the cursor position at launch.
	a.keys.Edges(keyDown)
	var pt winPoint
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	a.mouse.Delta(int(pt.X), int(pt.Y))

	a.loop()
	return nil
}

func (a *app) openWindow() error {
	hinst, _, _ := pGetModuleHandleW.Call(0)
	cursor, _, _ := pLoadCursorW.Call(0, idcArrow)
	a.cursor = cursor
	wndProcPtr = windows.NewCallback(wndProc)

	className := utf16("ReminiDesktopPet")
	title := utf16("얌")
	wc := wndClassEx{
		CbSize:        uint32(unsafe.Sizeof(wndClassEx{})),
		LpfnWndProc:   wndProcPtr,
		HInstance:     hinst,
		HCursor:       cursor,
		LpszClassName: className,
	}
	if r, _, err := pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		a.logfPrintf("RegisterClassExW: %v", err)
	}
	runtime.KeepAlive(className)

	w, h := a.renderer.Size()
	a.place(w, h)

	ex := uintptr(wsExLayered | wsExToolwindow | wsExNoactivate)
	if a.cfg.AlwaysOnTop {
		ex |= wsExTopmost
	}
	if a.cfg.ClickThrough {
		ex |= wsExTransparent
	}
	hwnd, _, err := pCreateWindowExW.Call(
		ex,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(title)),
		wsPopup,
		u32(a.x), u32(a.y), uintptr(a.w), uintptr(a.h),
		0, 0, hinst, 0,
	)
	runtime.KeepAlive(className)
	runtime.KeepAlive(title)
	if hwnd == 0 {
		return fmt.Errorf("창을 만들지 못했습니다: %v", err)
	}
	a.hwnd = hwnd

	hdc, _, _ := pGetDC.Call(0)
	mem, _, _ := pCreateCompatibleDC.Call(hdc)
	pReleaseDC.Call(0, hdc)
	if mem == 0 {
		return fmt.Errorf("메모리 DC를 만들지 못했습니다")
	}
	a.hdcMem = mem
	if err := a.allocDIB(int(a.w), int(a.h)); err != nil {
		return err
	}

	img := a.renderer.Render(pet.Pose{Frame: pet.FrameIdle})
	a.present(img)
	a.hIcon = iconFromFrame(img)
	a.logfPrintf("window %d,%d %dx%d", a.x, a.y, a.w, a.h)
	pShowWindow.Call(a.hwnd, swShowNoActivate)
	a.addTray()
	a.applyChrome()
	a.registerWheel()
	return nil
}

func (a *app) loop() {
	a.regionDirty = true
	pSetTimer.Call(a.hwnd, 1, 16, 0)
	defer pKillTimer.Call(a.hwnd, 1)
	var msg winMsg
	for {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			if int32(r) < 0 {
				a.logfPrintf("GetMessageW failed")
			}
			return
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}
}

func (a *app) onTimer() {
	defer func() {
		if rec := recover(); rec != nil {
			a.logfPrintf("timer panic: %v\n%s", rec, debug.Stack())
			a.fail(fmt.Errorf("화면을 그리다 멈추었습니다: %v", rec))
			pPostQuitMessage.Call(0)
		}
	}()
	now := time.Now()
	dt := 0.016
	if !a.lastTick.IsZero() {
		dt = now.Sub(a.lastTick).Seconds()
	}
	a.lastTick = now
	a.renderer.SetChicken(pet.ChickenActive(a.cfg.DeskProp, now.Hour()))
	var pt winPoint
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	runtime.KeepAlive(pt)
	dx, dy := a.mouse.Delta(int(pt.X), int(pt.Y))
	pose := a.anim.Step(pet.Input{
		DT:        dt,
		KeyEdges:  a.keys.Edges(keyDown),
		MouseDX:   float64(dx),
		MouseDY:   float64(dy),
		MouseDown: keyDown(0x01) || keyDown(0x02),
	})
	a.lastPose = pose
	img := a.renderer.Render(pose)
	a.present(img)
	if a.regionDirty && !a.cfg.ClickThrough {
		a.updateRegion()
		a.regionDirty = false
	}
}

func (a *app) present(img *image.NRGBA) {
	if img == nil || len(a.bits) != len(img.Pix) {
		return
	}
	pix := img.Pix
	dst := a.bits
	for i := 0; i < len(pix); i += 4 {
		a8 := uint32(pix[i+3])
		dst[i] = byte(uint32(pix[i+2]) * a8 / 255)
		dst[i+1] = byte(uint32(pix[i+1]) * a8 / 255)
		dst[i+2] = byte(uint32(pix[i]) * a8 / 255)
		dst[i+3] = byte(a8)
	}
	ptDst := winPoint{a.x, a.y}
	ptSrc := winPoint{}
	sz := winSize{a.w, a.h}
	op := a.cfg.Opacity
	if op < 1 {
		op = 1
	}
	if op > 255 {
		op = 255
	}
	blend := blendFunc{Alpha: byte(op), Format: acSrcAlpha}
	ret, _, err := pUpdateLayeredWindow.Call(
		a.hwnd, 0,
		uintptr(unsafe.Pointer(&ptDst)),
		uintptr(unsafe.Pointer(&sz)),
		a.hdcMem,
		uintptr(unsafe.Pointer(&ptSrc)),
		0,
		uintptr(unsafe.Pointer(&blend)),
		ulwAlpha,
	)
	runtime.KeepAlive(ptDst)
	runtime.KeepAlive(sz)
	runtime.KeepAlive(blend)
	if ret == 0 && a.presentFails < 5 {
		a.presentFails++
		a.logfPrintf("UpdateLayeredWindow: %v", err)
	}
}

func (a *app) allocDIB(w, h int) error {
	var hdr bitmapInfoHeader
	hdr.Size = 40
	hdr.Width = int32(w)
	hdr.Height = -int32(h)
	hdr.Planes = 1
	hdr.BitCount = 32
	hdr.SizeImage = uint32(w * h * 4)
	var bits uintptr
	hb, _, err := pCreateDIBSection.Call(a.hdcMem, uintptr(unsafe.Pointer(&hdr)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	runtime.KeepAlive(hdr)
	if hb == 0 || bits == 0 {
		return fmt.Errorf("DIB를 만들지 못했습니다: %v", err)
	}
	// Select the new bitmap before deleting the old one. Deleting a bitmap
	// that is still selected into a DC is undefined and can blank the window.
	pSelectObject.Call(a.hdcMem, hb)
	if a.hbm != 0 {
		pDeleteObject.Call(a.hbm)
	}
	a.hbm = hb
	a.bits = unsafe.Slice((*byte)(unsafe.Pointer(bits)), w*h*4)
	a.w, a.h = int32(w), int32(h)
	a.regionDirty = true
	return nil
}

func (a *app) resize() {
	w, h := a.renderer.Size()
	if int(a.w) == w && int(a.h) == h {
		a.regionDirty = true
		return
	}
	// Keep the desk's bottom-center in place while the pet grows or shrinks.
	nx, ny := AnchorBottomCenter(int(a.x), int(a.y), int(a.w), int(a.h), w, h)
	nx, ny = FitWorkArea(nx, ny, w, h, a.workArea())
	a.x, a.y = int32(nx), int32(ny)
	if err := a.allocDIB(w, h); err != nil {
		a.logfPrintf("%v", err)
		return
	}
	pSetWindowPos.Call(a.hwnd, 0, u32(a.x), u32(a.y), uintptr(w), uintptr(h), swpNoZOrder|swpNoActivate)
}

func (a *app) applyChrome() {
	const gwlExStyle = ^uintptr(19) // -20
	cur, _, _ := pGetWindowLongPtrW.Call(a.hwnd, gwlExStyle)
	style := cur | wsExLayered | wsExToolwindow | wsExNoactivate
	if a.cfg.ClickThrough {
		style |= wsExTransparent
	} else {
		style &^= wsExTransparent
	}
	pSetWindowLongPtrW.Call(a.hwnd, gwlExStyle, style)
	insert := ^uintptr(1) // HWND_NOTOPMOST = -2
	if a.cfg.AlwaysOnTop {
		insert = ^uintptr(0) // HWND_TOPMOST = -1
	}
	pSetWindowPos.Call(a.hwnd, insert, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoActivate|swpFrameChanged)
}

func (a *app) updateRegion() {
	if a.cfg.ClickThrough || a.renderer == nil {
		return
	}
	// Per-pixel alpha already draws transparency. The region is only the hit
	// target, so it must cover every pose. The idle outline clips raised paws.
	frames := a.renderer.HitFrames()
	if len(frames) == 0 {
		return
	}
	w, h := frames[0].Bounds().Dx(), frames[0].Bounds().Dy()
	mask := pet.HitMask(frames, 32, 2)
	hrgn := regionFromMask(mask, w, h)
	if hrgn == 0 {
		return
	}
	pSetWindowRgn.Call(a.hwnd, hrgn, 1)
}

func regionFromMask(mask []byte, w, h int) uintptr {
	if w < 1 || h < 1 || len(mask) < w*h {
		return 0
	}
	rects := make([][4]int32, 0, 192)
	minL, minT := int32(w), int32(h)
	maxR, maxB := int32(0), int32(0)
	for y := 0; y < h; y++ {
		row := y * w
		x := 0
		for x < w {
			for x < w && mask[row+x] == 0 {
				x++
			}
			if x >= w {
				break
			}
			x0 := x
			for x < w && mask[row+x] != 0 {
				x++
			}
			rects = append(rects, [4]int32{int32(x0), int32(y), int32(x), int32(y + 1)})
			if int32(x0) < minL {
				minL = int32(x0)
			}
			if int32(y) < minT {
				minT = int32(y)
			}
			if int32(x) > maxR {
				maxR = int32(x)
			}
			if int32(y+1) > maxB {
				maxB = int32(y + 1)
			}
		}
	}
	if len(rects) == 0 {
		return 0
	}
	buf := make([]byte, 32+len(rects)*16)
	binary.LittleEndian.PutUint32(buf[0:], 32)
	binary.LittleEndian.PutUint32(buf[4:], 1)
	binary.LittleEndian.PutUint32(buf[8:], uint32(len(rects)))
	binary.LittleEndian.PutUint32(buf[12:], uint32(len(rects)*16))
	binary.LittleEndian.PutUint32(buf[16:], uint32(minL))
	binary.LittleEndian.PutUint32(buf[20:], uint32(minT))
	binary.LittleEndian.PutUint32(buf[24:], uint32(maxR))
	binary.LittleEndian.PutUint32(buf[28:], uint32(maxB))
	for i, rc := range rects {
		off := 32 + i*16
		binary.LittleEndian.PutUint32(buf[off:], uint32(rc[0]))
		binary.LittleEndian.PutUint32(buf[off+4:], uint32(rc[1]))
		binary.LittleEndian.PutUint32(buf[off+8:], uint32(rc[2]))
		binary.LittleEndian.PutUint32(buf[off+12:], uint32(rc[3]))
	}
	hrgn, _, _ := pExtCreateRegion.Call(0, uintptr(len(buf)), uintptr(unsafe.Pointer(&buf[0])))
	runtime.KeepAlive(buf)
	return hrgn
}

func wndProc(hwnd, msg, wp, lp uintptr) uintptr {
	if globalApp != nil {
		if handled, ret := globalApp.proc(hwnd, msg, wp, lp); handled {
			return ret
		}
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, msg, wp, lp)
	return r
}

func (a *app) proc(hwnd, msg, wp, lp uintptr) (bool, uintptr) {
	switch msg {
	case wmTimer:
		a.onTimer()
		return true, 0
	case wmSetCursor:
		pSetCursor.Call(a.cursor)
		return true, 1
	case wmLButtonDown:
		if a.cfg.ClickThrough {
			return true, 0
		}
		var pt winPoint
		pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
		a.dragging = true
		a.dragDX = pt.X - a.x
		a.dragDY = pt.Y - a.y
		pSetCapture.Call(hwnd)
		return true, 0
	case wmMouseMove:
		if a.dragging {
			var pt winPoint
			pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
			a.x = pt.X - a.dragDX
			a.y = pt.Y - a.dragDY
		}
		return true, 0
	case wmLButtonUp:
		if a.dragging {
			a.dragging = false
			pReleaseCapture.Call()
			a.cfg.X, a.cfg.Y = int(a.x), int(a.y)
			_ = SaveConfig(a.cfgPath, a.cfg)
		}
		return true, 0
	case wmRButtonUp:
		a.showMenu()
		return true, 0
	case wmMouseWheel:
		a.applyWheel(wheelDelta(wp))
		return true, 0
	case wmInput:
		// Background wheel only. Foreground wheels also arrive as WM_MOUSEWHEEL.
		if wp == 1 {
			a.onRawWheel(lp)
		}
		return true, 0
	case trayMsg:
		if lp == wmRButtonUp || lp == wmLButtonUp {
			a.showMenu()
		}
		return true, 0
	case wmClose:
		a.removeTray()
		pDestroyWindow.Call(hwnd)
		return true, 0
	case wmDestroy:
		pPostQuitMessage.Call(0)
		return true, 0
	default:
		return false, 0
	}
}

func (a *app) showMenu() {
	if a.inMenu || a.hwnd == 0 {
		return
	}
	a.inMenu = true
	defer func() { a.inMenu = false }()

	menu := mustMenu()
	defer pDestroyMenu.Call(menu)
	appendItem(menu, cmdTop, "항상 위", a.cfg.AlwaysOnTop)

	sizeMenu := mustMenu()
	appendGray(sizeMenu, fmt.Sprintf("현재 크기: %d%% (휠로 조절)", ScalePercent(a.cfg.Scale)))
	pAppendMenuW.Call(sizeMenu, mfSeparator, 0, 0)
	appendItem(sizeMenu, cmdSize40, "40%", near(a.cfg.Scale, 0.40))
	appendItem(sizeMenu, cmdSize60, "60%", near(a.cfg.Scale, 0.60))
	appendItem(sizeMenu, cmdSize75, "75%", near(a.cfg.Scale, 0.75))
	appendItem(sizeMenu, cmdSize100, "100%", near(a.cfg.Scale, 1))
	appendItem(sizeMenu, cmdSize130, "130%", near(a.cfg.Scale, 1.30))
	appendPopup(menu, sizeMenu, "크기 조절")

	opMenu := mustMenu()
	appendItem(opMenu, cmdOp100, "100%", a.cfg.Opacity >= 250)
	appendItem(opMenu, cmdOp85, "85%", a.cfg.Opacity >= 200 && a.cfg.Opacity < 250)
	appendItem(opMenu, cmdOp70, "70%", a.cfg.Opacity >= 150 && a.cfg.Opacity < 200)
	appendItem(opMenu, cmdOp50, "50%", a.cfg.Opacity < 150)
	appendPopup(menu, opMenu, "투명도")

	appendItem(menu, cmdClick, "클릭 통과", a.cfg.ClickThrough)

	propMenu := mustMenu()
	appendItem(propMenu, cmdPropAuto, "자동 (18~24시 치킨)", a.cfg.DeskProp == pet.PropAuto)
	appendItem(propMenu, cmdPropCoffee, "커피 고정", a.cfg.DeskProp == pet.PropCoffee)
	appendItem(propMenu, cmdPropChick, "치킨박스 고정", a.cfg.DeskProp == pet.PropChicken)
	appendPopup(menu, propMenu, "책상 소품")

	charMenu := mustMenu()
	skins := a.lib.List()
	for i, s := range skins {
		appendItem(charMenu, cmdSkin+i, s.Label(), s.ID == a.cfg.Skin)
	}
	appendPopup(menu, charMenu, "캐릭터 변경")
	pAppendMenuW.Call(menu, mfSeparator, 0, 0)
	appendItem(menu, cmdQuit, "종료", false)

	var pt winPoint
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	pSetForegroundWindow.Call(a.hwnd)
	cmd, _, _ := pTrackPopupMenu.Call(menu, tpmReturnCmd|tpmRightButton|tpmNoNotify, uintptr(pt.X), uintptr(pt.Y), 0, a.hwnd, 0)
	pPostMessageW.Call(a.hwnd, 0, 0, 0)
	a.onCommand(int(cmd))
}

func (a *app) onCommand(cmd int) {
	switch cmd {
	case cmdTop:
		a.cfg.AlwaysOnTop = !a.cfg.AlwaysOnTop
		a.applyChrome()
	case cmdSize40:
		a.setScale(0.40)
	case cmdSize60:
		a.setScale(0.60)
	case cmdSize75:
		a.setScale(0.75)
	case cmdSize100:
		a.setScale(1)
	case cmdSize130:
		a.setScale(1.30)
	case cmdOp100:
		a.cfg.Opacity = 255
	case cmdOp85:
		a.cfg.Opacity = 217
	case cmdOp70:
		a.cfg.Opacity = 178
	case cmdOp50:
		a.cfg.Opacity = 128
	case cmdClick:
		a.cfg.ClickThrough = !a.cfg.ClickThrough
		a.applyChrome()
		if a.cfg.ClickThrough {
			pSetWindowRgn.Call(a.hwnd, 0, 1)
		} else {
			a.regionDirty = true
		}
	case cmdPropAuto:
		a.setProp(pet.PropAuto)
	case cmdPropCoffee:
		a.setProp(pet.PropCoffee)
	case cmdPropChick:
		a.setProp(pet.PropChicken)
	case cmdQuit:
		a.cfg.X, a.cfg.Y = int(a.x), int(a.y)
		_ = SaveConfig(a.cfgPath, a.cfg)
		a.removeTray()
		pDestroyWindow.Call(a.hwnd)
		return
	default:
		if cmd >= cmdSkin {
			skins := a.lib.List()
			i := cmd - cmdSkin
			if i >= 0 && i < len(skins) {
				a.cfg.Skin = skins[i].ID
				a.renderer.SetSkin(skins[i])
				a.resize()
				img := a.renderer.Render(pet.Pose{Frame: pet.FrameIdle})
				a.present(img)
				if a.hIcon != 0 {
					pDestroyIcon.Call(a.hIcon)
				}
				a.hIcon = iconFromFrame(img)
				a.updateTray()
			}
		}
	}
	a.cfg.X, a.cfg.Y = int(a.x), int(a.y)
	_ = SaveConfig(a.cfgPath, a.cfg)
}

func (a *app) setProp(mode string) {
	a.cfg.DeskProp = pet.NormalizeProp(mode)
	a.renderer.SetChicken(pet.ChickenActive(a.cfg.DeskProp, time.Now().Hour()))
	frame := pet.FrameIdle
	img := a.renderer.Render(pet.Pose{Frame: frame})
	a.present(img)
}

func (a *app) setScale(scale float64) {
	pct := ScalePercent(scale)
	a.cfg.ScalePercent = pct
	a.cfg.Scale = float64(pct) / 100
	a.renderer.SetScale(a.cfg.Scale)
	a.resize()
}

func (a *app) applyWheel(delta int) {
	if delta == 0 || a.cfg.ClickThrough {
		return
	}
	// WM_MOUSEWHEEL and the raw sink can report the same notch.
	if delta == a.lastDelta && time.Since(a.lastWheel) < 8*time.Millisecond {
		return
	}
	a.lastWheel = time.Now()
	a.lastDelta = delta
	steps := a.wheel.Steps(delta)
	if steps == 0 {
		return
	}
	frame := a.lastPose
	if frame.Frame == "" {
		frame.Frame = pet.FrameIdle
	}
	a.setScale(ApplyWheel(a.cfg.Scale, steps))
	a.cfg.X, a.cfg.Y = int(a.x), int(a.y)
	_ = SaveConfig(a.cfgPath, a.cfg)
	a.present(a.renderer.Render(frame))
}

func (a *app) addTray() {
	nid := a.trayData()
	pShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(&nid)))
	runtime.KeepAlive(nid)
}

func (a *app) updateTray() {
	if a.hwnd == 0 {
		return
	}
	nid := a.trayData()
	pShellNotifyIconW.Call(nimModify, uintptr(unsafe.Pointer(&nid)))
	runtime.KeepAlive(nid)
}

func (a *app) removeTray() {
	if a.hwnd == 0 {
		return
	}
	nid := a.trayData()
	pShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(&nid)))
	runtime.KeepAlive(nid)
}

func (a *app) trayData() notifyIcon {
	var nid notifyIcon
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.HWnd = a.hwnd
	nid.UID = 1
	nid.UFlags = nifMessage | nifIcon | nifTip
	nid.UCallbackMessage = trayMsg
	nid.HIcon = a.hIcon
	label := "REMINI"
	if a.renderer != nil && a.renderer.Skin() != nil {
		label = a.renderer.Skin().Label()
	}
	tip, _ := windows.UTF16FromString(label)
	copy(nid.SzTip[:], tip)
	return nid
}

func (a *app) cleanup() {
	if a.hwnd == 0 {
		return
	}
	a.cfg.X, a.cfg.Y = int(a.x), int(a.y)
	_ = SaveConfig(a.cfgPath, a.cfg)
	a.removeTray()
	if a.hIcon != 0 {
		pDestroyIcon.Call(a.hIcon)
	}
	if a.hbm != 0 {
		pDeleteObject.Call(a.hbm)
	}
	if a.hdcMem != 0 {
		pDeleteDC.Call(a.hdcMem)
	}
}

func (a *app) openLog() {
	f, err := os.OpenFile(filepath.Join(os.TempDir(), "ReminiYamPet.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return
	}
	a.logf = f
	a.logfPrintf("---- %s ----", time.Now().Format(time.RFC3339))
}

func (a *app) closeLog() {
	if a.logf != nil {
		a.logf.Close()
	}
}

func (a *app) logfPrintf(format string, args ...any) {
	if a.logf != nil {
		fmt.Fprintf(a.logf, format+"\n", args...)
	}
}

func (a *app) fail(err error) {
	a.logfPrintf("%v", err)
	text := utf16(err.Error())
	title := utf16("얌")
	pMessageBoxW.Call(0, uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(title)), 0x10)
	runtime.KeepAlive(text)
	runtime.KeepAlive(title)
}

func (a *app) place(w, h int) {
	nx, ny := ClampVisible(a.cfg.X, a.cfg.Y, w, h, a.workArea())
	if nx != a.cfg.X || ny != a.cfg.Y {
		a.logfPrintf("position %d,%d clamped to %d,%d", a.cfg.X, a.cfg.Y, nx, ny)
	}
	a.cfg.X, a.cfg.Y = nx, ny
	a.x, a.y = int32(nx), int32(ny)
	a.w, a.h = int32(w), int32(h)
}

func (a *app) workArea() Rect {
	var rc winRect
	r, _, _ := pSystemParametersInfoW.Call(0x0030, 0, uintptr(unsafe.Pointer(&rc)), 0)
	runtime.KeepAlive(rc)
	if r == 0 || rc.Right <= rc.Left || rc.Bottom <= rc.Top {
		sw, _, _ := pGetSystemMetrics.Call(0)
		sh, _, _ := pGetSystemMetrics.Call(1)
		if sw == 0 {
			sw = 1920
		}
		if sh == 0 {
			sh = 1080
		}
		return Rect{Right: int(sw), Bottom: int(sh)}
	}
	return Rect{Left: int(rc.Left), Top: int(rc.Top), Right: int(rc.Right), Bottom: int(rc.Bottom)}
}

// claimInstance returns false when another live window was found and shown.
// A stale mutex with no window does not block a new pet from opening.
func (a *app) claimInstance() bool {
	name := utf16(`Local\ReminiDesktopPet`)
	pSetLastError.Call(0)
	h, _, err := pCreateMutexW.Call(0, 1, uintptr(unsafe.Pointer(name)))
	runtime.KeepAlive(name)
	if h == 0 {
		a.logfPrintf("CreateMutexW: %v", err)
		return true
	}
	already := false
	if errno, ok := err.(windows.Errno); ok && errno == 183 {
		already = true
	}
	if !already {
		a.mutexHandle = h
		return true
	}
	className := utf16("ReminiDesktopPet")
	hwnd, _, _ := pFindWindowW.Call(uintptr(unsafe.Pointer(className)), 0)
	runtime.KeepAlive(className)
	pCloseHandle.Call(h)
	if hwnd == 0 {
		a.logfPrintf("previous instance has no window; starting a new one")
		return true
	}
	a.reveal(hwnd)
	a.logfPrintf("showed existing window %x", hwnd)
	return false
}

func (a *app) reveal(hwnd uintptr) {
	var rc winRect
	pGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&rc)))
	runtime.KeepAlive(rc)
	w := int(rc.Right - rc.Left)
	h := int(rc.Bottom - rc.Top)
	if w < 64 || h < 64 {
		w, h = 560, 585
	}
	x, y := ClampVisible(int(rc.Left), int(rc.Top), w, h, a.workArea())
	const swpShowWindow = 0x0040
	const swpAsync = 0x4000
	pSetWindowPos.Call(hwnd, ^uintptr(0), u32(int32(x)), u32(int32(y)), uintptr(w), uintptr(h), swpNoActivate|swpShowWindow|swpAsync)
	pShowWindow.Call(hwnd, swShowNoActivate)
}

func (a *app) releaseMutex() {
	if a.mutexHandle == 0 {
		return
	}
	pReleaseMutex.Call(a.mutexHandle)
	pCloseHandle.Call(a.mutexHandle)
	a.mutexHandle = 0
}

func (a *app) registerWheel() {
	type rawInputDevice struct {
		usagePage uint16
		usage     uint16
		flags     uint32
		hwnd      uintptr
	}
	rid := rawInputDevice{
		usagePage: 0x01,       // generic desktop
		usage:     0x02,       // mouse
		flags:     0x00000100, // RIDEV_INPUTSINK: wheel works without stealing focus
		hwnd:      a.hwnd,
	}
	pRegisterRawInputDevices.Call(uintptr(unsafe.Pointer(&rid)), 1, unsafe.Sizeof(rid))
	runtime.KeepAlive(rid)
}

func (a *app) onRawWheel(lparam uintptr) {
	const ridInput = 0x10000003
	const header = 24
	var size uint32
	pGetRawInputData.Call(lparam, ridInput, 0, uintptr(unsafe.Pointer(&size)), header)
	if size < header+12 || size > 2048 {
		return
	}
	buf := make([]byte, size)
	n, _, _ := pGetRawInputData.Call(lparam, ridInput, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)), header)
	runtime.KeepAlive(buf)
	if n == 0 || n == ^uintptr(0) || int(n) < header+6 {
		return
	}
	flags := binary.LittleEndian.Uint16(buf[header+2 : header+4])
	if flags&0x0400 == 0 { // RI_MOUSE_WHEEL
		return
	}
	delta := int(int16(binary.LittleEndian.Uint16(buf[header+4 : header+6])))
	if !a.cursorOverPet() {
		return
	}
	a.applyWheel(delta)
}

func (a *app) cursorOverPet() bool {
	if a.hwnd == 0 || a.cfg.ClickThrough {
		return false
	}
	var pt winPoint
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	runtime.KeepAlive(pt)
	under := windowFromPoint(pt)
	return under == a.hwnd
}

func windowFromPoint(pt winPoint) uintptr {
	packed := uintptr(uint32(pt.X)) | uintptr(uint32(pt.Y))<<32
	hwnd, _, _ := pWindowFromPoint.Call(packed)
	return hwnd
}

func wheelDelta(wparam uintptr) int {
	return int(int16(uint16(wparam >> 16)))
}

func keyDown(vk int) bool {
	r, _, _ := pGetAsyncKeyState.Call(uintptr(vk))
	return input.AsyncDown(r)
}

func mustMenu() uintptr {
	m, _, _ := pCreatePopupMenu.Call()
	return m
}

func appendGray(menu uintptr, label string) {
	text := utf16(label)
	pAppendMenuW.Call(menu, mfString|mfGrayed, 0, uintptr(unsafe.Pointer(text)))
	runtime.KeepAlive(text)
}

func appendItem(menu uintptr, id int, label string, checked bool) {
	flags := uintptr(mfString)
	if checked {
		flags |= mfChecked
	}
	text := utf16(label)
	pAppendMenuW.Call(menu, flags, uintptr(id), uintptr(unsafe.Pointer(text)))
	runtime.KeepAlive(text)
}

func appendPopup(parent, child uintptr, label string) {
	text := utf16(label)
	pAppendMenuW.Call(parent, mfPopup, child, uintptr(unsafe.Pointer(text)))
	runtime.KeepAlive(text)
}

func utf16(s string) *uint16 {
	p, err := windows.UTF16PtrFromString(s)
	if err != nil {
		p, _ = windows.UTF16PtrFromString("?")
	}
	return p
}

func u32(v int32) uintptr { return uintptr(int64(v)) }

func near(a, b float64) bool {
	d := a - b
	if d < 0 {
		d = -d
	}
	return d < 0.02
}

func iconFromFrame(img *image.NRGBA) uintptr {
	b := img.Bounds()
	side := b.Dx()
	if b.Dy() < side {
		side = b.Dy()
	}
	crop := image.NewNRGBA(image.Rect(0, 0, side, side))
	draw.Draw(crop, crop.Bounds(), img, image.Pt(b.Min.X+(b.Dx()-side)/2, b.Min.Y), draw.Src)
	return iconFromImage(gfx.ScaleNRGBA(crop, 32, 32))
}

// iconFromImage builds a classic 32-bit icon resource (XOR bitmap + AND mask).
func iconFromImage(img *image.NRGBA) uintptr {
	const s = 32
	xorSize := s * s * 4
	maskStride := 4
	maskSize := maskStride * s
	buf := make([]byte, 40+xorSize+maskSize)
	binary.LittleEndian.PutUint32(buf[0:], 40)
	binary.LittleEndian.PutUint32(buf[4:], s)
	binary.LittleEndian.PutUint32(buf[8:], s*2)
	binary.LittleEndian.PutUint16(buf[12:], 1)
	binary.LittleEndian.PutUint16(buf[14:], 32)
	binary.LittleEndian.PutUint32(buf[20:], uint32(xorSize+maskSize))
	for y := 0; y < s; y++ {
		srcY := s - 1 - y
		for x := 0; x < s; x++ {
			i := img.PixOffset(x, srcY)
			o := 40 + (y*s+x)*4
			r, g, b, a := img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3]
			buf[o] = byte(uint16(b) * uint16(a) / 255)
			buf[o+1] = byte(uint16(g) * uint16(a) / 255)
			buf[o+2] = byte(uint16(r) * uint16(a) / 255)
			buf[o+3] = a
			if a < 128 {
				buf[40+xorSize+y*maskStride+x/8] |= 0x80 >> uint(x%8)
			}
		}
	}
	h, _, _ := pCreateIconFromResourceEx.Call(
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(len(buf)),
		1,
		0x00030000,
		s, s, 0,
	)
	runtime.KeepAlive(buf)
	return h
}
