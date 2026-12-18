package main

import (
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"
)

type rectF struct {
	X float32
	Y float32
	W float32
	H float32
}

func f32(v float32) uintptr { return uintptr(math.Float32bits(v)) }

func i32(v int32) uintptr { return uintptr(uint32(v)) }

type overlay struct {
	hwnd    uintptr
	hdc     uintptr
	mem     uintptr
	dib     uintptr
	oldBmp  uintptr
	bits    uintptr
	bmp     uintptr
	gfx     uintptr
	token   uintptr
	W       int
	H       int
	OriginX int
	OriginY int

	family uintptr
	font   uintptr
	format uintptr
	ink    uintptr
	white  uintptr

	textDC   uintptr
	textDIB  uintptr
	textBits uintptr
	textFont uintptr
	textW    int
	textH    int

	viewDC   uintptr
	viewDIB  uintptr
	viewBits uintptr
	wall     []byte
	visible  bool
}

var overlayWndCB = syscall.NewCallback(overlayWndProc)

func overlayWndProc(hwnd, msg, wp, lp uintptr) uintptr {
	if msg == 0x0002 { // WM_DESTROY
		procPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, msg, wp, lp)
	return r
}

// loadAppIcon reads the Pac-Man icon embedded in the executable.
// The name 1 is MAKEINTRESOURCE(1), the icon resource id.
func loadAppIcon(inst uintptr, px int) uintptr {
	h, _, _ := procLoadImageW.Call(inst, 1, imageIcon, uintptr(px), uintptr(px), lrShared)
	return h
}

