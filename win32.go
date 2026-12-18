package main

import (
	"runtime"
	"syscall"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	gdiplus  = syscall.NewLazyDLL("gdiplus.dll")
	ole32    = syscall.NewLazyDLL("ole32.dll")
	winmm    = syscall.NewLazyDLL("winmm.dll")

	procFindWindowW                   = user32.NewProc("FindWindowW")
	procFindWindowExW                 = user32.NewProc("FindWindowExW")
	procEnumWindows                   = user32.NewProc("EnumWindows")
	procSendMessageTimeoutW           = user32.NewProc("SendMessageTimeoutW")
	procGetWindowThreadProcessId      = user32.NewProc("GetWindowThreadProcessId")
	procClientToScreen                = user32.NewProc("ClientToScreen")
	procScreenToClient                = user32.NewProc("ScreenToClient")
	procGetClientRect                 = user32.NewProc("GetClientRect")
	procGetWindowLongPtrW             = user32.NewProc("GetWindowLongPtrW")
	procSetWindowLongPtrW             = user32.NewProc("SetWindowLongPtrW")
	procShowWindow                    = user32.NewProc("ShowWindow")
	procUpdateLayeredWindow           = user32.NewProc("UpdateLayeredWindow")
	procRegisterClassExW              = user32.NewProc("RegisterClassExW")
	procCreateWindowExW               = user32.NewProc("CreateWindowExW")
	procDefWindowProcW                = user32.NewProc("DefWindowProcW")
	procDestroyWindow                 = user32.NewProc("DestroyWindow")
	procPeekMessageW                  = user32.NewProc("PeekMessageW")
	procTranslateMessage              = user32.NewProc("TranslateMessage")
	procDispatchMessageW              = user32.NewProc("DispatchMessageW")
	procPostQuitMessage               = user32.NewProc("PostQuitMessage")
	procGetAsyncKeyState              = user32.NewProc("GetAsyncKeyState")
	procGetSystemMetrics              = user32.NewProc("GetSystemMetrics")
	procSystemParametersInfoW         = user32.NewProc("SystemParametersInfoW")
	procSetProcessDpiAwarenessContext = user32.NewProc("SetProcessDpiAwarenessContext")
	procMessageBoxW                   = user32.NewProc("MessageBoxW")
	procGetDesktopWindow              = user32.NewProc("GetDesktopWindow")
	procGetDC                         = user32.NewProc("GetDC")
	procReleaseDC                     = user32.NewProc("ReleaseDC")
	procGetModuleHandleW              = kernel32.NewProc("GetModuleHandleW")
	procLoadImageW                    = user32.NewProc("LoadImageW")
	procSetWindowPos                  = user32.NewProc("SetWindowPos")
	procRedrawWindow                  = user32.NewProc("RedrawWindow")
	procInvalidateRect                = user32.NewProc("InvalidateRect")

	procOpenProcess        = kernel32.NewProc("OpenProcess")
	procCloseHandle        = kernel32.NewProc("CloseHandle")
	procVirtualAllocEx     = kernel32.NewProc("VirtualAllocEx")
	procVirtualFreeEx      = kernel32.NewProc("VirtualFreeEx")
	procReadProcessMemory  = kernel32.NewProc("ReadProcessMemory")
	procWriteProcessMemory = kernel32.NewProc("WriteProcessMemory")

	procCreateCompatibleDC = gdi32.NewProc("CreateCompatibleDC")
	procBitBlt             = gdi32.NewProc("BitBlt")
	procDeleteDC           = gdi32.NewProc("DeleteDC")
	procSelectObject       = gdi32.NewProc("SelectObject")
	procDeleteObject       = gdi32.NewProc("DeleteObject")
	procCreateDIBSection   = gdi32.NewProc("CreateDIBSection")
	procGetObjectW         = gdi32.NewProc("GetObjectW")
	procGetDIBits          = gdi32.NewProc("GetDIBits")
	procCreateFontW        = gdi32.NewProc("CreateFontW")
	procSetBkMode          = gdi32.NewProc("SetBkMode")
	procSetTextColor       = gdi32.NewProc("SetTextColor")
	procDrawTextW          = user32.NewProc("DrawTextW")

	procSHGetDesktopFolder     = shell32.NewProc("SHGetDesktopFolder")
	procSHCreateItemWithParent = shell32.NewProc("SHCreateItemWithParent")
	procILFree                 = shell32.NewProc("ILFree")
	procSHGetFileInfoW         = shell32.NewProc("SHGetFileInfoW")
	procExtractIconExW         = shell32.NewProc("ExtractIconExW")
	procSHGetStockIconInfo     = shell32.NewProc("SHGetStockIconInfo")
	procSHChangeNotify         = shell32.NewProc("SHChangeNotify")
	procDrawIconEx             = user32.NewProc("DrawIconEx")
	procDestroyIcon            = user32.NewProc("DestroyIcon")

	shlwapi          = syscall.NewLazyDLL("shlwapi.dll")
	procStrRetToBufW = shlwapi.NewProc("StrRetToBufW")

	advapi32             = syscall.NewLazyDLL("advapi32.dll")
	procRegOpenKeyExW    = advapi32.NewProc("RegOpenKeyExW")
	procRegQueryValueExW = advapi32.NewProc("RegQueryValueExW")
	procRegSetValueExW   = advapi32.NewProc("RegSetValueExW")
	procRegCloseKey      = advapi32.NewProc("RegCloseKey")

	procCoInitializeEx = ole32.NewProc("CoInitializeEx")
	procCoUninitialize = ole32.NewProc("CoUninitialize")

	procGdiplusStartup               = gdiplus.NewProc("GdiplusStartup")
	procGdiplusShutdown              = gdiplus.NewProc("GdiplusShutdown")
	procGdipCreateBitmapFromScan0    = gdiplus.NewProc("GdipCreateBitmapFromScan0")
	procGdipGetImageGraphicsContext  = gdiplus.NewProc("GdipGetImageGraphicsContext")
	procGdipDeleteGraphics           = gdiplus.NewProc("GdipDeleteGraphics")
	procGdipDisposeImage             = gdiplus.NewProc("GdipDisposeImage")
	procGdipGraphicsClear            = gdiplus.NewProc("GdipGraphicsClear")
	procGdipSetSmoothingMode         = gdiplus.NewProc("GdipSetSmoothingMode")
	procGdipSetInterpolationMode     = gdiplus.NewProc("GdipSetInterpolationMode")
	procGdipSetCompositingQuality    = gdiplus.NewProc("GdipSetCompositingQuality")
	procGdipCreateSolidFill          = gdiplus.NewProc("GdipCreateSolidFill")
	procGdipDeleteBrush              = gdiplus.NewProc("GdipDeleteBrush")
	procGdipFillEllipse              = gdiplus.NewProc("GdipFillEllipse")
	procGdipFillPie                  = gdiplus.NewProc("GdipFillPie")
	procGdipFillRectangle            = gdiplus.NewProc("GdipFillRectangle")
	procGdipCreatePen1               = gdiplus.NewProc("GdipCreatePen1")
	procGdipDeletePen                = gdiplus.NewProc("GdipDeletePen")
	procGdipDrawEllipse              = gdiplus.NewProc("GdipDrawEllipse")
	procGdipSetPenWidth              = gdiplus.NewProc("GdipSetPenWidth")
	procGdipTranslateWorldTransform  = gdiplus.NewProc("GdipTranslateWorldTransform")
	procGdipRotateWorldTransform     = gdiplus.NewProc("GdipRotateWorldTransform")
	procGdipResetWorldTransform      = gdiplus.NewProc("GdipResetWorldTransform")
	procGdipCreateBitmapFromHBITMAP  = gdiplus.NewProc("GdipCreateBitmapFromHBITMAP")
	procGdipDrawImageRectRectI       = gdiplus.NewProc("GdipDrawImageRectRectI")
	procGdipLoadImageFromFile        = gdiplus.NewProc("GdipLoadImageFromFile")
	procGdipDrawImageRectI           = gdiplus.NewProc("GdipDrawImageRectI")
	procGdipGetImageWidth            = gdiplus.NewProc("GdipGetImageWidth")
	procGdipGetImageHeight           = gdiplus.NewProc("GdipGetImageHeight")
	procGdipBitmapLockBits           = gdiplus.NewProc("GdipBitmapLockBits")
	procGdipBitmapUnlockBits         = gdiplus.NewProc("GdipBitmapUnlockBits")
	procGdipCreateFontFamilyFromName = gdiplus.NewProc("GdipCreateFontFamilyFromName")
	procGdipDeleteFontFamily         = gdiplus.NewProc("GdipDeleteFontFamily")
	procGdipCreateFont               = gdiplus.NewProc("GdipCreateFont")
	procGdipDeleteFont               = gdiplus.NewProc("GdipDeleteFont")
	procGdipCreateStringFormat       = gdiplus.NewProc("GdipCreateStringFormat")
	procGdipDeleteStringFormat       = gdiplus.NewProc("GdipDeleteStringFormat")
	procGdipSetStringFormatAlign     = gdiplus.NewProc("GdipSetStringFormatAlign")
	procGdipSetStringFormatLineAlign = gdiplus.NewProc("GdipSetStringFormatLineAlign")
	procGdipSetStringFormatFlags     = gdiplus.NewProc("GdipSetStringFormatFlags")
	procGdipDrawString               = gdiplus.NewProc("GdipDrawString")
	procGdipSetTextRenderingHint     = gdiplus.NewProc("GdipSetTextRenderingHint")
	procGdipFlush                    = gdiplus.NewProc("GdipFlush")
	procGdipCreateLineBrush          = gdiplus.NewProc("GdipCreateLineBrush")
	procGdipSetLineGammaCorrection   = gdiplus.NewProc("GdipSetLineGammaCorrection")

	procPlaySoundW = winmm.NewProc("PlaySoundW")
)

