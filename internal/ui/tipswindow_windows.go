//go:build windows

package ui

import (
	"sort"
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

	bsAutoRadioButton = 0x0009
	bsPushLike        = 0x1000
	wsGroup           = 0x00020000

	bmSetCheck = 0x00F1

	// Los ids de los botones de rol. Son de esta ventana, asi que no chocan
	// con los del panel de configuracion.
	idRoleFirst = 3001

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
	tipsMu   sync.Mutex
	tipsData TipsView
)

type tipsWindow struct {
	hwnd      syscall.Handle
	roleLabel syscall.Handle
	roleBtns  []syscall.Handle
	font      syscall.Handle // el de los botones, que son controles del sistema
	fonts     tipsFonts      // los del contenido, que dibujamos nosotros
	brush     syscall.Handle // el fondo, para los controles del sistema

	entries  []TipEntry
	analysis []string

	// ordenEnemigos es el orden en que los campeones fueron apareciendo en
	// esta ventana, y manda sobre el orden en que llegan los tips.
	ordenEnemigos []string

	// scroll es cuanto bajamos el contenido; contenido, su alto total; y
	// topContenido donde empieza, debajo de la fila de roles.
	scroll       int
	contenido    int
	topContenido int
}

// ShowTips abre la ventana de tips, o actualiza la que ya este abierta.
//
// Es segura desde cualquier goroutine: guarda el contenido y le avisa al hilo
// de la UI con PostMessage, igual que SetTrayStatus. Si no hay bandeja
// corriendo (modo consola) no hace nada, porque no hay message loop que pueda
// mantener viva una ventana.
func ShowTips(view TipsView) {
	tipsMu.Lock()
	tipsData = view
	tipsMu.Unlock()

	trayMu.Lock()
	hwnd := trayHwnd
	trayMu.Unlock()

	if hwnd != 0 {
		procPostMessage.Call(uintptr(hwnd), wmShowTips, 0, 0)
	}
}

func currentTips() TipsView {
	tipsMu.Lock()
	defer tipsMu.Unlock()
	return tipsData
}

// showTipsOnUIThread lo llama el WndProc de la bandeja, que por definicion
// corre en el hilo correcto.
func showTipsOnUIThread() {
	view := currentTips()

	if tipsWin != nil {
		tipsWin.update(view)
		return
	}
	if err := registerTipsClass(); err != nil {
		return
	}
	tipsWin = newTipsWindow(view)
}