func newOverlay() (*overlay, error) {
	vs := virtualScreen()
	w := int(vs.Right - vs.Left)
	h := int(vs.Bottom - vs.Top)
	if w < 1 || h < 1 {
		return nil, errf("屏幕尺寸无效")
	}

	inst, _, _ := procGetModuleHandleW.Call(0)
	className := utf16Ptr("DeskFireOverlay")
	wc := wndClassEx{
		WndProc:   overlayWndCB,
		Instance:  inst,
		ClassName: className,
		Icon:      loadAppIcon(inst, 32),
		IconSm:    loadAppIcon(inst, 16),
	}
	wc.Size = uint32(unsafe.Sizeof(wc))
	atom, _, _ := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	runtime.KeepAlive(className)
	if atom == 0 {
		return nil, errf("无法注册动画窗口")
	}

	title := utf16Ptr("桌面吃豆人")
	hwnd, _, _ := procCreateWindowExW.Call(
		uintptr(wsExTopmost|wsExToolWindow),
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(title)),
		uintptr(wsPopup),
		uintptr(vs.Left), uintptr(vs.Top), uintptr(w), uintptr(h),
		0, 0, inst, 0,
	)
	runtime.KeepAlive(className)
	runtime.KeepAlive(title)
	if hwnd == 0 {
		return nil, errf("无法创建动画窗口")
	}

	screenDC, _, _ := procGetDC.Call(0)
	mem, _, _ := procCreateCompatibleDC.Call(screenDC)
	var bmi bitmapInfo
	bmi.Header.Size = uint32(unsafe.Sizeof(bmi.Header))
	bmi.Header.Width = int32(w)
	bmi.Header.Height = int32(-h)
	bmi.Header.Planes = 1
	bmi.Header.BitCount = 32
	bmi.Header.Compression = biRGB
	var bits uintptr
	dib, _, _ := procCreateDIBSection.Call(mem, uintptr(unsafe.Pointer(&bmi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if dib == 0 || bits == 0 || mem == 0 {
		procReleaseDC.Call(0, screenDC)
		return nil, errf("无法创建画布")
	}
	old, _, _ := procSelectObject.Call(mem, dib)
	viewDC, _, _ := procCreateCompatibleDC.Call(screenDC)
	var viewBits uintptr
	viewDIB, _, _ := procCreateDIBSection.Call(viewDC, uintptr(unsafe.Pointer(&bmi)), 0, uintptr(unsafe.Pointer(&viewBits)), 0, 0)
	if viewDC == 0 || viewDIB == 0 || viewBits == 0 {
		procReleaseDC.Call(0, screenDC)
		return nil, errf("无法创建画面")
	}
	procSelectObject.Call(viewDC, viewDIB)
	procReleaseDC.Call(0, screenDC)

	var input gdiplusStartupInput
	input.GdiplusVersion = 1
	var token uintptr
	st, _, _ := procGdiplusStartup.Call(uintptr(unsafe.Pointer(&token)), uintptr(unsafe.Pointer(&input)), 0)
	if st != 0 {
		return nil, errf("GDI+ 初始化失败 (%d)", st)
	}
	var bmp uintptr
	stride := w * 4
	st, _, _ = procGdipCreateBitmapFromScan0.Call(
		uintptr(w), uintptr(h), uintptr(stride),
		pixelFormat32bppPARGB, bits,
		uintptr(unsafe.Pointer(&bmp)),
	)
	if st != 0 || bmp == 0 {
		procGdiplusShutdown.Call(token)
		return nil, errf("无法创建 GDI+ 画布 (%d)", st)
	}
	var gfx uintptr
	st, _, _ = procGdipGetImageGraphicsContext.Call(bmp, uintptr(unsafe.Pointer(&gfx)))
	if st != 0 || gfx == 0 {
		procGdipDisposeImage.Call(bmp)
		procGdiplusShutdown.Call(token)
		return nil, errf("无法创建绘图上下文 (%d)", st)
	}
	procGdipSetSmoothingMode.Call(gfx, smoothingAntiAlias)
	procGdipSetInterpolationMode.Call(gfx, interpolationHQ)
	procGdipSetCompositingQuality.Call(gfx, compositingHQ)
	procGdipSetTextRenderingHint.Call(gfx, textAntiAlias)

	ov := &overlay{
		hwnd: hwnd, mem: mem, dib: dib, oldBmp: old, bits: bits,
		viewDC: viewDC, viewDIB: viewDIB, viewBits: viewBits,
		bmp: bmp, gfx: gfx, token: token,
		W: w, H: h, OriginX: int(vs.Left), OriginY: int(vs.Top),
	}
	ov.family, ov.font, ov.format = makeUIFont()
	ov.ink = solidBrush(0xFF141414)
	ov.white = solidBrush(0xFFFFFFFF)
	return ov, nil
}

func makeUIFont() (family, font, format uintptr) {
	for _, name := range []string{"Microsoft YaHei UI", "Microsoft YaHei", "Segoe UI", "Tahoma"} {
		n := utf16Ptr(name)
		var fam uintptr
		st, _, _ := procGdipCreateFontFamilyFromName.Call(uintptr(unsafe.Pointer(n)), 0, uintptr(unsafe.Pointer(&fam)))
		runtime.KeepAlive(n)
		if st != 0 || fam == 0 {
			continue
		}
		var fnt uintptr
		st, _, _ = procGdipCreateFont.Call(fam, f32(13), fontStyleRegular, 2, uintptr(unsafe.Pointer(&fnt)))
		if st != 0 || fnt == 0 {
			procGdipDeleteFontFamily.Call(fam)
			continue
		}
		var sf uintptr
		procGdipCreateStringFormat.Call(0, 0, uintptr(unsafe.Pointer(&sf)))
		procGdipSetStringFormatAlign.Call(sf, stringAlignCenter)
		procGdipSetStringFormatLineAlign.Call(sf, stringAlignNear)
		return fam, fnt, sf
	}
	return 0, 0, 0
}

func solidBrush(color uint32) uintptr {
	var b uintptr
	procGdipCreateSolidFill.Call(uintptr(color), uintptr(unsafe.Pointer(&b)))
	return b
}

func (o *overlay) close() {
	if o == nil {
		return
	}
	if o.white != 0 {
		procGdipDeleteBrush.Call(o.white)
	}
	if o.ink != 0 {
		procGdipDeleteBrush.Call(o.ink)
	}
	if o.format != 0 {
		procGdipDeleteStringFormat.Call(o.format)
	}
	if o.font != 0 {
		procGdipDeleteFont.Call(o.font)
	}
	if o.family != 0 {
		procGdipDeleteFontFamily.Call(o.family)
	}
	if o.gfx != 0 {
		procGdipDeleteGraphics.Call(o.gfx)
	}
	if o.bmp != 0 {
		procGdipDisposeImage.Call(o.bmp)
	}
	if o.token != 0 {
		procGdiplusShutdown.Call(o.token)
	}
	if o.mem != 0 && o.oldBmp != 0 {
		procSelectObject.Call(o.mem, o.oldBmp)
	}
	if o.dib != 0 {
		procDeleteObject.Call(o.dib)
	}
	if o.textFont != 0 {
		procDeleteObject.Call(o.textFont)
	}
	if o.textDIB != 0 {
		procDeleteObject.Call(o.textDIB)
	}
	if o.textDC != 0 {
		procDeleteDC.Call(o.textDC)
	}
	if o.viewDIB != 0 {
		procDeleteObject.Call(o.viewDIB)
	}
	if o.viewDC != 0 {
		procDeleteDC.Call(o.viewDC)
	}
	if o.mem != 0 {
		procDeleteDC.Call(o.mem)
	}
	if o.hwnd != 0 {
		procDestroyWindow.Call(o.hwnd)
	}
	*o = overlay{}
}

func (o *overlay) begin() {
	procGdipGraphicsClear.Call(o.gfx, 0)
	procGdipResetWorldTransform.Call(o.gfx)
}

func (o *overlay) flush() {
	if o.gfx != 0 {
		procGdipFlush.Call(o.gfx, 1)
	}
}

func (o *overlay) present() {
	// A layered window never showed up in the screen capture, so the
	// animation is painted into an ordinary topmost window. The wallpaper
	// is drawn from the image file, then each frame puts the sprites on top.
	if o.wall == nil {
		o.captureWall()
		o.begin()
	}
	o.composite()
	hdc, _, _ := procGetDC.Call(o.hwnd)
	if hdc != 0 {
		procBitBlt.Call(hdc, 0, 0, uintptr(o.W), uintptr(o.H), o.viewDC, 0, 0, 0x00CC0020)
		procReleaseDC.Call(o.hwnd, hdc)
	}
	if !o.visible {
		o.visible = true
		// ShowWindow on this thread deadlocks: it sends a message back to us
		// while we are not pumping. A helper thread sends it, and the next
		// frames pump the queue.
		go showWindow(o.hwnd, 8) // SW_SHOWNA
	}
}

func (o *overlay) captureWall() {
	o.wall = make([]byte, o.W*o.H*4)
	// Default desktop blue, used when the wallpaper file cannot be read.
	for i := 0; i+3 < len(o.wall); i += 4 {
		o.wall[i], o.wall[i+1], o.wall[i+2], o.wall[i+3] = 165, 110, 40, 255
	}
	path := wallpaperFile()
	if path == "" {
		logf("没有壁纸文件，使用纯色背景")
		return
	}
	p := utf16Ptr(path)
	var img uintptr
	st, _, _ := procGdipLoadImageFromFile.Call(uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&img)))
	runtime.KeepAlive(p)
	if st != 0 || img == 0 {
		logf("壁纸打不开 %s (%d)", path, st)
		return
	}
	procGdipDrawImageRectI.Call(o.gfx, img, 0, 0, uintptr(o.W), uintptr(o.H))
	procGdipDisposeImage.Call(img)
	o.flush()
	raw := unsafe.Slice((*byte)(unsafe.Pointer(o.bits)), len(o.wall))
	copy(o.wall, raw)
	logf("壁纸 %s", path)
}