const (
	wmCommand = 0x0111
	wmQuit    = 0x0012
	wmHotkey  = 0x0312

	smtoAbortIfHung = 0x0002

	processVMOperation = 0x0008
	processVMRead      = 0x0010
	processVMWrite     = 0x0020
	processQueryInfo   = 0x0400

	memCommit  = 0x1000
	memReserve = 0x2000
	memRelease = 0x8000
	pageRW     = 0x04

	gwlpStyle = ^uintptr(15) // -16

	lvsAutoArrange = 0x0100

	lvmFirst        = 0x1000
	lvmGetItemCount = lvmFirst + 4
	lvmSetItemPos32 = lvmFirst + 49
	lvmGetItemPos   = lvmFirst + 16
	lvmGetItemRect  = lvmFirst + 14
	lvmGetItemTextW = lvmFirst + 115
	lvmSetExtStyle  = lvmFirst + 54
	lvmGetExtStyle  = lvmFirst + 55
	lvsExSnapToGrid = 0x00080000

	lvirBounds = 0
	lvirIcon   = 1
	lvirLabel  = 2

	swHide = 0
	swShow = 5

	wsExLayered    = 0x00080000
	wsExTopmost    = 0x00000008
	wsExToolWindow = 0x00000080
	wsPopup        = 0x80000000
	wsVisible      = 0x10000000

	imageIcon = 1
	lrShared  = 0x00008000

	ulwAlpha   = 0x00000002
	acSrcOver  = 0
	acSrcAlpha = 1

	smXVirtualScreen  = 76
	smYVirtualScreen  = 77
	smCxVirtualScreen = 78
	smCyVirtualScreen = 79
	smCxScreen        = 0
	smCyScreen        = 1

	spiGetWorkArea = 0x0030

	biRGB = 0

	pmRemove = 0x0001

	vkEscape = 0x1B

	coinitApartment = 0x2

	shcontfFolders    = 0x0020
	shcontfNonFolders = 0x0040
	shgdnNormal       = 0
	shgdnForParsing   = 0x8000

	shgfiIcon      = 0x000000100
	siidRecycler   = 31
	shgsiIcon      = 0x000000100
	shgfiLargeIcon = 0x000000000
	shgfiPidl      = 0x000000008
	shgfiSysIcon   = 0x000004000

	siigbfIconOnly     = 0x4
	siigbfBiggerSizeOK = 0x1

	pixelFormat32bppPARGB = 0xE200B
	pixelFormat32bppARGB  = 0x26200A

	smoothingAntiAlias = 4
	interpolationHQ    = 7
	compositingHQ      = 2
	textAntiAlias      = 4

	stringAlignCenter = 1
	stringAlignNear   = 0
	fontStyleRegular  = 0

	sndAsync     = 0x0001
	sndMemory    = 0x0004
	sndNoDefault = 0x0002

	minAll = 419

	mbOK        = 0
	mbIconError = 0x10
	mbIconInfo  = 0x40
)

