package main

import (
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

// La interfaz siempre titula su página «Corte · …» (ui/index.html y ui/app.js).
const windowTitle = "Corte · "

var (
	windowLock sync.Mutex
	// Ventanas de una ejecución anterior de Corte. Apuntan a un servidor que ya no existe.
	stale map[uintptr]bool
	found []uintptr

	getWindowText   = user.NewProc("GetWindowTextW")
	getClassName    = user.NewProc("GetClassNameW")
	isWindowVisible = user.NewProc("IsWindowVisible")
	// Windows no libera los callbacks, así que se crea uno solo.
	collect = syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
		if visible, _, _ := isWindowVisible.Call(hwnd); visible == 0 {
			return 1
		}
		var text, class [256]uint16
		getWindowText.Call(hwnd, uintptr(unsafe.Pointer(&text[0])), uintptr(len(text)))
		getClassName.Call(hwnd, uintptr(unsafe.Pointer(&class[0])), uintptr(len(class)))
		// #32770 es la clase de los avisos de notify, que comparten el título.
		if strings.HasPrefix(syscall.UTF16ToString(text[:]), windowTitle) && syscall.UTF16ToString(class[:]) != "#32770" {
			found = append(found, hwnd)
		}
		return 1
	})
)

// corteWindows necesita windowLock.
func corteWindows() []uintptr {
	found = nil
	user.NewProc("EnumWindows").Call(collect, 0)
	return found
}
func currentWindow() uintptr {
	for _, hwnd := range corteWindows() {
		if !stale[hwnd] {
			return hwnd
		}
	}
	return 0
}
func focusWindow(hwnd uintptr) {
	if minimized, _, _ := user.NewProc("IsIconic").Call(hwnd); minimized != 0 {
		user.NewProc("ShowWindowAsync").Call(hwnd, 9)
	}
	if ok, _, _ := user.NewProc("SetForegroundWindow").Call(hwnd); ok == 0 {
		// Windows puede negar el foco a un proceso en segundo plano. Se eleva la ventana sin dejarla fija.
		const noSizeMoveActivate = 0x1 | 0x2 | 0x10
		setPos := user.NewProc("SetWindowPos")
		setPos.Call(hwnd, ^uintptr(0), 0, 0, 0, 0, noSizeMoveActivate)
		setPos.Call(hwnd, ^uintptr(1), 0, 0, 0, 0, noSizeMoveActivate)
	}
}

// openApp crea la ventana solo si no queda ninguna. Si ya existe, la trae al frente
// cuando focus es true y, si no, la deja como esté, también minimizada.
func openApp(url string, focus bool) error {
	windowLock.Lock()
	defer windowLock.Unlock()
	if stale == nil {
		stale = make(map[uintptr]bool)
		for _, hwnd := range corteWindows() {
			stale[hwnd] = true
		}
	}
	if hwnd := currentWindow(); hwnd != 0 {
		if focus {
			focusWindow(hwnd)
		}
		return nil
	}
	if e := launchApp(url); e != nil {
		return e
	}
	// Espera a que aparezca para que dos avisos seguidos no abran dos ventanas.
	for end := time.Now().Add(10 * time.Second); time.Now().Before(end) && currentWindow() == 0; {
		time.Sleep(100 * time.Millisecond)
	}
	return nil
}