func wallpaperFile() string {
	buf := make([]uint16, 520)
	procSystemParametersInfoW.Call(0x0073, uintptr(len(buf)), uintptr(unsafe.Pointer(&buf[0])), 0)
	if p := syscall.UTF16ToString(buf); p != "" {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p
		}
	}
	fallback := filepath.Join(os.Getenv("APPDATA"), `Microsoft\Windows\Themes\TranscodedWallpaper`)
	if st, err := os.Stat(fallback); err == nil && !st.IsDir() {
		return fallback
	}
	return ""
}

func (o *overlay) composite() {
	if o.viewBits == 0 || len(o.wall) < o.W*o.H*4 {
		return
	}
	src := unsafe.Slice((*byte)(unsafe.Pointer(o.bits)), o.W*o.H*4)
	dst := unsafe.Slice((*byte)(unsafe.Pointer(o.viewBits)), o.W*o.H*4)
	n := o.W * o.H * 4
	if len(src) < n || len(o.wall) < n || len(dst) < n {
		return
	}
	for i := 0; i < n; i += 4 {
		a := uint32(src[i+3])
		if a == 0 {
			dst[i] = o.wall[i]
			dst[i+1] = o.wall[i+1]
			dst[i+2] = o.wall[i+2]
			dst[i+3] = 255
			continue
		}
		inv := 255 - a
		dst[i] = byte(uint32(src[i]) + uint32(o.wall[i])*inv/255)
		dst[i+1] = byte(uint32(src[i+1]) + uint32(o.wall[i+1])*inv/255)
		dst[i+2] = byte(uint32(src[i+2]) + uint32(o.wall[i+2])*inv/255)
		dst[i+3] = 255
	}
}

