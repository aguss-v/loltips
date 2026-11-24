//go:build windows

package ui

import (
	"errors"
	"fmt"
	"runtime"
	"sync"
	"syscall"
	"unsafe"

	"github.com/aguss-v/loltips/internal/config"
)

const (
	wmApp = 0x8000

	// Mensajes propios. El primero lo manda Windows cuando pasa algo con el
	// icono; el segundo lo mandamos nosotros desde otra goroutine para pedir
	// que se actualice el tooltip.
	wmTrayCallback = wmApp + 1
	wmTrayStatus   = wmApp + 2
	wmShowTips     = wmApp + 3

	wmLButtonUp     = 0x0202
	wmLButtonDblClk = 0x0203
	wmRButtonUp     = 0x0205

	nimAdd    = 0x00000000
	nimModify = 0x00000001
	nimDelete = 0x00000002

	nifMessage = 0x00000001
	nifIcon    = 0x00000002
	nifTip     = 0x00000004

	mfString    = 0x00000000
	mfSeparator = 0x00000800
	mfGrayed    = 0x00000001

	tpmRightButton = 0x0002
	tpmBottomAlign = 0x0020

	idiApplication = 32512

	trayClassName = "LolTipsTrayWindow"
)

// IDs del menu. Arrancan en 2001 para no pisarse con los controles del panel.
const (
	idMenuTips = 2001 + iota
	idMenuSettings
	idMenuQuit
)

// notifyIconDataW es NOTIFYICONDATAW de shellapi.h. Los arreglos tienen el
// tamanio exacto de la version W del struct; si no coinciden, Shell_NotifyIconW
// rechaza el cbSize y el icono no aparece.
type notifyIconDataW struct {
	Size            uint32
	Wnd             syscall.Handle
	ID              uint32
	Flags           uint32
	CallbackMessage uint32
	Icon            syscall.Handle
	Tip             [128]uint16
	State           uint32
	StateMask       uint32
	Info            [256]uint16
	Timeout         uint32
	InfoTitle       [64]uint16
	InfoFlags       uint32
	GuidItem        [16]byte
	BalloonIcon     syscall.Handle
}

type trayIcon struct {
	hwnd     syscall.Handle
	data     notifyIconDataW
	handlers TrayHandlers
}

var (
	trayClassOnce sync.Once
	trayClassErr  error

	tray *trayIcon // solo se toca desde el hilo de la UI

	// Estado compartido con el resto del programa. El watcher corre en otra
	// goroutine, asi que todo lo que cruza va por este mutex.
	trayMu     sync.Mutex
	trayStatus = "LolTips"
	trayHwnd   syscall.Handle
)

