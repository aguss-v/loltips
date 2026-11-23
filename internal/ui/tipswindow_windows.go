//go:build windows

package ui

import (
	"strings"
	"sync"
	"syscall"
	"unsafe"
)

// La ventana de tips.
//
// Dos decisiones que la definen:
//
//  1. **No es modal y no corre su propio message loop.** Vive en el de la
//     bandeja, que ya esta corriendo en el hilo principal. Eso la hace mas
//     simple que el panel de configuracion: se crea, se muestra y la funcion
//     vuelve enseguida.
//
//  2. **No roba el foco** (SW_SHOWNOACTIVATE). Aparece sola cuando empieza la
//     seleccion de campeones, y una ventana que te saca el foco justo cuando
//     estas eligiendo campeon seria lo peor que podria hacer.
//
// Queda abierta hasta que la cierres: los tips no desaparecen cuando arranca la
// partida, porque la pantalla de carga es cuando hay tiempo de leerlos.

const (
	tipsClassName = "LolTipsTipsWindow"

	wsThickFrame  = 0x00040000
	wsMinimizeBox = 0x00020000

	esMultiline = 0x0004
	esReadOnly  = 0x0800

	swShowNoActivate = 4

	wmSize = 0x0005

	spiGetWorkArea = 0x0030
)

var (
	tipsClassOnce sync.Once
	tipsClassErr  error

	tipsWin *tipsWindow // solo se toca desde el hilo de la UI

	// Lo que la ventana tiene que mostrar. Lo escribe el watcher desde otra
	// goroutine, asi que va con mutex.
	tipsMu      sync.Mutex
	tipsTitle   string
	tipsEntries []TipEntry
)

type tipsWindow struct {
	hwnd syscall.Handle
	text syscall.Handle // el control de texto que ocupa toda la ventana
	font syscall.Handle
}

// ShowTips abre la ventana de tips, o actualiza la que ya este abierta.
//
// Es segura desde cualquier goroutine: guarda el contenido y le avisa al hilo
// de la UI con PostMessage, igual que SetTrayStatus. Si no hay bandeja
// corriendo (modo consola) no hace nada, porque no hay message loop que pueda
// mantener viva una ventana.
func ShowTips(title string, entries []TipEntry) {
	tipsMu.Lock()
	tipsTitle = title
	tipsEntries = entries
	tipsMu.Unlock()

	trayMu.Lock()
	hwnd := trayHwnd
	trayMu.Unlock()

	if hwnd != 0 {
		procPostMessage.Call(uintptr(hwnd), wmShowTips, 0, 0)
	}
}

func currentTips() (string, []TipEntry) {
	tipsMu.Lock()
	defer tipsMu.Unlock()
	return tipsTitle, tipsEntries
}

// showTipsOnUIThread lo llama el WndProc de la bandeja, que por definicion
// corre en el hilo correcto.
func showTipsOnUIThread() {
	title, entries := currentTips()

	if tipsWin != nil {
		tipsWin.update(title, entries)
		return
	}
	if err := registerTipsClass(); err != nil {
		return
	}
	tipsWin = newTipsWindow(title, entries)
}

func registerTipsClass() error {
	tipsClassOnce.Do(func() {
		instance, _, _ := procGetModuleHandle.Call(0)
		cursor, _, _ := procLoadCursor.Call(0, idcArrow)

		class := wndClassExW{
			Size:       uint32(unsafe.Sizeof(wndClassExW{})),
			WndProc:    syscall.NewCallback(tipsProc),
			Instance:   syscall.Handle(instance),
			Cursor:     syscall.Handle(cursor),
			Background: syscall.Handle(16), // COLOR_BTNFACE + 1
			ClassName:  utf16Ptr(tipsClassName),
		}
		if ret, _, callErr := procRegisterClassEx.Call(uintptr(unsafe.Pointer(&class))); ret == 0 {
			tipsClassErr = callErr
		}
	})
	return tipsClassErr
}