func (o *overlay) sx(x float64) float32 { return float32(x - float64(o.OriginX)) }
func (o *overlay) sy(y float64) float32 { return float32(y - float64(o.OriginY)) }

func (o *overlay) fillEllipse(brush uintptr, x, y, w, h float32) {
	procGdipFillEllipse.Call(o.gfx, brush, f32(x), f32(y), f32(w), f32(h))
}

func (o *overlay) fillEllipseColor(color uint32, x, y, w, h float32) {
	b := solidBrush(color)
	if b == 0 {
		return
	}
	o.fillEllipse(b, x, y, w, h)
	procGdipDeleteBrush.Call(b)
}

func (o *overlay) fillRectColor(color uint32, x, y, w, h float32) {
	b := solidBrush(color)
	if b == 0 {
		return
	}
	procGdipFillRectangle.Call(o.gfx, b, f32(x), f32(y), f32(w), f32(h))
	procGdipDeleteBrush.Call(b)
}

func (o *overlay) strokeEllipse(color uint32, width, x, y, w, h float32) {
	var pen uintptr
	st, _, _ := procGdipCreatePen1.Call(uintptr(color), f32(width), 2, uintptr(unsafe.Pointer(&pen)))
	if st != 0 || pen == 0 {
		return
	}
	procGdipDrawEllipse.Call(o.gfx, pen, f32(x), f32(y), f32(w), f32(h))
	procGdipDeletePen.Call(pen)
}

func (img *iconImage) upload() uintptr {
	if img == nil || img.Width <= 0 || len(img.Pixels) < img.Width*img.Height*4 {
		return 0
	}
	if img.pinSet {
		return img.bmp
	}
	img.pin.Pin(&img.Pixels[0])
	img.pinSet = true
	var bmp uintptr
	stride := img.Width * 4
	st, _, _ := procGdipCreateBitmapFromScan0.Call(
		uintptr(img.Width), uintptr(img.Height), uintptr(stride),
		pixelFormat32bppPARGB,
		uintptr(unsafe.Pointer(&img.Pixels[0])),
		uintptr(unsafe.Pointer(&bmp)),
	)
	if st != 0 {
		img.pin.Unpin()
		img.pinSet = false
		return 0
	}
	img.bmp = bmp
	return bmp
}

