package main

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"
)

// attachIcons fills each desktop icon with a high-resolution shell glyph.
func attachIcons(icons []desktopIcon, px int) error {
	images := loadFileIcons(px)
	if img := stockIcon(siidRecycler, px); img != nil {
		images["Recycle Bin"] = img
		images["回收站"] = img
	}
	for i := range icons {
		if img, ok := images[icons[i].Name]; ok {
			icons[i].Image = img
			continue
		}
		for name, img := range images {
			if strings.EqualFold(name, icons[i].Name) {
				icons[i].Image = img
				break
			}
		}
	}
	return nil
}

func copyIconImages(dst, src []desktopIcon) {
	for i := range dst {
		if dst[i].Image != nil {
			continue
		}
		for j := range src {
			if src[j].Image != nil && strings.EqualFold(dst[i].Name, src[j].Name) {
				dst[i].Image = src[j].Image
				break
			}
		}
	}
}

func shellDisplayName(folder, pidl, flags uintptr) string {
	strret := make([]byte, 272)
	hr := comMethod(folder, 11, pidl, flags, uintptr(unsafe.Pointer(&strret[0])))
	if hrFailed(hr) {
		return ""
	}
	buf := make([]uint16, 512)
	ret, _, _ := procStrRetToBufW.Call(
		uintptr(unsafe.Pointer(&strret[0])),
		pidl,
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(len(buf)),
	)
	if hrFailed(ret) {
		return ""
	}
	return syscall.UTF16ToString(buf)
}

func imageFromItem(folder, pidl uintptr, px int) (*iconImage, error) {
	var item uintptr
	hr, _, _ := procSHCreateItemWithParent.Call(
		0,
		folder,
		pidl,
		uintptr(unsafe.Pointer(&iidIShellItem)),
		uintptr(unsafe.Pointer(&item)),
	)
	if hrFailed(hr) || item == 0 {
		return nil, fmt.Errorf("SHCreateItemWithParent 0x%08x", hr)
	}
	defer comRelease(item)

	factory, qhr := comQueryInterface(item, &iidIShellItemImageFactory)
	if hrFailed(qhr) || factory == 0 {
		return nil, fmt.Errorf("IShellItemImageFactory 0x%08x", qhr)
	}
	defer comRelease(factory)

	var hbmp uintptr
	sizeBits := uintptr(uint32(px)) | uintptr(uint32(px))<<32
	flags := uintptr(siigbfIconOnly | siigbfBiggerSizeOK)
	hr = comMethod(factory, 3, sizeBits, flags, uintptr(unsafe.Pointer(&hbmp)))
	if hrFailed(hr) || hbmp == 0 {
		// Some builds pass SIZE by pointer rather than by value. Try once.
		var sz size
		sz.CX = int32(px)
		sz.CY = int32(px)
		hr = comMethod(factory, 3, uintptr(unsafe.Pointer(&sz)), flags, uintptr(unsafe.Pointer(&hbmp)))
		if hrFailed(hr) || hbmp == 0 {
			return nil, fmt.Errorf("GetImage 0x%08x", hr)
		}
	}
	defer procDeleteObject.Call(hbmp)
	img := hbitmapToImage(hbmp)
	if img == nil {
		return nil, fmt.Errorf("GetDIBits failed")
	}
	return img, nil
}

type winBITMAP struct {
	Type       int32
	Width      int32
	Height     int32
	WidthBytes int32
	Planes     uint16
	BitsPixel  uint16
	Bits       uintptr
}

func hbitmapToImage(hbmp uintptr) *iconImage {
	var bm winBITMAP
	n, _, _ := procGetObjectW.Call(hbmp, unsafe.Sizeof(bm), uintptr(unsafe.Pointer(&bm)))
	if n == 0 || bm.Width <= 0 || bm.Height == 0 {
		return nil
	}
	w := int(bm.Width)
	h := int(bm.Height)
	if h < 0 {
		h = -h
	}
	hdc, _, _ := procGetDC.Call(0)
	if hdc == 0 {
		return nil
	}
	defer procReleaseDC.Call(0, hdc)

	var bmi bitmapInfo
	bmi.Header.Size = 40
	bmi.Header.Width = int32(w)
	bmi.Header.Height = int32(-h) // top-down
	bmi.Header.Planes = 1
	bmi.Header.BitCount = 32
	bmi.Header.Compression = biRGB

	pixels := make([]byte, w*h*4)
	got, _, _ := procGetDIBits.Call(
		hdc,
		hbmp,
		0,
		uintptr(h),
		uintptr(unsafe.Pointer(&pixels[0])),
		uintptr(unsafe.Pointer(&bmi)),
		0,
	)
	if got == 0 {
		return nil
	}
	ensurePremultiplied(pixels)
	return &iconImage{Width: w, Height: h, Pixels: pixels}
}