func registerTipsClass() error {
	tipsClassOnce.Do(func() {
		instance, _, _ := procGetModuleHandle.Call(0)
		cursor, _, _ := procLoadCursor.Call(0, idcArrow)
		grande, chico := iconosApp()

		class := wndClassExW{
			Size:       uint32(unsafe.Sizeof(wndClassExW{})),
			WndProc:    syscall.NewCallback(tipsProc),
			Instance:   syscall.Handle(instance),
			Icon:       grande,
			IconSm:     chico,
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

func newTipsWindow(view TipsView) *tipsWindow {
	instance, _, _ := procGetModuleHandle.Call(0)
	style := uintptr(wsCaption | wsSysMenu | wsThickFrame | wsMinimizeBox | wsVScroll)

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
		uintptr(unsafe.Pointer(utf16Ptr(windowTitle(view.Title)))),
		style,
		uintptr(x), uintptr(y), uintptr(width), uintptr(height),
		0, 0, instance, 0,
	)
	if hwnd == 0 {
		return nil
	}

	dpi := screenDPI()
	w := &tipsWindow{
		hwnd:     syscall.Handle(hwnd),
		font:     newUIFont(dpi),
		fonts:    newTipsFonts(dpi),
		analysis: view.Analysis,
	}
	w.entries = w.estabilizar(view.Entries)

	w.syncRoles(view, syscall.Handle(instance))
	w.layout()

	// Sin robar el foco: aparece mientras estas eligiendo campeon.
	procShowWindow.Call(hwnd, swShowNoActivate)
	return w
}

func (w *tipsWindow) update(view TipsView) {
	if w == nil {
		return
	}
	instance, _, _ := procGetModuleHandle.Call(0)
	setText(w.hwnd, windowTitle(view.Title))
	w.entries, w.analysis = w.estabilizar(view.Entries), view.Analysis
	w.syncRoles(view, syscall.Handle(instance))
	w.layout()
	procShowWindow.Call(uintptr(w.hwnd), swShowNoActivate)
}

// estabilizar reordena los tips para que nadie se mueva de donde ya estaba.
//
// Los tips llegan ordenados por relevancia de la relacion, y la relacion de un
// rival recien elegido puede ser mas relevante que la de uno que ya esta en
// pantalla: el nuevo se mete arriba y empuja hacia abajo todo lo que la
// persona estaba leyendo. Peor todavia, la relacion de alguien que ya estaba
// cambia sola cuando los picks siguientes dejan deducir mejor los carriles, y
// ahi la tarjeta se muda sin que haya pasado nada visible.
//
// Aca el criterio es otro: el primero que llego se queda donde esta, y el que
// aparece despues va al final. El orden deja de ser el ideal y pasa a ser el
// unico que se puede leer mientras cambia.
//
// No se reinicia entre champ selects a proposito. Los campeones de la partida
// anterior se quedan en la lista ocupando lugares que ya nadie usa, los nuevos
// se agregan atras, y el orden relativo de la partida en curso sigue siendo el
// de aparicion. Reiniciar pedia detectar "esto es otra partida", que es una
// condicion mas para equivocarse a cambio de nada.
func (w *tipsWindow) estabilizar(entries []TipEntry) []TipEntry {
	lugar := make(map[string]int, len(w.ordenEnemigos)+len(entries))
	for i, nombre := range w.ordenEnemigos {
		lugar[nombre] = i
	}
	for _, e := range entries {
		if _, ok := lugar[e.Enemy]; !ok {
			lugar[e.Enemy] = len(w.ordenEnemigos)
			w.ordenEnemigos = append(w.ordenEnemigos, e.Enemy)
		}
	}
	out := append([]TipEntry(nil), entries...)
	sort.SliceStable(out, func(i, j int) bool {
		return lugar[out[i].Enemy] < lugar[out[j].Enemy]
	})
	return out
}

// syncRoles crea, borra o marca los botones de rol segun lo que pida la vista.
//
// Los botones se crean una sola vez: una champ select empieza sin rol y
// termina sin rol, asi que en la practica esto crea o no crea, pero tiene que
// aguantar el caso de que la LCU revele el rol a mitad de camino.
func (w *tipsWindow) syncRoles(view TipsView, instance syscall.Handle) {
	switch {
	case len(view.Roles) == 0 && len(w.roleBtns) > 0:
		for _, b := range w.roleBtns {
			procDestroyWindow.Call(uintptr(b))
		}
		procDestroyWindow.Call(uintptr(w.roleLabel))
		w.roleBtns, w.roleLabel = nil, 0
		return

	case len(view.Roles) == 0:
		return

	case len(w.roleBtns) != len(view.Roles):
		for _, b := range w.roleBtns {
			procDestroyWindow.Call(uintptr(b))
		}
		w.roleBtns = w.roleBtns[:0]
		if w.roleLabel == 0 {
			w.roleLabel = w.child("STATIC", T("Tu carril:", "Your lane:"), 0, 0, instance)
		}
		for i, label := range view.Roles {
			// WS_GROUP en el primero: asi Windows trata a los cinco como un
			// grupo de radio y desmarca solo el anterior al elegir otro.
			style := uintptr(bsAutoRadioButton | bsPushLike)
			if i == 0 {
				style |= wsGroup
			}
			w.roleBtns = append(w.roleBtns, w.child("BUTTON", label, style, idRoleFirst+i, instance))
		}
	}

	for i, b := range w.roleBtns {
		check := uintptr(0)
		if i == view.Selected {
			check = 1
		}
		procSendMessage.Call(uintptr(b), bmSetCheck, check, 0)
	}
}

func (w *tipsWindow) child(class, text string, style uintptr, id int, instance syscall.Handle) syscall.Handle {
	h, _, _ := procCreateWindowEx.Call(
		0,
		uintptr(unsafe.Pointer(utf16Ptr(class))),
		uintptr(unsafe.Pointer(utf16Ptr(text))),
		style|wsChild|wsVisible,
		0, 0, 0, 0,
		uintptr(w.hwnd), uintptr(id), uintptr(instance), 0,
	)
	if w.font != 0 {
		procSendMessage.Call(h, wmSetFont, uintptr(w.font), 1)
	}
	return syscall.Handle(h)
}

// layout acomoda la fila de roles y recalcula desde donde se dibujan las
// tarjetas. Corre en cada WM_SIZE porque la ventana se puede redimensionar:
// alguien la va a querer finita al costado del cliente.
func (w *tipsWindow) layout() {
	var client rect
	if ret, _, _ := procGetClientRect.Call(uintptr(w.hwnd), uintptr(unsafe.Pointer(&client))); ret == 0 {
		return
	}
	margin := scaled(10)
	top := margin

	// La fila de roles, si esta, va arriba de todo: es lo que cambia el resto
	// de la ventana, asi que tiene que leerse antes que los tips.
	if len(w.roleBtns) > 0 {
		alto := scaled(20)
		procMoveWindow.Call(uintptr(w.roleLabel),
			uintptr(margin), uintptr(top+scaled(4)), uintptr(scaled(70)), uintptr(alto), 1)

		x := margin + scaled(74)
		ancho := (int(client.Right) - x - margin - scaled(4)*(len(w.roleBtns)-1)) / len(w.roleBtns)
		if ancho < scaled(28) {
			ancho = scaled(28)
		}
		for _, b := range w.roleBtns {
			procMoveWindow.Call(uintptr(b), uintptr(x), uintptr(top), uintptr(ancho), uintptr(scaled(26)), 1)
			x += ancho + scaled(4)
		}
		top += scaled(26) + margin
	}

	w.topContenido = top
	w.actualizarScroll()
	procInvalidateRct.Call(uintptr(w.hwnd), 0, 0)
}

func tipsProc(hwnd syscall.Handle, message uint32, wparam, lparam uintptr) uintptr {
	switch message {
	case wmCommand:
		// Un boton de rol. El callback corre en este hilo, el de la UI, asi
		// que quien lo pone tiene que devolver enseguida.
		if tipsWin != nil && tipsWin.hwnd == hwnd {
			if i := int(wparam&0xFFFF) - idRoleFirst; i >= 0 && i < len(tipsWin.roleBtns) {
				if onRole := currentTips().OnRole; onRole != nil {
					onRole(i)
				}
			}
		}
		return 0

	case wmSize:
		if tipsWin != nil && tipsWin.hwnd == hwnd {
			tipsWin.layout()
		}
		return 0

	case wmPaint:
		if tipsWin != nil && tipsWin.hwnd == hwnd {
			tipsWin.pintar()
			return 0
		}

	case wmCtlColorStatic:
		// Sin esto, la etiqueta "Tu carril" se dibuja sobre el gris de los
		// cuadros de dialogo y queda un parche contra el fondo de la ventana.
		if tipsWin != nil && tipsWin.hwnd == hwnd {
			procSetBkColor.Call(wparam, colFondo)
			procSetTextColor.Call(wparam, colTexto)
			return uintptr(tipsWin.brushFondo())
		}

	case wmEraseBkgnd:
		// El fondo lo pinta wmPaint sobre el bitmap intermedio. Si Windows lo
		// borra antes, la ventana titila en cada actualizacion.
		return 1

	case wmMouseWheel:
		if tipsWin != nil && tipsWin.hwnd == hwnd {
			// La rueda manda el giro en el word alto, con signo.
			giro := int(int16(wparam >> 16))
			tipsWin.mover(-giro / 120 * scaled(60))
		}
		return 0

	case wmVScroll:
		if tipsWin != nil && tipsWin.hwnd == hwnd {
			w := tipsWin
			switch wparam & 0xFFFF {
			case sbLineUp:
				w.mover(-scaled(30))
			case sbLineDn:
				w.mover(scaled(30))
			case sbPageUp:
				w.mover(-scaled(200))
			case sbPageDn:
				w.mover(scaled(200))
			case sbThumbTk:
				si := scrollInfo{
					Size: uint32(unsafe.Sizeof(scrollInfo{})),
					Mask: sifTrack,
				}
				procGetScrollInfo.Call(uintptr(hwnd), sbVert, uintptr(unsafe.Pointer(&si)))
				w.mover(int(si.TrackPos) - w.scroll)
			}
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
			tipsWin.fonts.delete()
			if tipsWin.brush != 0 {
				procDeleteObject.Call(uintptr(tipsWin.brush))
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