// RunTray muestra el icono junto al reloj y bloquea hasta que el usuario elige
// Salir. Va en la goroutine principal: Windows exige que el message loop corra
// en el mismo hilo que creo la ventana.
func RunTray(h TrayHandlers) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	procSetProcessDPIAware.Call()
	procOleInitialize.Call(0)

	if err := registerTrayClass(); err != nil {
		return err
	}

	instance, _, _ := procGetModuleHandle.Call(0)

	// Ventana sin WS_VISIBLE y de tamanio cero: existe solo para recibir los
	// mensajes del icono. La bandeja no puede tener menu sin una ventana.
	hwnd, _, callErr := procCreateWindowEx.Call(
		0,
		uintptr(unsafe.Pointer(utf16Ptr(trayClassName))),
		uintptr(unsafe.Pointer(utf16Ptr("LolTips"))),
		0,
		0, 0, 0, 0,
		0, 0, instance, 0,
	)
	if hwnd == 0 {
		return fmt.Errorf("ui: no se pudo crear la ventana de la bandeja: %w", callErr)
	}

	// Icono generico del sistema. Cuando haya un .syso con recursos propios,
	// este es el lugar donde se carga el icono de LolTips.
	icon, _, _ := procLoadIcon.Call(0, idiApplication)

	t := &trayIcon{hwnd: syscall.Handle(hwnd), handlers: h}
	t.data = notifyIconDataW{
		Size:            uint32(unsafe.Sizeof(notifyIconDataW{})),
		Wnd:             t.hwnd,
		ID:              1,
		Flags:           nifMessage | nifIcon | nifTip,
		CallbackMessage: wmTrayCallback,
		Icon:            syscall.Handle(icon),
	}
	copyTip(&t.data, currentStatus())

	if ret, _, _ := procShellNotifyIcon.Call(nimAdd, uintptr(unsafe.Pointer(&t.data))); ret == 0 {
		procDestroyWindow.Call(hwnd)
		return errors.New("ui: Shell_NotifyIconW no pudo agregar el icono a la bandeja")
	}

	tray = t
	trayMu.Lock()
	trayHwnd = t.hwnd
	trayMu.Unlock()

	// Si ya habia tips esperando, mostrarlos ahora.
	//
	// ShowTips avisa posteandole un mensaje a esta ventana, asi que todo lo
	// que haya llegado antes de que existiera se perdio. Pasa de verdad:
	// arrancar LolTips con una champ select ya empezada. Sin esto, la ventana
	// no aparece hasta el siguiente cambio de picks, que puede tardar.
	if len(currentTips().Entries) > 0 {
		procPostMessage.Call(uintptr(t.hwnd), wmShowTips, 0, 0)
	}

	defer func() {
		tray = nil
		trayMu.Lock()
		trayHwnd = 0
		trayMu.Unlock()
	}()

	t.loop()
	return nil
}

// SetTrayStatus cambia el texto del tooltip del icono.
//
// Es segura desde cualquier goroutine, y por eso no toca Win32 directamente:
// guarda el texto y le avisa al hilo de la UI con PostMessage, que es la
// funcion de mensajes que si esta documentada como thread-safe.
func SetTrayStatus(text string) {
	trayMu.Lock()
	trayStatus = text
	hwnd := trayHwnd
	trayMu.Unlock()

	if hwnd != 0 {
		procPostMessage.Call(uintptr(hwnd), wmTrayStatus, 0, 0)
	}
}

func currentStatus() string {
	trayMu.Lock()
	defer trayMu.Unlock()
	return trayStatus
}

func registerTrayClass() error {
	trayClassOnce.Do(func() {
		instance, _, _ := procGetModuleHandle.Call(0)

		class := wndClassExW{
			Size:      uint32(unsafe.Sizeof(wndClassExW{})),
			WndProc:   syscall.NewCallback(trayProc),
			Instance:  syscall.Handle(instance),
			ClassName: utf16Ptr(trayClassName),
		}
		if ret, _, callErr := procRegisterClassEx.Call(uintptr(unsafe.Pointer(&class))); ret == 0 {
			trayClassErr = fmt.Errorf("ui: RegisterClassExW de la bandeja fallo: %w", callErr)
		}
	})
	return trayClassErr
}