type shFileInfo struct {
	HIcon         uintptr
	IIcon         int32
	DwAttributes  uint32
	SzDisplayName [260]uint16
	SzTypeName    [80]uint16
}

func loadFileIcons(px int) map[string]*iconImage {
	out := map[string]*iconImage{}
	dirs := []string{
		filepath.Join(os.Getenv("USERPROFILE"), "Desktop"),
		`C:\Users\Public\Desktop`,
	}
	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			name := e.Name()
			if strings.EqualFold(name, "desktop.ini") {
				continue
			}
			low := strings.ToLower(name)
			if strings.HasSuffix(low, ".lnk") || strings.HasSuffix(low, ".url") {
				name = name[:len(name)-4]
			}
			path := filepath.Join(dir, e.Name())
			img := iconFromPath(path, px)
			if img == nil {
				if target := lnkTarget(path); target != "" {
					img = iconFromPath(target, px)
					if img != nil {
						logf("改用目标图标 %s", target)
					}
				}
			}
			if img == nil {
				logf("文件图标失败 %s", path)
				continue
			}
			out[name] = img
		}
	}
	return out
}

func stockIcon(id uint32, px int) *iconImage {
	// SHSTOCKICONINFO: cbSize, pad, hIcon, iSysImageIndex, iIcon, szPath[260]
	buf := make([]byte, 8+8+4+4+260*2)
	binary.LittleEndian.PutUint32(buf[0:], uint32(len(buf)))
	hr, _, _ := procSHGetStockIconInfo.Call(uintptr(id), shgsiIcon, uintptr(unsafe.Pointer(&buf[0])))
	if hrFailed(hr) {
		logf("系统图标 %d: 0x%08x", id, uint32(hr))
		return nil
	}
	hicon := uintptr(binary.LittleEndian.Uint64(buf[8:]))
	if hicon == 0 {
		return nil
	}
	defer procDestroyIcon.Call(hicon)
	return drawIcon(hicon, px)
}

func lnkTarget(path string) string {
	b, err := os.ReadFile(path)
	if err != nil || len(b) < 76 || binary.LittleEndian.Uint32(b[:4]) != 0x4C {
		return ""
	}
	if abs := utf16ExePath(b, path); abs != "" {
		return abs
	}
	lower := strings.ToLower(string(b))
	from := 0
	for {
		rel := strings.Index(lower[from:], ".exe")
		if rel < 0 {
			break
		}
		idx := from + rel
		start := idx
		for start > 0 && b[start-1] >= 32 && b[start-1] < 127 && idx-start < 240 {
			start--
		}
		if t := cleanTarget(path, string(b[start:idx+4])); t != "" {
			return t
		}
		from = idx + 4
		if from >= len(lower) {
			break
		}
	}
	return ""
}

func utf16ExePath(b []byte, base string) string {
	needle := []byte{'.', 0, 'e', 0, 'x', 0, 'e', 0}
	idx := -1
	for i := 0; i+len(needle) <= len(b); i++ {
		ok := true
		for k := range needle {
			if !asciiFold(b[i+k], needle[k]) {
				ok = false
				break
			}
		}
		if ok {
			idx = i
		}
	}
	if idx < 0 {
		return ""
	}
	start := idx
	for start >= 2 {
		lo, hi := b[start-2], b[start-1]
		if hi != 0 || lo < 32 || lo >= 127 {
			break
		}
		start -= 2
		if idx-start > 520 {
			break
		}
	}
	units := make([]uint16, 0, (idx+8-start)/2)
	for i := start; i+1 < idx+8; i += 2 {
		units = append(units, uint16(b[i])|uint16(b[i+1])<<8)
	}
	return cleanTarget(base, string(utf16.Decode(units)))
}

func asciiFold(got, want byte) bool {
	if got == want {
		return true
	}
	if want >= 'a' && want <= 'z' && got == want-32 {
		return true
	}
	return false
}