type point struct {
	X int32
	Y int32
}

type rect struct {
	Left   int32
	Top    int32
	Right  int32
	Bottom int32
}

type size struct {
	CX int32
	CY int32
}

type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSm     uintptr
}

type msg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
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

type bitmapInfo struct {
	Header bitmapInfoHeader
	Colors [1]uint32
}

type blendFunction struct {
	BlendOp             byte
	BlendFlags          byte
	SourceConstantAlpha byte
	AlphaFormat         byte
}

type guid struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

type gdiplusStartupInput struct {
	GdiplusVersion           uint32
	DebugEventCallback       uintptr
	SuppressBackgroundThread int32
	SuppressExternalCodecs   int32
}

type bitmapData struct {
	Width       uint32
	Height      uint32
	Stride      int32
	PixelFormat int32
	Scan0       uintptr
	Reserved    uintptr
}

var (
	iidIShellItem = guid{
		Data1: 0x43826d1e, Data2: 0xe718, Data3: 0x42ee,
		Data4: [8]byte{0xbc, 0x55, 0xa1, 0xe2, 0x61, 0xc3, 0x7b, 0xfe},
	}
	iidIShellItemImageFactory = guid{
		Data1: 0xbcc18b79, Data2: 0xba16, Data3: 0x442f,
		Data4: [8]byte{0x80, 0xc4, 0x8a, 0x59, 0xc3, 0x0c, 0x46, 0x3b},
	}
	iidIExtractIconW = guid{
		Data1: 0x000214fa, Data2: 0x0000, Data3: 0x0000,
		Data4: [8]byte{0xc0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46},
	}
)