func newTipsWindow(title string, entries []TipEntry) *tipsWindow {
	instance, _, _ := procGetModuleHandle.Call(0)
	style := uintptr(wsCaption | wsSysMenu | wsThickFrame | wsMinimizeBox)

	width, height := scaled(400), scaled(520)

	// Al costado del cliente y respetando la barra de tareas, que es lo que
	// SPI_GETWORKAREA tiene en cuenta y la resolucion de pantalla no.
	var work rect
	if ret, _, _ := procSystemParametersInfo.Call(spiGetWorkArea, 0, uintptr(unsafe.Pointer(&work)), 0); ret != 0 {
		if max := int(work.Bottom-work.Top) - scaled(80); height > max && max > scaled(200) {
			height = max
		}
	} else {
		work = rect{Right: int32(scaled(1280)), Bottom: int32(scaled(720))}
	}
	margin := scaled(24)
	x := int(work.Right) - width - margin
	y := int(work.Top) + margin

	hwnd, _, _ := procCreateWindowEx.Call(
		0,
		uintptr(unsafe.Pointer(utf16Ptr(tipsClassName))),
		uintptr(unsafe.Pointer(utf16Ptr(windowTitle(title)))),
		style,
		uintptr(x), uintptr(y), uintptr(width), uintptr(height),
		0, 0, instance, 0,
	)
	if hwnd == 0 {
		return nil
	}

	w := &tipsWindow{hwnd: syscall.Handle(hwnd), font: newUIFont(screenDPI())}

	// Un control de texto de solo lectura: da el salto de linea automatico y
	// la barra de scroll gratis, y deja copiar un tip con el mouse.
	text, _, _ := procCreateWindowEx.Call(
		0,
		uintptr(unsafe.Pointer(utf16Ptr("EDIT"))),
		uintptr(unsafe.Pointer(utf16Ptr(""))),
		uintptr(wsChild|wsVisible|wsVScroll|esMultiline|esReadOnly),
		0, 0, 0, 0,
		hwnd, 0, instance, 0,
	)
	w.text = syscall.Handle(text)
	if w.font != 0 {
		procSendMessage.Call(text, wmSetFont, uintptr(w.font), 1)
	}
	w.layout()
	setText(w.text, tipsText(entries))

	// Sin robar el foco: aparece mientras estas eligiendo campeon.
	procShowWindow.Call(hwnd, swShowNoActivate)
	return w
}

func (w *tipsWindow) update(title string, entries []TipEntry) {
	if w == nil {
		return
	}
	setText(w.hwnd, windowTitle(title))
	setText(w.text, tipsText(entries))
	procShowWindow.Call(uintptr(w.hwnd), swShowNoActivate)
}

// layout estira el control de texto para que ocupe toda la ventana, con un
// margen. Se recalcula en cada WM_SIZE porque la ventana se puede
// redimensionar: alguien la va a querer finita al costado del cliente.
func (w *tipsWindow) layout() {
	var client rect
	if ret, _, _ := procGetClientRect.Call(uintptr(w.hwnd), uintptr(unsafe.Pointer(&client))); ret == 0 {
		return
	}
	margin := scaled(10)
	procMoveWindow.Call(
		uintptr(w.text),
		uintptr(margin), uintptr(margin),
		uintptr(int(client.Right)-2*margin),
		uintptr(int(client.Bottom)-2*margin),
		1,
	)
}

func tipsProc(hwnd syscall.Handle, message uint32, wparam, lparam uintptr) uintptr {
	switch message {
	case wmSize:
		if tipsWin != nil && tipsWin.hwnd == hwnd {
			tipsWin.layout()
		}
		return 0

	case wmClose:
		procDestroyWindow.Call(uintptr(hwnd))
		return 0

	case wmDestroy:
		// Sin PostQuitMessage: eso mataria el message loop de la bandeja, que
		// es de todo el hilo y no de esta ventana.
		if tipsWin != nil && tipsWin.hwnd == hwnd {
			if tipsWin.font != 0 {
				procDeleteObject.Call(uintptr(tipsWin.font))
			}
			tipsWin = nil
		}
		return 0
	}

	ret, _, _ := procDefWindowProc.Call(uintptr(hwnd), uintptr(message), wparam, lparam)
	return ret
}

func windowTitle(title string) string {
	if strings.TrimSpace(title) == "" {
		return "LolTips"
	}
	return "LolTips - " + title
}

// tipsText arma el contenido de la ventana. Los controles EDIT de Windows
// necesitan \r\n: con \n solo, todo sale en una linea.
func tipsText(entries []TipEntry) string {
	// El texto no puede decir "entrá a una champ select": esta ventana tambien
	// se abre DENTRO de una, cuando todavia no hay rivales que analizar
	// (Practice Tool, los primeros segundos de un draft). Decirle que entre a
	// una pantalla en la que ya esta parece un error del programa.
	if len(entries) == 0 {
		return T("Todavía no hay tips.\r\n\r\n"+
			"Aparecen acá cuando el equipo rival empieza a elegir campeones.",
			"No tips yet.\r\n\r\n"+
				"They show up here once the enemy team starts picking.")
	}

	var b strings.Builder
	for i, entry := range entries {
		if i > 0 {
			b.WriteString("\r\n\r\n")
		}
		// Sin campeon es el tip de composicion, que habla del equipo entero.
		// Dejar el separador sin nombre atras se ve como un error.
		b.WriteString("[" + entry.Label + "]")
		if entry.Enemy != "" {
			b.WriteString("  " + entry.Enemy)
		}
		b.WriteString("\r\n")
		b.WriteString(entry.Text)
	}
	return b.String()
}

// scaled convierte una medida pensada para 96 DPI a la pantalla real.
func scaled(n int) int {
	dpi := screenDPI()
	if dpi <= 0 {
		return n
	}
	return n * dpi / 96
}