func cleanTarget(base, rel string) string {
	rel = strings.Trim(rel, "\x00 ")
	if k := strings.LastIndex(rel, `:\`); k >= 1 {
		rel = rel[k-1:]
	}
	if rel == "" {
		return ""
	}
	if len(rel) > 2 && rel[1] == ':' {
		if st, err := os.Stat(rel); err == nil && !st.IsDir() {
			return rel
		}
	}
	if base != "" {
		abs := filepath.Clean(filepath.Join(filepath.Dir(base), rel))
		if st, err := os.Stat(abs); err == nil && !st.IsDir() {
			return abs
		}
	}
	return ""
}

func iconFromPath(path string, px int) *iconImage {
	if path == "" || len(path) < 3 || (path[1] != ':' && path[0] != '\\') {
		logf("跳过路径 %q", path)
		return nil
	}
	target := path
	if strings.HasSuffix(strings.ToLower(path), ".lnk") {
		if t := lnkTarget(path); t != "" {
			target = t
		}
	}
	var last error
	for attempt := 0; attempt < 6; attempt++ {
		if img := extractIcon(target, px); img != nil {
			logf("文件图标 %s %dx%d", target, img.Width, img.Height)
			return img
		}
		img, err := shellIcon(target, px)
		if img != nil {
			logf("文件图标 %s %dx%d", target, img.Width, img.Height)
			return img
		}
		last = err
		time.Sleep(80 * time.Millisecond)
	}
	if last != nil {
		logf("文件图标失败 %s: %v", target, last)
	}
	return nil
}

func extractIcon(path string, px int) *iconImage {
	p := utf16Ptr(path)
	var large uintptr
	n, _, _ := procExtractIconExW.Call(
		uintptr(unsafe.Pointer(p)),
		0,
		uintptr(unsafe.Pointer(&large)),
		0,
		1,
	)
	runtime.KeepAlive(p)
	if n == 0 || large == 0 {
		return nil
	}
	defer procDestroyIcon.Call(large)
	return drawIcon(large, px)
}

func shellIcon(path string, px int) (*iconImage, error) {
	p := utf16Ptr(path)
	var info shFileInfo
	r, _, e := procSHGetFileInfoW.Call(
		uintptr(unsafe.Pointer(p)),
		0,
		uintptr(unsafe.Pointer(&info)),
		unsafe.Sizeof(info),
		shgfiIcon,
	)
	runtime.KeepAlive(p)
	if r == 0 || info.HIcon == 0 {
		if e != nil {
			return nil, e
		}
		return nil, syscall.EINVAL
	}
	defer procDestroyIcon.Call(info.HIcon)
	img := drawIcon(info.HIcon, px)
	if img == nil {
		return nil, syscall.EINVAL
	}
	return img, nil
}

func drawIcon(hicon uintptr, px int) *iconImage {
	if px > 48 {
		px = 48
	}
	if px < 32 {
		px = 32
	}
	black := renderIcon(hicon, px, 0, 0, 0)
	white := renderIcon(hicon, px, 255, 255, 255)
	if black == nil || white == nil {
		return nil
	}
	for i := 0; i+3 < len(black); i += 4 {
		diff := 0
		for c := 0; c < 3; c++ {
			d := int(white[i+c]) - int(black[i+c])
			if d > diff {
				diff = d
			}
		}
		if diff > 255 {
			diff = 255
		}
		black[i+3] = byte(255 - diff)
	}
	ensurePremultiplied(black)
	return &iconImage{Width: px, Height: px, Pixels: black}
}

func renderIcon(hicon uintptr, px int, r, g, b byte) []byte {
	hdc, _, _ := procGetDC.Call(0)
	if hdc == 0 {
		return nil
	}
	defer procReleaseDC.Call(0, hdc)
	mem, _, _ := procCreateCompatibleDC.Call(hdc)
	if mem == 0 {
		return nil
	}
	defer procDeleteDC.Call(mem)
	var bmi bitmapInfo
	bmi.Header.Size = 40
	bmi.Header.Width = int32(px)
	bmi.Header.Height = int32(-px)
	bmi.Header.Planes = 1
	bmi.Header.BitCount = 32
	var bits uintptr
	dib, _, _ := procCreateDIBSection.Call(mem, uintptr(unsafe.Pointer(&bmi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if dib == 0 || bits == 0 {
		return nil
	}
	defer procDeleteObject.Call(dib)
	raw := unsafe.Slice((*byte)(unsafe.Pointer(bits)), px*px*4)
	for i := 0; i+3 < len(raw); i += 4 {
		raw[i], raw[i+1], raw[i+2], raw[i+3] = b, g, r, 255
	}
	old, _, _ := procSelectObject.Call(mem, dib)
	procDrawIconEx.Call(mem, 0, 0, hicon, uintptr(px), uintptr(px), 0, 0, 3)
	procSelectObject.Call(mem, old)
	pixels := make([]byte, len(raw))
	copy(pixels, raw)
	return pixels
}

func ensurePremultiplied(px []byte) {
	straight := false
	for i := 0; i+3 < len(px); i += 4 {
		if px[i+3] < 255 && (px[i] > px[i+3] || px[i+1] > px[i+3] || px[i+2] > px[i+3]) {
			straight = true
			break
		}
	}
	if !straight {
		return
	}
	for i := 0; i+3 < len(px); i += 4 {
		a := uint32(px[i+3])
		px[i] = byte(uint32(px[i]) * a / 255)
		px[i+1] = byte(uint32(px[i+1]) * a / 255)
		px[i+2] = byte(uint32(px[i+2]) * a / 255)
	}
}
