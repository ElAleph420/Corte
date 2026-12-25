package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

var (
	kernel = syscall.NewLazyDLL("kernel32.dll")
	user   = syscall.NewLazyDLL("user32.dll")
	shell  = syscall.NewLazyDLL("shell32.dll")
	ole    = syscall.NewLazyDLL("ole32.dll")
)

func wide(v string) *uint16 { r, _ := syscall.UTF16PtrFromString(v); return r }
func box(s string, flags uintptr) uintptr {
	ret, _, _ := user.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(wide(s))), uintptr(unsafe.Pointer(wide("Corte · Edición de vídeo"))), flags)
	return ret
}
func notify(s string) { box(s, 0x30) }
func shellPath(id uintptr) (string, error) {
	var buf [260]uint16
	r, _, _ := shell.NewProc("SHGetFolderPathW").Call(0, id|0x8000, 0, 0, uintptr(unsafe.Pointer(&buf[0])))
	if int32(r) < 0 || buf[0] == 0 {
		return "", fmt.Errorf("No se encontró la carpeta de Windows %d (%x).", id, r)
	}
	return syscall.UTF16ToString(buf[:]), nil
}

type guid struct {
	A    uint32
	B, C uint16
	D    [8]byte
}
type object struct{ table *[21]uintptr }

