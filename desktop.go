package main

import (
	"encoding/binary"
	"fmt"
	"runtime"
	"syscall"
	"unsafe"
)

// desktopIcon is one icon on the shell desktop.
type desktopIcon struct {
	Index    int
	Name     string
	Position point // list-view client coordinates (what SETITEMPOSITION uses)
	Icon     rect  // screen coordinates of the glyph
	Label    rect  // screen coordinates of the caption
	Bounds   rect  // screen coordinates of the whole cell
	Image    *iconImage
}

type iconImage struct {
	Width  int
	Height int
	Pixels []byte // premultiplied BGRA, top-down
	bmp    uintptr
	pin    runtime.Pinner
	pinSet bool
}

type desktopView struct {
	List    uintptr
	Process uintptr
	Remote  uintptr
	Style   uintptr
	Icons   []desktopIcon
}

func findDesktopListView() uintptr {
	progman := findWindow("Progman", "")
	if progman != 0 {
		if lv := listViewUnder(progman); lv != 0 {
			return lv
		}
		// Ask Progman to spawn the wallpaper WorkerW that hosts the icons.
		sendMessageTimeout(progman, 0x052C, 0, 0)
	}

	var found uintptr
	cb := syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
		def := findWindowEx(hwnd, 0, "SHELLDLL_DefView", "")
		if def == 0 {
			return 1
		}
		lv := findWindowEx(def, 0, "SysListView32", "FolderView")
		if lv == 0 {
			lv = findWindowEx(def, 0, "SysListView32", "")
		}
		if lv != 0 {
			found = lv
			return 0
		}
		return 1
	})
	procEnumWindows.Call(cb, 0)
	return found
}

func listViewUnder(parent uintptr) uintptr {
	def := findWindowEx(parent, 0, "SHELLDLL_DefView", "")
	if def == 0 {
		return 0
	}
	lv := findWindowEx(def, 0, "SysListView32", "FolderView")
	if lv == 0 {
		lv = findWindowEx(def, 0, "SysListView32", "")
	}
	return lv
}

func openDesktop() (*desktopView, error) {
	lv := findDesktopListView()
	if lv == 0 {
		return nil, fmt.Errorf("找不到桌面图标窗口")
	}
	pid := getWindowThreadProcessID(lv)
	access := uintptr(processVMOperation | processVMRead | processVMWrite | processQueryInfo)
	proc, _, err := procOpenProcess.Call(access, 0, uintptr(pid))
	if proc == 0 {
		return nil, fmt.Errorf("无法读取资源管理器进程: %v", err)
	}
	const remoteSize = 8192
	remote, _, err := procVirtualAllocEx.Call(proc, 0, remoteSize, memCommit|memReserve, pageRW)
	if remote == 0 {
		procCloseHandle.Call(proc)
		return nil, fmt.Errorf("无法在资源管理器中分配内存: %v", err)
	}
	view := &desktopView{
		List:    lv,
		Process: proc,
		Remote:  remote,
		Style:   getWindowStyle(lv),
	}
	icons, err := view.snapshot()
	if err != nil {
		view.Close()
		return nil, err
	}
	view.Icons = icons
	return view, nil
}

func (v *desktopView) Close() {
	if v.Process == 0 {
		return
	}
	if v.Remote != 0 {
		procVirtualFreeEx.Call(v.Process, v.Remote, 0, memRelease)
		v.Remote = 0
	}
	procCloseHandle.Call(v.Process)
	v.Process = 0
}

func (v *desktopView) writeRemote(data []byte) bool {
	var n uintptr
	r, _, _ := procWriteProcessMemory.Call(
		v.Process,
		v.Remote,
		uintptr(unsafe.Pointer(&data[0])),
		uintptr(len(data)),
		uintptr(unsafe.Pointer(&n)),
	)
	return r != 0
}

func (v *desktopView) readRemote(dst []byte) bool {
	var n uintptr
	r, _, _ := procReadProcessMemory.Call(
		v.Process,
		v.Remote,
		uintptr(unsafe.Pointer(&dst[0])),
		uintptr(len(dst)),
		uintptr(unsafe.Pointer(&n)),
	)
	return r != 0
}

func (v *desktopView) count() int {
	n, ok := sendMessageTimeout(v.List, lvmGetItemCount, 0, 0)
	if !ok {
		return 0
	}
	return int(n)
}

func (v *desktopView) itemText(index int) string {
	// Remote layout: LVITEMW (88 bytes) then a UTF-16 buffer.
	const textChars = 260
	const textOff = 128
	textPtr := v.Remote + textOff
	item := make([]byte, 88)
	binary.LittleEndian.PutUint32(item[0:], 1) // LVIF_TEXT
	binary.LittleEndian.PutUint32(item[4:], uint32(index))
	binary.LittleEndian.PutUint64(item[24:], uint64(textPtr))
	binary.LittleEndian.PutUint32(item[32:], textChars)
	if !v.writeRemote(item) {
		return ""
	}
	sendMessageTimeout(v.List, lvmGetItemTextW, uintptr(index), v.Remote)
	buf := make([]byte, textChars*2)
	if !v.readRemoteAt(textOff, buf) {
		return ""
	}
	u16 := make([]uint16, 0, textChars)
	for i := 0; i+1 < len(buf); i += 2 {
		ch := binary.LittleEndian.Uint16(buf[i:])
		if ch == 0 {
			break
		}
		u16 = append(u16, ch)
	}
	return syscall.UTF16ToString(u16)
}

