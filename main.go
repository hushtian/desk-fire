package main

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"runtime"
	"time"
	"unsafe"
)

func main() {
	enableDPIAwareness()
	resetLog()
	hr, _, _ := procCoInitializeEx.Call(0, coinitApartment)
	logf("COM init 0x%08x", uint32(hr))
	defer procCoUninitialize.Call()
	cmd := ""
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}
	var err error
	switch cmd {
	case "--restore":
		err = restoreOnly()
	case "--dump":
		err = dumpDesktop()
	case "--icons":
		err = dumpIcons()
	case "--grid":
		err = gridIcons()
	case "--portrait":
		err = runPortrait()
	default:
		err = runShow()
	}
	if err != nil {
		logf("失败: %v", err)
		messageBox("桌面吃豆人", err.Error(), mbOK|mbIconError)
		os.Exit(1)
	}
}

func runPortrait() error {
	ov, err := newOverlay()
	if err != nil {
		return err
	}
	defer ov.close()
	ov.begin()
	ov.fillRectColor(0xFF1F5F99, 0, 0, float32(ov.W), float32(ov.H)/2)
	ov.fillRectColor(0xFFE8EEF4, 0, float32(ov.H)/2, float32(ov.W), float32(ov.H)/2)
	r := 118.0
	yTop := float64(ov.OriginY) + float64(ov.H)*0.27
	yBot := float64(ov.OriginY) + float64(ov.H)*0.73
	xs := []float64{0.18, 0.50, 0.82}
	dirs := []float64{0, 0.9, -1.35}
	mouths := []float64{22, 64, 40}
	for i := 0; i < 3; i++ {
		x := float64(ov.OriginX) + float64(ov.W)*xs[i]
		ov.drawPac(x, yTop, r, dirs[i], mouths[i])
		ov.drawPac(x, yBot, r, dirs[i], mouths[i])
	}
	ov.flush()
	path := os.TempDir() + `\desk-fire-portrait.png`
	logf("portrait %s", path)
	return ov.savePNG(path)
}

func dumpIcons() error {
	view, err := openDesktop()
	if err != nil {
		return err
	}
	defer view.Close()
	if err := attachIcons(view.Icons, 128); err != nil {
		logf("attach: %v", err)
	}
	for _, ic := range view.Icons {
		if ic.Image == nil {
			logf("NO IMG %s", ic.Name)
			continue
		}
		path := os.TempDir() + "\\desk-icon-" + fmt.Sprint(ic.Index) + ".png"
		if err := saveIconPNG(ic.Image, path); err != nil {
			return err
		}
		logf("IMG %s %dx%d -> %s", ic.Name, ic.Image.Width, ic.Image.Height, path)
	}
	return nil
}

func saveIconPNG(img *iconImage, path string) error {
	rgba := image.NewRGBA(image.Rect(0, 0, img.Width, img.Height))
	for i := 0; i+3 < len(img.Pixels) && i+3 < len(rgba.Pix); i += 4 {
		b := uint32(img.Pixels[i])
		g := uint32(img.Pixels[i+1])
		r := uint32(img.Pixels[i+2])
		a := uint32(img.Pixels[i+3])
		if a > 0 && a < 255 {
			r = r * 255 / a
			g = g * 255 / a
			b = b * 255 / a
		}
		rgba.Pix[i] = byte(min(r, 255))
		rgba.Pix[i+1] = byte(min(g, 255))
		rgba.Pix[i+2] = byte(min(b, 255))
		rgba.Pix[i+3] = byte(a)
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, rgba)
}

func dumpDesktop() error {
	view, err := openDesktop()
	if err != nil {
		return err
	}
	defer view.Close()
	fmt.Printf("count=%d snap=%v\n", len(view.Icons), view.extendedStyle()&lvsExSnapToGrid != 0)
	for _, ic := range view.Icons {
		fmt.Printf("[%d] %q pos=(%d,%d)\n", ic.Index, ic.Name, ic.Position.X, ic.Position.Y)
	}
	return nil
}

func restoreOnly() error {
	view, err := openDesktop()
	if err != nil {
		return err
	}
	defer view.Close()
	s, ok := readLayout()
	if !ok || len(s.Items) == 0 {
		return errf("没有可还原的桌面布局")
	}
	view.applyLayout(s)
	s.Dirty = false
	if err := writeLayout(s); err != nil {
		return err
	}
	logf("已还原 %d 个图标", len(s.Items))
	return nil
}

func recoverDirty(view *desktopView) {
	s, ok := readLayout()
	if !ok || !s.Dirty || len(s.Items) == 0 {
		return
	}
	logf("发现未完成的动画，先还原图标")
	view.applyLayout(s)
	s.Dirty = false
	writeLayout(s)
	fresh, err := view.snapshot()
	if err == nil {
		view.Icons = fresh
	}
}