func checkHR(h uintptr) error {
	if int32(h) < 0 {
		return fmt.Errorf("Windows no pudo crear el acceso directo (0x%08x).", uint32(h))
	}
	return nil
}
func shortcut(dest, exe, args string) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	r, _, _ := ole.NewProc("CoInitializeEx").Call(0, 2)
	if e := checkHR(r); e != nil {
		return e
	}
	defer ole.NewProc("CoUninitialize").Call()
	tail := [8]byte{0xc0, 0, 0, 0, 0, 0, 0, 0x46}
	clsid := guid{0x21401, 0, 0, tail}
	iid := guid{0x214f9, 0, 0, tail}
	persist := guid{0x10b, 0, 0, tail}
	var link, file *object
	r, _, _ = ole.NewProc("CoCreateInstance").Call(uintptr(unsafe.Pointer(&clsid)), 0, 1, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&link)))
	if e := checkHR(r); e != nil {
		return e
	}
	ptr := uintptr(unsafe.Pointer(link))
	defer syscall.SyscallN(link.table[2], ptr)
	for _, x := range []struct {
		slot  int
		value string
	}{{20, exe}, {9, filepath.Dir(exe)}, {11, args}} {
		r, _, _ = syscall.SyscallN(link.table[x.slot], ptr, uintptr(unsafe.Pointer(wide(x.value))))
		if e := checkHR(r); e != nil {
			return e
		}
	}
	r, _, _ = syscall.SyscallN(link.table[0], ptr, uintptr(unsafe.Pointer(&persist)), uintptr(unsafe.Pointer(&file)))
	if e := checkHR(r); e != nil {
		return e
	}
	defer syscall.SyscallN(file.table[2], uintptr(unsafe.Pointer(file)))
	r, _, _ = syscall.SyscallN(file.table[6], uintptr(unsafe.Pointer(file)), uintptr(unsafe.Pointer(wide(dest))), 1)
	return checkHR(r)
}
func installDir() string { return filepath.Join(os.Getenv("LOCALAPPDATA"), "Corte") }
func startupPath() (string, error) {
	dir, e := shellPath(7)
	return filepath.Join(dir, "Corte - DaVinci Resolve.lnk"), e
}
func autoOn() bool {
	p, e := startupPath()
	if e != nil {
		return false
	}
	_, e = os.Stat(p)
	return e == nil
}
func startup(on bool) error {
	p, e := startupPath()
	if e != nil {
		return e
	}
	if !on {
		e = os.Remove(p)
		if os.IsNotExist(e) {
			return nil
		}
		return e
	}
	return shortcut(p, filepath.Join(installDir(), "Corte.exe"), "--watch")
}
func setup() (string, bool, error) {
	if os.Getenv("LOCALAPPDATA") == "" {
		return "", false, errors.New("No se ha encontrado la carpeta de datos del usuario.")
	}
	dir := installDir()
	self, e := os.Executable()
	if e != nil {
		return "", false, e
	}
	target := filepath.Join(dir, "Corte.exe")
	if !strings.EqualFold(filepath.Clean(self), target) {
		if _, e = os.Stat(target); e == nil {
			return "", false, exec.Command(target).Start()
		}
		if box("¿Instalar Corte para tu usuario?\n\nSe guardará en "+dir+" y se añadirá un acceso al escritorio. Al iniciar sesión, Corte quedará en la bandeja de Windows para abrirse con DaVinci Resolve. Puedes desactivarlo en Ajustes.\n\nLos proyectos y los tiempos se guardan en este equipo.", 0x41) != 1 {
			return "", false, nil
		}
		if e = os.MkdirAll(dir, 0700); e != nil {
			return "", false, e
		}
		raw, e := os.ReadFile(self)
		if e != nil {
			return "", false, e
		}
		if e = atomicWrite(target, raw); e != nil {
			return "", false, e
		}
		desk, e := shellPath(16)
		if e == nil {
			e = shortcut(filepath.Join(desk, "Corte - Edición.lnk"), target, "")
		}
		if e != nil {
			notify("No se pudo crear el acceso en el escritorio. Puedes abrir " + target + "\n" + e.Error())
		}
		if e = startup(true); e != nil {
			notify("Activa el arranque en Ajustes. " + e.Error())
		}
		cmd := exec.Command(target)
		cmd.Dir = dir
		return "", false, cmd.Start()
	}
	return dir, len(os.Args) > 1 && os.Args[1] == "--watch", nil
}
func instance(dir string, watch bool) (func(), error) {
	path := filepath.Join(dir, "instancia.lock")
	h, e := syscall.CreateFile(wide(path), syscall.GENERIC_READ|syscall.GENERIC_WRITE, 0, nil, syscall.OPEN_ALWAYS, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if e != nil {
		if errors.Is(e, syscall.Errno(32)) {
			if !watch {
				return nil, os.WriteFile(filepath.Join(dir, "abrir"), nil, 0600)
			}
			return nil, nil
		}
		return nil, e
	}
	os.Remove(filepath.Join(dir, "abrir"))
	return func() { syscall.CloseHandle(h) }, nil
}
func session(pid uint32) (uint32, bool) {
	var id uint32
	ok, _, _ := kernel.NewProc("ProcessIdToSessionId").Call(uintptr(pid), uintptr(unsafe.Pointer(&id)))
	return id, ok != 0
}

// Read only the process list. Do not touch the user's media, project or Resolve settings.
func resolvePID() (string, error) {
	snap, e := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if e != nil {
		return "", e
	}
	defer syscall.CloseHandle(snap)
	var p syscall.ProcessEntry32
	p.Size = uint32(unsafe.Sizeof(p))
	own, known := session(uint32(os.Getpid()))
	for e = syscall.Process32First(snap, &p); e == nil; e = syscall.Process32Next(snap, &p) {
		if strings.EqualFold(syscall.UTF16ToString(p.ExeFile[:]), "Resolve.exe") {
			if id, ok := session(p.ProcessID); !known || !ok || id == own {
				return fmt.Sprint(p.ProcessID), nil
			}
		}
	}
	if e != syscall.ERROR_NO_MORE_FILES {
		return "", e
	}
	return "", nil
}
func openDefault(path string) error {
	r, _, _ := shell.NewProc("ShellExecuteW").Call(0, uintptr(unsafe.Pointer(wide("open"))), uintptr(unsafe.Pointer(wide(path))), 0, 0, 1)
	if r <= 32 {
		return errors.New("No se pudo abrir la ventana. Comprueba el navegador predeterminado.")
	}
	return nil
}
func launchApp(url string) error {
	for _, base := range []string{"ProgramFiles(x86)", "ProgramFiles"} {
		if os.Getenv(base) == "" {
			continue
		}
		path := filepath.Join(os.Getenv(base), "Microsoft", "Edge", "Application", "msedge.exe")
		if _, e := os.Stat(path); e == nil {
			if exec.Command(path, "--app="+url, "--window-size=1280,875", "--no-first-run").Start() == nil {
				return nil
			}
		}
	}
	return openDefault(url)
}
func openFolder(dir string) error { return openDefault(dir) }

type point struct{ x, y int32 }
type winMessage struct {
	wnd            uintptr
	msg            uint32
	wparam, lparam uintptr
	ms             uint32
	pt             point
	private        uint32
}
type notifyData struct {
	size                 uint32
	hwnd                 uintptr
	uid, flags, callback uint32
	icon                 uintptr
	tip                  [128]uint16
	state, mask          uint32
	info                 [256]uint16
	timeout              uint32
	title                [64]uint16
	infoFlags            uint32
	guid                 guid
	balloon              uintptr
}

func waitForExit(show, shutdown func()) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	inst, _, _ := kernel.NewProc("GetModuleHandleW").Call(0)
	hwnd, _, _ := user.NewProc("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(wide("STATIC"))), uintptr(unsafe.Pointer(wide("Corte"))), 0, 0, 0, 0, 0, 0, 0, inst, 0)
	if hwnd == 0 {
		notify("No se ha podido crear el control de la bandeja.")
		return
	}
	defer user.NewProc("DestroyWindow").Call(hwnd)
	icon, _, _ := user.NewProc("LoadIconW").Call(inst, 1)
	if icon == 0 {
		icon, _, _ = user.NewProc("LoadIconW").Call(0, 32512)
	}
	data := notifyData{hwnd: hwnd, uid: 1, flags: 7, callback: 0x8001, icon: icon}
	data.size = uint32(unsafe.Sizeof(data))
	tip, _ := syscall.UTF16FromString("Corte · Doble clic para abrir · Botón derecho para salir")
	copy(data.tip[:], tip)
	tray := shell.NewProc("Shell_NotifyIconW")
	add := func() uintptr { result, _, _ := tray.Call(0, uintptr(unsafe.Pointer(&data))); return result }
	taskbar, _, _ := user.NewProc("RegisterWindowMessageW").Call(uintptr(unsafe.Pointer(wide("TaskbarCreated"))))
	var old uintptr
	proc := syscall.NewCallback(func(h, m, w, l uintptr) uintptr {
		switch m {
		case 0x8001:
			switch l {
			case 0x203:
				go show()
			case 0x205:
				menu, _, _ := user.NewProc("CreatePopupMenu").Call()
				defer user.NewProc("DestroyMenu").Call(menu)
				for i, t := range []string{"Abrir Corte", "Pausar y salir"} {
					user.NewProc("AppendMenuW").Call(menu, 0, uintptr(i+1), uintptr(unsafe.Pointer(wide(t))))
				}
				var pos point
				user.NewProc("GetCursorPos").Call(uintptr(unsafe.Pointer(&pos)))
				user.NewProc("SetForegroundWindow").Call(h)
				id, _, _ := user.NewProc("TrackPopupMenu").Call(menu, 0x102, uintptr(pos.x), uintptr(pos.y), 0, h, 0)
				if id == 1 {
					go show()
				} else if id == 2 {
					user.NewProc("PostQuitMessage").Call(0)
				}
				user.NewProc("PostMessageW").Call(h, 0, 0, 0)
			}
			return 0
		case 0x11:
			shutdown()
			return 1
		case 0x16:
			if w != 0 {
				shutdown()
			}
			return 0
		case 0x10:
			user.NewProc("PostQuitMessage").Call(0)
			return 0
		case taskbar:
			add()
			return 0
		}
		r, _, _ := user.NewProc("CallWindowProcW").Call(old, h, m, w, l)
		return r
	})
	old, _, _ = user.NewProc("SetWindowLongPtrW").Call(hwnd, ^uintptr(3), proc)
	if old == 0 {
		notify("No se ha podido iniciar la bandeja de Windows.")
		return
	}
	if add() == 0 {
		notify("No se pudo mostrar el icono. Usa el acceso del escritorio para abrir Corte.")
	}
	defer tray.Call(2, uintptr(unsafe.Pointer(&data)))
	var msg winMessage
	for {
		r, _, _ := user.NewProc("GetMessageW").Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		user.NewProc("TranslateMessage").Call(uintptr(unsafe.Pointer(&msg)))
		user.NewProc("DispatchMessageW").Call(uintptr(unsafe.Pointer(&msg)))
	}
}