func (v *desktopView) readRemoteAt(off int, dst []byte) bool {
	var n uintptr
	r, _, _ := procReadProcessMemory.Call(
		v.Process,
		v.Remote+uintptr(off),
		uintptr(unsafe.Pointer(&dst[0])),
		uintptr(len(dst)),
		uintptr(unsafe.Pointer(&n)),
	)
	return r != 0
}

func (v *desktopView) itemPos(index int) (point, bool) {
	if !v.writeRemote(make([]byte, 8)) {
		return point{}, false
	}
	if _, ok := sendMessageTimeout(v.List, lvmGetItemPos, uintptr(index), v.Remote); !ok {
		return point{}, false
	}
	buf := make([]byte, 8)
	if !v.readRemote(buf) {
		return point{}, false
	}
	return point{
		X: int32(binary.LittleEndian.Uint32(buf[0:])),
		Y: int32(binary.LittleEndian.Uint32(buf[4:])),
	}, true
}

func (v *desktopView) setItemPos(index int, pt point) bool {
	buf := make([]byte, 8)
	binary.LittleEndian.PutUint32(buf[0:], uint32(pt.X))
	binary.LittleEndian.PutUint32(buf[4:], uint32(pt.Y))
	if !v.writeRemote(buf) {
		return false
	}
	_, ok := sendMessageTimeout(v.List, lvmSetItemPos32, uintptr(index), v.Remote)
	return ok
}

func (v *desktopView) itemRect(index int, part int32) (rect, bool) {
	buf := make([]byte, 16)
	binary.LittleEndian.PutUint32(buf[0:], uint32(part))
	if !v.writeRemote(buf) {
		return rect{}, false
	}
	if _, ok := sendMessageTimeout(v.List, lvmGetItemRect, uintptr(index), v.Remote); !ok {
		return rect{}, false
	}
	if !v.readRemote(buf) {
		return rect{}, false
	}
	r := rect{
		Left:   int32(binary.LittleEndian.Uint32(buf[0:])),
		Top:    int32(binary.LittleEndian.Uint32(buf[4:])),
		Right:  int32(binary.LittleEndian.Uint32(buf[8:])),
		Bottom: int32(binary.LittleEndian.Uint32(buf[12:])),
	}
	// Rects come back in list-view client coordinates.
	tl := point{X: r.Left, Y: r.Top}
	br := point{X: r.Right, Y: r.Bottom}
	clientToScreen(v.List, &tl)
	clientToScreen(v.List, &br)
	return rect{Left: tl.X, Top: tl.Y, Right: br.X, Bottom: br.Y}, true
}

func (v *desktopView) snapshot() ([]desktopIcon, error) {
	n := v.count()
	if n < 0 {
		return nil, fmt.Errorf("无法读取桌面图标数量")
	}
	icons := make([]desktopIcon, 0, n)
	for i := 0; i < n; i++ {
		pos, ok := v.itemPos(i)
		if !ok {
			return nil, fmt.Errorf("无法读取图标 %d 的位置", i)
		}
		iconR, _ := v.itemRect(i, lvirIcon)
		labelR, _ := v.itemRect(i, lvirLabel)
		bounds, _ := v.itemRect(i, lvirBounds)
		icons = append(icons, desktopIcon{
			Index:    i,
			Name:     v.itemText(i),
			Position: pos,
			Icon:     iconR,
			Label:    labelR,
			Bounds:   bounds,
		})
	}
	return icons, nil
}

func (v *desktopView) extendedStyle() uintptr {
	n, _ := sendMessageTimeout(v.List, lvmGetExtStyle, 0, 0)
	return n
}

func (v *desktopView) setSnapToGrid(on bool) {
	bits := uintptr(0)
	if on {
		bits = lvsExSnapToGrid
	}
	sendMessageTimeout(v.List, lvmSetExtStyle, lvsExSnapToGrid, bits)
}

func (v *desktopView) setAutoArrange(on bool) {
	style := getWindowStyle(v.List)
	if on {
		style |= lvsAutoArrange
	} else {
		style &^= lvsAutoArrange
	}
	setWindowStyle(v.List, style)
}

func (v *desktopView) restoreStyle() {
	setWindowStyle(v.List, v.Style)
}

func showDesktop() {
	tray := findWindow("Shell_TrayWnd", "")
	if tray != 0 {
		sendMessageTimeout(tray, wmCommand, minAll, 0)
	}
}

func (v *desktopView) placeAll(pos []point) {
	for i, p := range pos {
		if i >= len(v.Icons) {
			break
		}
		v.setItemPos(v.Icons[i].Index, p)
	}
}