func (img *iconImage) release() {
	if img == nil {
		return
	}
	if img.bmp != 0 {
		procGdipDisposeImage.Call(img.bmp)
		img.bmp = 0
	}
	if img.pinSet {
		img.pin.Unpin()
		img.pinSet = false
	}
}

func (o *overlay) drawIcon(img *iconImage, cx, cy, size, scale, rot float64) {
	if img == nil || img.upload() == 0 || scale <= 0.02 {
		return
	}
	dw := float32(size * scale)
	dh := dw
	procGdipResetWorldTransform.Call(o.gfx)
	procGdipTranslateWorldTransform.Call(o.gfx, f32(o.sx(cx)), f32(o.sy(cy)), 0)
	if rot != 0 {
		procGdipRotateWorldTransform.Call(o.gfx, f32(float32(rot*180/math.Pi)), 0)
	}
	procGdipDrawImageRectRectI.Call(
		o.gfx, img.bmp,
		i32(int32(-dw/2)), i32(int32(-dh/2)), i32(int32(dw)), i32(int32(dh)),
		0, 0, uintptr(img.Width), uintptr(img.Height),
		2, 0, 0, 0,
	)
	procGdipResetWorldTransform.Call(o.gfx)
}

func (o *overlay) ensureText() bool {
	if o.textDC != 0 {
		return o.textFont != 0
	}
	const tw, th = 520, 64
	hdc, _, _ := procGetDC.Call(0)
	if hdc == 0 {
		return false
	}
	defer procReleaseDC.Call(0, hdc)
	mem, _, _ := procCreateCompatibleDC.Call(hdc)
	if mem == 0 {
		return false
	}
	var bmi bitmapInfo
	bmi.Header.Size = 40
	bmi.Header.Width = tw
	bmi.Header.Height = -th
	bmi.Header.Planes = 1
	bmi.Header.BitCount = 32
	var bits uintptr
	dib, _, _ := procCreateDIBSection.Call(mem, uintptr(unsafe.Pointer(&bmi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if dib == 0 || bits == 0 {
		procDeleteDC.Call(mem)
		return false
	}
	procSelectObject.Call(mem, dib)
	name := utf16Ptr("Microsoft YaHei")
	height := int32(-16)
	font, _, _ := procCreateFontW.Call(
		uintptr(height),
		0, 0, 0,
		400,
		0, 0, 0,
		1, // DEFAULT_CHARSET, so both Chinese and Latin resolve
		0, 0,
		4, // ANTIALIASED_QUALITY
		0,
		uintptr(unsafe.Pointer(name)),
	)
	runtime.KeepAlive(name)
	if font == 0 {
		procDeleteObject.Call(dib)
		procDeleteDC.Call(mem)
		return false
	}
	procSelectObject.Call(mem, font)
	procSetBkMode.Call(mem, 1)
	procSetTextColor.Call(mem, 0x00FFFFFF)
	o.textDC = mem
	o.textDIB = dib
	o.textBits = bits
	o.textFont = font
	o.textW = tw
	o.textH = th
	return true
}

func (o *overlay) drawLabel(text string, x, y, w, h float64) {
	if text == "" || w < 4 || h < 4 || !o.ensureText() {
		return
	}
	u, err := syscall.UTF16FromString(text)
	if err != nil || len(u) < 2 {
		return
	}
	tw := int(w)
	th := int(h)
	if tw > o.textW {
		tw = o.textW
	}
	if th > o.textH {
		th = o.textH
	}
	raw := unsafe.Slice((*byte)(unsafe.Pointer(o.textBits)), o.textW*o.textH*4)
	for i := range raw {
		raw[i] = 0
	}
	rc := rect{Right: int32(tw), Bottom: int32(th)}
	procDrawTextW.Call(
		o.textDC,
		uintptr(unsafe.Pointer(&u[0])),
		uintptr(len(u)-1),
		uintptr(unsafe.Pointer(&rc)),
		0x0001|0x0004|0x0020|0x0800, // center, vcenter, single line, no prefix
	)
	runtime.KeepAlive(u)
	ox := int(o.sx(x))
	oy := int(o.sy(y))
	for row := 0; row < th; row++ {
		for col := 0; col < tw; col++ {
			i := (row*o.textW + col) * 4
			cov := raw[i]
			if raw[i+1] > cov {
				cov = raw[i+1]
			}
			if raw[i+2] > cov {
				cov = raw[i+2]
			}
			if cov == 0 {
				continue
			}
			o.blend(ox+col+1, oy+row+1, 0, 0, 0, cov*3/4)
			o.blend(ox+col, oy+row, 255, 255, 255, cov)
		}
	}
}

func (o *overlay) drawPac(cx, cy, radius float64, dir, mouth float64) {
	r := float32(radius)
	px := o.sx(cx)
	py := o.sy(cy)
	procGdipResetWorldTransform.Call(o.gfx)

	// Contact shadow. Black stays black through GDI+; colored translucency does not.
	o.fillEllipseColor(0x33000000, px-r*0.42, py+r*0.60, r*0.96, r*0.24)

	open := float32(mouth)
	if open < 8 {
		open = 8
	}
	if open > 76 {
		open = 76
	}
	// FillPie leaves the undrawn wedge centered on start-open/2, so the
	// start sits half a bite past the facing direction.
	start := float32(dir*180/math.Pi) + open/2
	sweep := 360 - open

	o.fillPieColor(0xFF3A2616, px-r, py-r, r*2, r*2, start, sweep)
	inset := float32(math.Max(3.6, float64(r)*0.055))
	o.fillPieBall(
		px, py, r-inset, start, sweep,
		0xFFFFF8DC, 0xFFE07000,
	)

	// Light stays at the upper left of the screen, and steps aside if the mouth is there.
	hx, hy := dodgeSpot(px, py, r, dir, open, -0.32, -0.36)
	o.fillEllipseColor(0xFFFFF8E2, hx-r*0.10, hy-r*0.06, r*0.20, r*0.12)
	o.fillEllipseColor(0xFFFFFFFF, hx-r*0.015, hy-r*0.03, r*0.05, r*0.038)

	bx, by := dodgeSpot(px, py, r, dir, open, 0.06, 0.40)
	o.fillEllipseColor(0xFFFF97A8, bx-r*0.085, by-r*0.05, r*0.17, r*0.10)

	ex, ey := pacEye(px, py, r, dir, open)
	eyeR := r * 0.19
	o.fillEllipseColor(0xFF3A2616, ex-eyeR*1.14, ey-eyeR*1.14, eyeR*2.28, eyeR*2.28)
	o.fillEllipse(o.white, ex-eyeR, ey-eyeR, eyeR*2, eyeR*2)
	pupil := eyeR * 0.48
	gx := ex + float32(math.Cos(dir))*eyeR*0.30
	gy := ey + float32(math.Sin(dir))*eyeR*0.24
	o.fillEllipse(o.ink, gx-pupil, gy-pupil, pupil*2, pupil*2)
	o.fillEllipse(o.white, gx-pupil*0.62, gy-pupil*0.88, pupil*0.42, pupil*0.42)
	o.fillEllipse(o.white, gx+pupil*0.28, gy+pupil*0.42, pupil*0.18, pupil*0.18)
}

// pacEye keeps the eye on the upper part of the face, and slides it off
// the mouth wedge when the character is eating upward.
func pacEye(px, py, r float32, dir float64, open float32) (float32, float32) {
	ex := float64(px) - math.Cos(dir)*float64(r)*0.08
	ey := float64(py) - float64(r)*0.28
	if spotInMouth(ex-float64(px), ey-float64(py), dir, open) {
		side := 1.0
		if math.Cos(dir) < 0 {
			side = -1
		}
		ex = float64(px) + side*float64(r)*0.26
		ey = float64(py) + float64(r)*0.10
	}
	return float32(ex), float32(ey)
}

// dodgeSpot picks a point on the body near the preferred offset. If that
// point falls inside the open mouth, it swings out to the nearest edge.
func dodgeSpot(px, py, r float32, dir float64, open float32, lx, ly float64) (float32, float32) {
	ang := math.Atan2(ly, lx)
	if spotInMouth(lx, ly, dir, open) {
		half := float64(open)*math.Pi/180/2 + 0.42
		d := ang - dir
		for d > math.Pi {
			d -= 2 * math.Pi
		}
		for d < -math.Pi {
			d += 2 * math.Pi
		}
		if d >= 0 {
			ang = dir + half
		} else {
			ang = dir - half
		}
	}
	dist := math.Hypot(lx, ly)
	if dist > 0.46 {
		dist = 0.46
	}
	return px + r*float32(math.Cos(ang)*dist), py + r*float32(math.Sin(ang)*dist)
}

func spotInMouth(dx, dy, dir float64, open float32) bool {
	ang := math.Atan2(dy, dx)
	d := ang - dir
	for d > math.Pi {
		d -= 2 * math.Pi
	}
	for d < -math.Pi {
		d += 2 * math.Pi
	}
	half := float64(open)*math.Pi/180/2 + 0.28
	return math.Abs(d) < half
}

func (o *overlay) fillPieColor(color uint32, x, y, w, h, start, sweep float32) {
	b := solidBrush(color)
	if b == 0 {
		return
	}
	o.fillPie(b, x, y, w, h, start, sweep)
	procGdipDeleteBrush.Call(b)
}

// fillPieBall shades the body from a bright top to a gold base. A path
// gradient left bright speckles, so this is a smooth vertical blend.
func (o *overlay) fillPieBall(cx, cy, radius, start, sweep float32, center, edge uint32) {
	o.fillPieLinear(cx-radius, cy-radius, radius*2, radius*2, start, sweep, cx, cy-radius, cx, cy+radius, center, edge)
}

func (o *overlay) fillPieLinear(x, y, w, h, start, sweep, x1, y1, x2, y2 float32, top, bot uint32) {
	p1 := [2]float32{x1, y1}
	p2 := [2]float32{x2, y2}
	var b uintptr
	st, _, _ := procGdipCreateLineBrush.Call(
		uintptr(unsafe.Pointer(&p1[0])),
		uintptr(unsafe.Pointer(&p2[0])),
		uintptr(top),
		uintptr(bot),
		0, // tile; clamp is rejected for a line brush
		uintptr(unsafe.Pointer(&b)),
	)
	if st != 0 || b == 0 {
		o.fillPieColor(top, x, y, w, h, start, sweep)
		return
	}
	procGdipSetLineGammaCorrection.Call(b, 1)
	o.fillPie(b, x, y, w, h, start, sweep)
	procGdipDeleteBrush.Call(b)
	runtime.KeepAlive(&p1)
	runtime.KeepAlive(&p2)
}

func (o *overlay) fillPie(brush uintptr, x, y, w, h, start, sweep float32) {
	procGdipFillPie.Call(o.gfx, brush, f32(x), f32(y), f32(w), f32(h), f32(start), f32(sweep))
}

func (o *overlay) blend(x, y int, r, g, b, a byte) {
	if a == 0 || x < 0 || y < 0 || x >= o.W || y >= o.H {
		return
	}
	dst := unsafe.Slice((*byte)(unsafe.Pointer(o.bits)), o.W*o.H*4)
	i := (y*o.W + x) * 4
	inv := uint32(255 - a)
	sr := uint32(r) * uint32(a) / 255
	sg := uint32(g) * uint32(a) / 255
	sb := uint32(b) * uint32(a) / 255
	dst[i] = byte(sb + uint32(dst[i])*inv/255)
	dst[i+1] = byte(sg + uint32(dst[i+1])*inv/255)
	dst[i+2] = byte(sr + uint32(dst[i+2])*inv/255)
	da := uint32(a) + uint32(dst[i+3])*inv/255
	if da > 255 {
		da = 255
	}
	dst[i+3] = byte(da)
}

func (o *overlay) softDisc(sx, sy, radius float64, r, g, b, a byte) {
	if radius < 0.4 || a == 0 {
		return
	}
	cx := int(math.Round(float64(o.sx(sx))))
	cy := int(math.Round(float64(o.sy(sy))))
	rad := int(radius + 1)
	for y := -rad; y <= rad; y++ {
		for x := -rad; x <= rad; x++ {
			d := math.Hypot(float64(x), float64(y))
			if d > radius {
				continue
			}
			edge := 1.0
			if d > radius-1.2 {
				edge = (radius - d) / 1.2
				if edge < 0 {
					edge = 0
				}
			}
			o.blend(cx+x, cy+y, r, g, b, byte(float64(a)*edge))
		}
	}
}

func (o *overlay) softBox(sx, sy, size float64, r, g, b, a byte) {
	if size < 0.5 || a == 0 {
		return
	}
	cx := int(math.Round(float64(o.sx(sx))))
	cy := int(math.Round(float64(o.sy(sy))))
	h := int(size / 2)
	if h < 1 {
		h = 1
	}
	for y := -h; y <= h; y++ {
		for x := -h; x <= h; x++ {
			o.blend(cx+x, cy+y, r, g, b, a)
		}
	}
}

func (o *overlay) softRing(sx, sy, radius, width float64, r, g, b, a byte) {
	if radius < 1 || width < 0.5 || a == 0 {
		return
	}
	cx := int(math.Round(float64(o.sx(sx))))
	cy := int(math.Round(float64(o.sy(sy))))
	outer := radius + width/2
	inner := radius - width/2
	rad := int(outer + 1)
	for y := -rad; y <= rad; y++ {
		for x := -rad; x <= rad; x++ {
			d := math.Hypot(float64(x), float64(y))
			if d < inner || d > outer {
				continue
			}
			edge := 1.0
			if d > outer-1.2 {
				edge = (outer - d) / 1.2
			} else if d < inner+1.2 {
				edge = (d - inner) / 1.2
			}
			if edge < 0 {
				edge = 0
			}
			o.blend(cx+x, cy+y, r, g, b, byte(float64(a)*edge))
		}
	}
}

func (o *overlay) savePNG(path string) error {
	// NRGBA is straight alpha. image.RGBA is premultiplied, and the PNG
	// encoder would divide the channels by alpha a second time.
	img := image.NewNRGBA(image.Rect(0, 0, o.W, o.H))
	bits := o.bits
	if o.wall != nil && o.viewBits != 0 {
		bits = o.viewBits
	}
	raw := unsafe.Slice((*byte)(unsafe.Pointer(bits)), o.W*o.H*4)
	for i := 0; i+3 < len(raw) && i+3 < len(img.Pix); i += 4 {
		b := uint32(raw[i])
		g := uint32(raw[i+1])
		r := uint32(raw[i+2])
		a := uint32(raw[i+3])
		if a > 0 && a < 255 {
			r = r * 255 / a
			g = g * 255 / a
			b = b * 255 / a
			if r > 255 {
				r = 255
			}
			if g > 255 {
				g = 255
			}
			if b > 255 {
				b = 255
			}
		}
		img.Pix[i] = byte(r)
		img.Pix[i+1] = byte(g)
		img.Pix[i+2] = byte(b)
		img.Pix[i+3] = byte(a)
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func (o *overlay) pump() bool {
	var m msg
	for {
		r, _, _ := procPeekMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0, pmRemove)
		if r == 0 {
			break
		}
		if m.Message == wmQuit {
			return false
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
	return true
}

func escDown() bool {
	st, _, _ := procGetAsyncKeyState.Call(vkEscape)
	return st&0x8000 != 0
}