func (t *trayIcon) loop() {
	var m msgW
	for {
		ret, _, _ := procGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(ret) <= 0 { // 0 = WM_QUIT, -1 = error
			return
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
}

func trayProc(hwnd syscall.Handle, message uint32, wparam, lparam uintptr) uintptr {
	switch message {
	case wmTrayCallback:
		if tray == nil {
			return 0
		}
		switch uint32(lparam) {
		case wmRButtonUp, wmLButtonUp:
			tray.showMenu()
		case wmLButtonDblClk:
			tray.openSettings()
		}
		return 0

	case wmTrayStatus:
		if tray != nil {
			tray.updateTip(currentStatus())
		}
		return 0

	case wmShowTips:
		// Lo manda ShowTips desde la goroutine del watcher. Crear ventanas
		// tiene que pasar en este hilo, que es el que tiene el message loop.
		showTipsOnUIThread()
		return 0

	case wmCommand:
		if tray == nil {
			return 0
		}
		switch int(wparam & 0xFFFF) {
		case idMenuTips:
			showTipsOnUIThread()
		case idMenuSettings:
			tray.openSettings()
		case idMenuQuit:
			tray.quit()
		}
		return 0

	case wmDestroy:
		if tray != nil {
			procShellNotifyIcon.Call(nimDelete, uintptr(unsafe.Pointer(&tray.data)))
		}
		procPostQuitMessage.Call(0)
		return 0
	}

	ret, _, _ := procDefWindowProc.Call(uintptr(hwnd), uintptr(message), wparam, lparam)
	return ret
}

func (t *trayIcon) showMenu() {
	menu, _, _ := procCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer procDestroyMenu.Call(menu)

	// El menu se arma en cada clic, asi que un cambio de idioma se ve sin
	// reiniciar nada.
	// La version arriba de todo, apagada: no es un boton, es para leerla. Asi
	// quien reporta un bug la tiene a un clic derecho, sin terminal.
	procAppendMenu.Call(menu, mfString|mfGrayed, 0,
		uintptr(unsafe.Pointer(utf16Ptr("LolTips "+Version()))))
	procAppendMenu.Call(menu, mfSeparator, 0, 0)
	procAppendMenu.Call(menu, mfString, idMenuTips,
		uintptr(unsafe.Pointer(utf16Ptr(T("Ver los tips", "Show the tips")))))
	procAppendMenu.Call(menu, mfSeparator, 0, 0)
	procAppendMenu.Call(menu, mfString, idMenuSettings,
		uintptr(unsafe.Pointer(utf16Ptr(T("Configuración...", "Settings...")))))
	procAppendMenu.Call(menu, mfSeparator, 0, 0)
	procAppendMenu.Call(menu, mfString, idMenuQuit,
		uintptr(unsafe.Pointer(utf16Ptr(T("Salir", "Quit")))))

	var point struct{ X, Y int32 }
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&point)))

	// Sin este SetForegroundWindow el menu no se cierra al hacer clic afuera.
	// Es un detalle conocido de los menues de la bandeja, no una supersticion.
	procSetForegroundWindow.Call(uintptr(t.hwnd))
	procTrackPopupMenu.Call(menu, tpmRightButton|tpmBottomAlign,
		uintptr(point.X), uintptr(point.Y), 0, uintptr(t.hwnd), 0)
}

func (t *trayIcon) openSettings() {
	settings, err := config.Load()
	if err != nil {
		// Un config roto no puede impedir abrir la ventana que lo arregla.
		settings = config.Settings{}
	}
	if err := showPanel(settings, false, t.handlers.OnSettingsChanged); err != nil {
		procMessageBox.Call(
			uintptr(t.hwnd),
			uintptr(unsafe.Pointer(utf16Ptr(err.Error()))),
			uintptr(unsafe.Pointer(utf16Ptr(T("No se pudo abrir la configuración",
				"Couldn't open the settings")))),
			mbIconError,
		)
	}
}

func (t *trayIcon) quit() {
	if t.handlers.OnQuit != nil {
		t.handlers.OnQuit()
	}
	// Si el panel esta abierto hay que cerrarlo primero: su message loop
	// anidado tiene que terminar antes de que el WM_QUIT llegue al de la
	// bandeja, porque ese mensaje se consume una sola vez.
	if current != nil {
		procDestroyWindow.Call(uintptr(current.hwnd))
	}
	procDestroyWindow.Call(uintptr(t.hwnd))
}

func (t *trayIcon) updateTip(text string) {
	copyTip(&t.data, text)
	procShellNotifyIcon.Call(nimModify, uintptr(unsafe.Pointer(&t.data)))
}

// copyTip escribe el tooltip en el struct, recortado al tamanio del arreglo.
// El tooltip de la bandeja admite 127 caracteres mas el terminador.
func copyTip(data *notifyIconDataW, text string) {
	units, err := syscall.UTF16FromString(text)
	if err != nil {
		return
	}
	if len(units) > len(data.Tip) {
		units = units[:len(data.Tip)]
		units[len(units)-1] = 0
	}
	copy(data.Tip[:], units)
	// Limpiamos el resto para no dejar cola del tooltip anterior.
	for i := len(units); i < len(data.Tip); i++ {
		data.Tip[i] = 0
	}
}
