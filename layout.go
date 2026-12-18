package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"unsafe"
)

type savedItem struct {
	Name  string `json:"name"`
	Index int    `json:"index"`
	X     int32  `json:"x"`
	Y     int32  `json:"y"`
}

type savedLayout struct {
	Dirty    bool        `json:"dirty"`
	Style    uint64      `json:"style"`
	ExtStyle uint64      `json:"extStyle"`
	FFlags   uint32      `json:"fflags"`
	HasFlags bool        `json:"hasFlags"`
	Items    []savedItem `json:"items"`
}

func layoutFile() string {
	root := os.Getenv("APPDATA")
	if root == "" {
		root = os.TempDir()
	}
	dir := filepath.Join(root, "DeskFire")
	os.MkdirAll(dir, 0755)
	return filepath.Join(dir, "layout.json")
}

func readLayout() (savedLayout, bool) {
	var s savedLayout
	b, err := os.ReadFile(layoutFile())
	if err != nil {
		return s, false
	}
	if json.Unmarshal(b, &s) != nil {
		return savedLayout{}, false
	}
	return s, true
}

func writeLayout(s savedLayout) error {
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(layoutFile(), b, 0644)
}

func captureLayout(view *desktopView) savedLayout {
	flags, ok := readFFlags()
	s := savedLayout{
		Dirty:    true,
		Style:    uint64(view.Style),
		ExtStyle: uint64(view.extendedStyle()),
		FFlags:   flags,
		HasFlags: ok,
	}
	for _, ic := range view.Icons {
		s.Items = append(s.Items, savedItem{
			Name: ic.Name, Index: ic.Index, X: ic.Position.X, Y: ic.Position.Y,
		})
	}
	return s
}

func (view *desktopView) applyLayout(s savedLayout) {
	view.setSnapToGrid(false)
	view.setAutoArrange(false)
	for _, it := range s.Items {
		idx := it.Index
		if idx < 0 || idx >= view.count() || view.itemText(idx) != it.Name {
			idx = -1
			n := view.count()
			for i := 0; i < n; i++ {
				if view.itemText(i) == it.Name {
					idx = i
					break
				}
			}
		}
		if idx >= 0 {
			view.setItemPos(idx, point{X: it.X, Y: it.Y})
		}
	}
	if s.ExtStyle&uint64(lvsExSnapToGrid) != 0 {
		view.setSnapToGrid(true)
	}
	setWindowStyle(view.List, uintptr(s.Style))
	if s.HasFlags {
		writeFFlags(s.FFlags)
	}
	showWindow(view.List, swShow)
	view.redraw()
}

func (view *desktopView) redraw() {
	const flags = 0x0001 | 0x0004 | 0x0080 | 0x0100
	procRedrawWindow.Call(view.List, 0, 0, flags)
	procInvalidateRect.Call(view.List, 0, 1)
}

func desktopIconSize() int {
	v, ok := readDWORD(`Software\Microsoft\Windows\Shell\Bags\1\Desktop`, "IconSize")
	if !ok || v < 16 || v > 256 {
		return 48
	}
	return int(v)
}

func readFFlags() (uint32, bool) {
	return readDWORD(`Software\Microsoft\Windows\Shell\Bags\1\Desktop`, "FFlags")
}

func writeFFlags(v uint32) bool {
	return writeDWORD(`Software\Microsoft\Windows\Shell\Bags\1\Desktop`, "FFlags", v)
}

func setPersistedSnap(on bool) {
	v, ok := readFFlags()
	if !ok {
		return
	}
	if on {
		v |= 4
	} else {
		v &^= 4
	}
	if !writeDWORD(`Software\Microsoft\Windows\Shell\Bags\1\Desktop`, "FFlags", v) {
		logf("未能写入对齐到网格的设置")
	}
}

const (
	hkeyCurrentUser = 0x80000001
	regDword        = 4
)

func readDWORD(subkey, name string) (uint32, bool) {
	key, ok := openKey(subkey, 0x20019) // KEY_READ
	if !ok {
		return 0, false
	}
	defer procRegCloseKey.Call(key)
	n := utf16Ptr(name)
	var typ, sz uint32
	var val uint32
	sz = 4
	r, _, _ := procRegQueryValueExW.Call(
		key,
		uintptr(unsafe.Pointer(n)),
		0,
		uintptr(unsafe.Pointer(&typ)),
		uintptr(unsafe.Pointer(&val)),
		uintptr(unsafe.Pointer(&sz)),
	)
	runtime.KeepAlive(n)
	if r != 0 || typ != regDword {
		return 0, false
	}
	return val, true
}

func writeDWORD(subkey, name string, val uint32) bool {
	key, ok := openKey(subkey, 0x2001B) // KEY_READ | KEY_SET_VALUE
	if !ok {
		return false
	}
	defer procRegCloseKey.Call(key)
	n := utf16Ptr(name)
	r, _, _ := procRegSetValueExW.Call(
		key,
		uintptr(unsafe.Pointer(n)),
		0,
		regDword,
		uintptr(unsafe.Pointer(&val)),
		4,
	)
	runtime.KeepAlive(n)
	runtime.KeepAlive(val)
	return r == 0
}

func openKey(subkey string, access uintptr) (uintptr, bool) {
	p := utf16Ptr(subkey)
	var key uintptr
	r, _, _ := procRegOpenKeyExW.Call(hkeyCurrentUser, uintptr(unsafe.Pointer(p)), 0, access, uintptr(unsafe.Pointer(&key)))
	runtime.KeepAlive(p)
	return key, r == 0 && key != 0
}