func utf16Ptr(s string) *uint16 {
	p, err := syscall.UTF16PtrFromString(s)
	if err != nil {
		return nil
	}
	return p
}

func findWindow(class, title string) uintptr {
	var cls, ttl *uint16
	if class != "" {
		cls = utf16Ptr(class)
	}
	if title != "" {
		ttl = utf16Ptr(title)
	}
	hwnd, _, _ := procFindWindowW.Call(uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(ttl)))
	runtime.KeepAlive(cls)
	runtime.KeepAlive(ttl)
	return hwnd
}

func findWindowEx(parent, child uintptr, class, title string) uintptr {
	var cls, ttl *uint16
	if class != "" {
		cls = utf16Ptr(class)
	}
	if title != "" {
		ttl = utf16Ptr(title)
	}
	hwnd, _, _ := procFindWindowExW.Call(parent, child, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(ttl)))
	runtime.KeepAlive(cls)
	runtime.KeepAlive(ttl)
	return hwnd
}

func sendMessageTimeout(hwnd uintptr, msg uint32, wparam, lparam uintptr) (uintptr, bool) {
	var result uintptr
	r, _, _ := procSendMessageTimeoutW.Call(
		hwnd,
		uintptr(msg),
		wparam,
		lparam,
		smtoAbortIfHung,
		2000,
		uintptr(unsafe.Pointer(&result)),
	)
	return result, r != 0
}

func getWindowThreadProcessID(hwnd uintptr) uint32 {
	var pid uint32
	procGetWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	return pid
}

func clientToScreen(hwnd uintptr, pt *point) {
	procClientToScreen.Call(hwnd, uintptr(unsafe.Pointer(pt)))
}

func getClientRect(hwnd uintptr) rect {
	var r rect
	procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	return r
}

func getWindowStyle(hwnd uintptr) uintptr {
	style, _, _ := procGetWindowLongPtrW.Call(hwnd, gwlpStyle)
	return style
}

func setWindowStyle(hwnd, style uintptr) {
	procSetWindowLongPtrW.Call(hwnd, gwlpStyle, style)
}

func showWindow(hwnd uintptr, cmd int) {
	procShowWindow.Call(hwnd, uintptr(cmd))
}

func messageBox(title, text string, flags uintptr) {
	t := utf16Ptr(text)
	h := utf16Ptr(title)
	procMessageBoxW.Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(h)), flags)
	runtime.KeepAlive(t)
	runtime.KeepAlive(h)
}

func virtualScreen() rect {
	x, _, _ := procGetSystemMetrics.Call(smXVirtualScreen)
	y, _, _ := procGetSystemMetrics.Call(smYVirtualScreen)
	w, _, _ := procGetSystemMetrics.Call(smCxVirtualScreen)
	h, _, _ := procGetSystemMetrics.Call(smCyVirtualScreen)
	return rect{Left: int32(x), Top: int32(y), Right: int32(x + w), Bottom: int32(y + h)}
}

func workArea() rect {
	var r rect
	procSystemParametersInfoW.Call(spiGetWorkArea, 0, uintptr(unsafe.Pointer(&r)), 0)
	return r
}

func enableDPIAwareness() {
	// DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 = (HANDLE)-4
	procSetProcessDpiAwarenessContext.Call(^uintptr(3))
}

func coInit() {
	procCoInitializeEx.Call(0, coinitApartment)
}

func coUninit() {
	procCoUninitialize.Call()
}

func hrFailed(hr uintptr) bool {
	return int32(hr) < 0
}

func comRelease(obj uintptr) {
	if obj == 0 {
		return
	}
	vtbl := *(*uintptr)(unsafe.Pointer(obj))
	fn := *(*uintptr)(unsafe.Pointer(vtbl + 2*unsafe.Sizeof(uintptr(0))))
	syscall.SyscallN(fn, obj)
}

func comQueryInterface(obj uintptr, iid *guid) (uintptr, uintptr) {
	vtbl := *(*uintptr)(unsafe.Pointer(obj))
	fn := *(*uintptr)(unsafe.Pointer(vtbl))
	var out uintptr
	hr, _, _ := syscall.SyscallN(fn, obj, uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&out)))
	return out, hr
}

func comMethod(obj uintptr, index int, args ...uintptr) uintptr {
	vtbl := *(*uintptr)(unsafe.Pointer(obj))
	fn := *(*uintptr)(unsafe.Pointer(vtbl + uintptr(index)*unsafe.Sizeof(uintptr(0))))
	all := make([]uintptr, 0, 1+len(args))
	all = append(all, obj)
	all = append(all, args...)
	hr, _, _ := syscall.SyscallN(fn, all...)
	return hr
}