func runShow() error {
	defer func() {
		if r := recover(); r != nil {
			logf("panic: %v", r)
		}
	}()
	logf("开始")
	view, err := openDesktop()
	if err != nil {
		return err
	}
	defer view.Close()
	recoverDirty(view)
	// Read icon pictures before the shell refresh. A refresh makes
	// ExtractIconEx fail for some shortcuts for the rest of the process.
	if err := attachIcons(view.Icons, 256); err != nil {
		logf("读取图标图像: %v", err)
	}
	kept := append([]desktopIcon(nil), view.Icons...)
	refreshDesktop(view)
	copyIconImages(view.Icons, kept)
	logf("桌面图标 %d 个", len(view.Icons))
	for _, ic := range view.Icons {
		logf("  - %s (%d,%d)", ic.Name, ic.Position.X, ic.Position.Y)
	}
	if len(view.Icons) == 0 {
		return errf("桌面上没有可以吃掉的图标")
	}
	logf("图标图像已读取")
	for i := range view.Icons {
		if view.Icons[i].Image == nil {
			logf("图标 %q 没有图像，使用色块", view.Icons[i].Name)
		}
	}

	saved := captureLayout(view)
	if err := writeLayout(saved); err != nil {
		return err
	}

	logf("切换到桌面，图标 %d 个", len(view.Icons))
	showDesktop()
	time.Sleep(450 * time.Millisecond)

	actors := prepareActors(view)
	planTargetsOn(view, actors)

	ov, err := newOverlay()
	if err != nil {
		saved.Dirty = false
		writeLayout(saved)
		return err
	}
	defer func() {
		for _, a := range actors {
			if a.src.Image != nil {
				a.src.Image.release()
			}
		}
		ov.close()
	}()

	showWindow(view.List, swHide)
	time.Sleep(80 * time.Millisecond)
	ov.captureWall()
	shown := false
	showAgain := func() {
		if shown {
			return
		}
		shown = true
		showWindow(view.List, swShow)
		view.redraw()
	}
	defer showAgain()

	finished := false
	defer func() {
		if finished {
			saved.Dirty = false
			writeLayout(saved)
			return
		}
		logf("动画未完成，还原原来的位置")
		fresh, err := view.snapshot()
		if err == nil {
			view.Icons = fresh
		}
		view.applyLayout(saved)
		saved.Dirty = false
		writeLayout(saved)
		shown = true
	}()

	view.lockTargets(actors)
	sh := buildShow(ov, view, actors)
	sh.loop()
	if sh.cancel || !sh.done {
		return nil
	}
	// Positions set while the listview is hidden are discarded when it is
	// shown again. Put them back once the icons are visible.
	showAgain()
	time.Sleep(120 * time.Millisecond)
	view.lockTargets(actors)
	finished = true
	if fresh, err := view.snapshot(); err == nil {
		for _, ic := range fresh {
			logf("落点 %s (%d,%d)", ic.Name, ic.Position.X, ic.Position.Y)
		}
	}
	logf("吃完并打乱完成")
	return nil
}

// gridIcons is a local helper used to line icons up before a recording.
func refreshDesktop(view *desktopView) {
	for _, dir := range []string{
		os.Getenv("USERPROFILE") + `\Desktop`,
		`C:\Users\Public\Desktop`,
	} {
		p := utf16Ptr(dir)
		procSHChangeNotify.Call(0x00001000, 0x0005|0x1000, uintptr(unsafe.Pointer(p)), 0)
		runtime.KeepAlive(p)
	}
	time.Sleep(450 * time.Millisecond)
	sendMessageTimeout(view.List, 0x0100, 0x74, 0)
	time.Sleep(250 * time.Millisecond)
	if icons, err := view.snapshot(); err == nil && len(icons) > 0 {
		view.Icons = icons
	}
}

func gridIcons() error {
	view, err := openDesktop()
	if err != nil {
		return err
	}
	defer view.Close()
	refreshDesktop(view)
	showWindow(view.List, swShow)
	view.setAutoArrange(false)
	view.setSnapToGrid(false)
	setPersistedSnap(false)
	originX, originY := int32(36), int32(20)
	colW, rowH := int32(230), int32(140)
	cols := 4
	for i, ic := range view.Icons {
		x := originX + int32(i%cols)*colW
		y := originY + int32(i/cols)*rowH
		view.setItemPos(ic.Index, point{X: x, Y: y})
	}
	view.redraw()
	time.Sleep(200 * time.Millisecond)
	return nil
}
