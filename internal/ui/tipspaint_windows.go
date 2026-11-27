//go:build windows

package ui

import (
	"syscall"
	"unsafe"
)

// El dibujo de la ventana de tips.
//
// Antes era un control EDIT de solo lectura: daba el ajuste de linea y el
// scroll gratis, pero se ve como un bloc de notas —todo el mismo tamaño, el
// mismo color y sin aire— y esta ventana es la cara del programa.
//
// Se dibuja con GDI a mano, que es la misma decision que el resto de la
// interfaz ([ADR 0011]): un navegador embebido para mostrar cinco parrafos
// costaria mas de 100 MB de RAM al lado del juego. Esto son unas pocas
// llamadas al sistema y pesa lo que pesa una ventana.
//
// Cada tip es una tarjeta: la etiqueta en una pastilla de color, el campeon en
// negrita y el consejo debajo. La jerarquia es el punto — en champ select se
// lee en diagonal, y lo primero que tiene que entrar por el ojo es de quien
// habla cada linea.
//
// [ADR 0011]: docs/adr/0011-panel-win32-en-vez-de-navegador-embebido.md

var (
	procBeginPaint    = user32.NewProc("BeginPaint")
	procEndPaint      = user32.NewProc("EndPaint")
	procFillRect      = user32.NewProc("FillRect")
	procDrawText      = user32.NewProc("DrawTextW")
	procInvalidateRct = user32.NewProc("InvalidateRect")
	procSetScrollInfo = user32.NewProc("SetScrollInfo")
	procGetScrollInfo = user32.NewProc("GetScrollInfo")

	procSetBkColor       = gdi32.NewProc("SetBkColor")
	procCreateSolidBrush = gdi32.NewProc("CreateSolidBrush")
	procSelectObject     = gdi32.NewProc("SelectObject")
	procSetTextColor     = gdi32.NewProc("SetTextColor")
	procSetBkMode        = gdi32.NewProc("SetBkMode")
	procRoundRect        = gdi32.NewProc("RoundRect")
	procCreatePen        = gdi32.NewProc("CreatePen")
	procCreateCompatDC   = gdi32.NewProc("CreateCompatibleDC")
	procCreateCompatBmp  = gdi32.NewProc("CreateCompatibleBitmap")
	procBitBlt           = gdi32.NewProc("BitBlt")
	procDeleteDC         = gdi32.NewProc("DeleteDC")
)

const (
	dtWordBreak = 0x0010
	dtCalcRect  = 0x0400
	dtNoPrefix  = 0x0800
	dtSingle    = 0x0020
	dtVCenter   = 0x0004
	dtCenter    = 0x0001

	transparent = 1
	srcCopy     = 0x00CC0020

	wmPaint          = 0x000F
	wmCtlColorStatic = 0x0138
	wmEraseBkgnd     = 0x0014
	wmVScroll        = 0x0115
	wmMouseWheel     = 0x020A
	wmCtlColorBtn    = 0x0135

	sbVert    = 1
	sifRange  = 0x0001
	sifPage   = 0x0002
	sifPos    = 0x0004
	sifTrack  = 0x0010
	sbLineUp  = 0
	sbLineDn  = 1
	sbPageUp  = 2
	sbPageDn  = 3
	sbThumbTk = 5
)

// Los colores de la ventana. Van en formato COLORREF (0x00BBGGRR), que es al
// reves del hexadecimal con el que uno los escribe.
var (
	colFondo     = rgb(0xF3, 0xF4, 0xF6) // gris muy claro: separa las tarjetas
	colTarjeta   = rgb(0xFF, 0xFF, 0xFF)
	colBorde     = rgb(0xE5, 0xE7, 0xEB)
	colPastilla  = rgb(0xE8, 0xF0, 0xFE)
	colEtiqueta  = rgb(0x1A, 0x56, 0xDB)
	colCampeon   = rgb(0x11, 0x18, 0x27)
	colTexto     = rgb(0x37, 0x41, 0x51)
	colSinNombre = rgb(0x6B, 0x72, 0x80)

	// La tarjeta de la lectura con IA va en otro color a proposito: es lo
	// unico de la pantalla que es una opinion de un modelo y no un dato
	// verificado, y eso tiene que verse sin leer la etiqueta.
	colTarjetaIA  = rgb(0xFD, 0xF6, 0xEC)
	colBordeIA    = rgb(0xF2, 0xDF, 0xC2)
	colPastillaIA = rgb(0xFA, 0xE6, 0xC8)
	colEtiquetaIA = rgb(0x92, 0x5E, 0x0B)
)

func rgb(r, g, b uint32) uintptr { return uintptr(r | g<<8 | b<<16) }

// brushFondo es el pincel del color de fondo, creado una sola vez.
//
// Lo pide Windows en cada WM_CTLCOLORSTATIC, que llega en cada repintado:
// crear uno nuevo cada vez seria perder un objeto GDI por repintado, y esos
// no son infinitos.
func (w *tipsWindow) brushFondo() syscall.Handle {
	if w.brush == 0 {
		b, _, _ := procCreateSolidBrush.Call(colFondo)
		w.brush = syscall.Handle(b)
	}
	return w.brush
}

type paintStruct struct {
	Hdc         syscall.Handle
	Erase       int32
	Paint       rect
	Restore     int32
	IncUpdate   int32
	RgbReserved [32]byte
}

type scrollInfo struct {
	Size     uint32
	Mask     uint32
	Min      int32
	Max      int32
	Page     uint32
	Pos      int32
	TrackPos int32
}

// tipsFonts son los tres cuerpos que usa la ventana. Tres y no uno: la
// jerarquia visual es la razon de ser de este dibujo.
type tipsFonts struct {
	cuerpo   syscall.Handle
	campeon  syscall.Handle // negrita
	etiqueta syscall.Handle // chica, para la pastilla
}

func newTipsFonts(dpi int) tipsFonts {
	return tipsFonts{
		cuerpo:   createFont(dpi, 13, 400),
		campeon:  createFont(dpi, 14, 700),
		etiqueta: createFont(dpi, 11, 600),
	}
}

func (f tipsFonts) delete() {
	for _, h := range []syscall.Handle{f.cuerpo, f.campeon, f.etiqueta} {
		if h != 0 {
			procDeleteObject.Call(uintptr(h))
		}
	}
}

func createFont(dpi, puntos, peso int) syscall.Handle {
	height := int32(-puntos)
	if dpi > 0 {
		height = int32(-(puntos * dpi / 96))
	}
	font, _, _ := procCreateFont.Call(
		uintptr(height), 0, 0, 0,
		uintptr(peso),
		0, 0, 0,
		1, // DEFAULT_CHARSET
		0, 0,
		5, // CLEARTYPE_QUALITY
		0,
		uintptr(unsafe.Pointer(utf16Ptr("Segoe UI"))),
	)
	return syscall.Handle(font)
}

// medirTexto devuelve el alto que ocupa text ajustado a un ancho.
func medirTexto(hdc syscall.Handle, font syscall.Handle, text string, ancho int) int {
	if text == "" {
		return 0
	}
	procSelectObject.Call(uintptr(hdc), uintptr(font))
	r := rect{Right: int32(ancho)}
	utf := syscall.StringToUTF16(text)
	procDrawText.Call(uintptr(hdc), uintptr(unsafe.Pointer(&utf[0])), uintptr(len(utf)-1),
		uintptr(unsafe.Pointer(&r)), dtWordBreak|dtCalcRect|dtNoPrefix)
	return int(r.Bottom - r.Top)
}

func dibujarTexto(hdc, font syscall.Handle, text string, r rect, color uintptr, flags uintptr) {
	if text == "" {
		return
	}
	procSelectObject.Call(uintptr(hdc), uintptr(font))
	procSetTextColor.Call(uintptr(hdc), color)
	utf := syscall.StringToUTF16(text)
	procDrawText.Call(uintptr(hdc), uintptr(unsafe.Pointer(&utf[0])), uintptr(len(utf)-1),
		uintptr(unsafe.Pointer(&r)), flags|dtNoPrefix)
}

func rellenar(hdc syscall.Handle, r rect, color uintptr) {
	brush, _, _ := procCreateSolidBrush.Call(color)
	procFillRect.Call(uintptr(hdc), uintptr(unsafe.Pointer(&r)), brush)
	procDeleteObject.Call(brush)
}

// pastilla dibuja el rectangulo redondeado de la etiqueta.
func pastilla(hdc syscall.Handle, r rect, fondo uintptr) {
	brush, _, _ := procCreateSolidBrush.Call(fondo)
	pen, _, _ := procCreatePen.Call(5 /* PS_NULL */, 0, 0)
	viejoB, _, _ := procSelectObject.Call(uintptr(hdc), brush)
	viejoP, _, _ := procSelectObject.Call(uintptr(hdc), pen)

	radio := uintptr(r.Bottom - r.Top)
	procRoundRect.Call(uintptr(hdc),
		uintptr(r.Left), uintptr(r.Top), uintptr(r.Right)+1, uintptr(r.Bottom)+1,
		radio, radio)

	procSelectObject.Call(uintptr(hdc), viejoB)
	procSelectObject.Call(uintptr(hdc), viejoP)
	procDeleteObject.Call(brush)
	procDeleteObject.Call(pen)
}

// pintar dibuja la ventana entera en un bitmap aparte y lo copia de una vez.
//
// El bitmap intermedio no es lujo: sin el, cada repintado muestra el fondo
// antes que las tarjetas y la ventana titila con cada cambio de pick.
func (w *tipsWindow) pintar() {
	var ps paintStruct
	hdc, _, _ := procBeginPaint.Call(uintptr(w.hwnd), uintptr(unsafe.Pointer(&ps)))
	if hdc == 0 {
		return
	}
	defer procEndPaint.Call(uintptr(w.hwnd), uintptr(unsafe.Pointer(&ps)))

	var client rect
	procGetClientRect.Call(uintptr(w.hwnd), uintptr(unsafe.Pointer(&client)))
	ancho, alto := int(client.Right), int(client.Bottom)
	if ancho <= 0 || alto <= 0 {
		return
	}

	memDC, _, _ := procCreateCompatDC.Call(hdc)
	bmp, _, _ := procCreateCompatBmp.Call(hdc, uintptr(ancho), uintptr(alto))
	viejo, _, _ := procSelectObject.Call(memDC, bmp)
	defer func() {
		procSelectObject.Call(memDC, viejo)
		procDeleteObject.Call(bmp)
		procDeleteDC.Call(memDC)
	}()

	dc := syscall.Handle(memDC)
	procSetBkMode.Call(memDC, transparent)
	rellenar(dc, rect{Right: int32(ancho), Bottom: int32(alto)}, colFondo)

	// Debajo de la fila de roles, y corrido por el scroll.
	w.dibujarTarjetas(dc, ancho, w.topContenido-w.scroll)

	procBitBlt.Call(hdc, 0, 0, uintptr(ancho), uintptr(alto), memDC, 0, 0, srcCopy)
}

// dibujarTarjetas pinta las tarjetas desde y, y devuelve el alto total que
// ocupan. Con hdc en cero solo mide, que es como se calcula el scroll.
func (w *tipsWindow) dibujarTarjetas(hdc syscall.Handle, ancho, y int) int {
	pad := scaled(12)
	inner := scaled(12)
	gap := scaled(8)
	altoPastilla := scaled(18)

	medir := hdc == 0
	if medir {
		dc, _, _ := procGetDC.Call(0)
		defer procReleaseDC.Call(0, dc)
		hdc = syscall.Handle(dc)
	}

	inicio := y
	y += pad
	anchoTexto := ancho - 2*pad - 2*inner

	ladoIcono := scaled(40)

	for _, grupo := range agrupar(w.entries) {
		entry := grupo.cabecera
		ic := icono(entry.ChampionID, entry.Icon)
		sangria := 0
		if ic != nil {
			sangria = ladoIcono + scaled(10)
		}

		altoTitulo := altoPastilla
		altoCuerpo := 0
		altos := make([]int, len(grupo.textos))
		for i, texto := range grupo.textos {
			altos[i] = medirTexto(hdc, w.fonts.cuerpo, texto, anchoTexto-sangria)
			altoCuerpo += altos[i]
			if i > 0 {
				altoCuerpo += scaled(6)
			}
		}
		altoTarjeta := inner + altoTitulo + scaled(6) + altoCuerpo + inner
		if ic != nil && altoTarjeta < ladoIcono+2*inner {
			altoTarjeta = ladoIcono + 2*inner
		}

		if !medir {
			tarjeta := rect{
				Left: int32(pad), Top: int32(y),
				Right: int32(ancho - pad), Bottom: int32(y + altoTarjeta),
			}
			// Un borde de un pixel en vez de sombra: es lo que separa la
			// tarjeta del fondo sin ensuciar.
			rellenar(hdc, tarjeta, colBorde)
			rellenar(hdc, rect{Left: tarjeta.Left + 1, Top: tarjeta.Top + 1,
				Right: tarjeta.Right - 1, Bottom: tarjeta.Bottom - 1}, colTarjeta)

			// La miniatura a la izquierda: en champ select se reconoce al
			// campeon por la cara mucho antes que por el nombre.
			if ic != nil {
				dibujarIcono(hdc, ic, rect{
					Left: int32(pad + inner), Top: int32(y + inner),
					Right: int32(pad + inner + ladoIcono), Bottom: int32(y + inner + ladoIcono),
				})
			}

			x := pad + inner + sangria
			if entry.Label != "" {
				anchoEtiqueta := medirAncho(hdc, w.fonts.etiqueta, entry.Label) + scaled(16)
				p := rect{Left: int32(x), Top: int32(y + inner),
					Right: int32(x + anchoEtiqueta), Bottom: int32(y + inner + altoPastilla)}
				pastilla(hdc, p, colPastilla)
				dibujarTexto(hdc, w.fonts.etiqueta, entry.Label, p, colEtiqueta,
					dtSingle|dtVCenter|dtCenter)
				x += anchoEtiqueta + scaled(8)
			}
			if entry.Enemy != "" {
				n := rect{Left: int32(x), Top: int32(y + inner),
					Right: int32(ancho - pad - inner), Bottom: int32(y + inner + altoPastilla)}
				dibujarTexto(hdc, w.fonts.campeon, entry.Enemy, n, colCampeon, dtSingle|dtVCenter)
			}

			ty := y + inner + altoTitulo + scaled(6)
			for i, texto := range grupo.textos {
				cuerpo := rect{
					Left: int32(pad + inner + sangria), Top: int32(ty),
					Right: int32(ancho - pad - inner), Bottom: int32(ty + altos[i]),
				}
				dibujarTexto(hdc, w.fonts.cuerpo, texto, cuerpo, colTexto, dtWordBreak)
				ty += altos[i] + scaled(6)
			}
		}

		y += altoTarjeta + gap
	}

	// La lectura de la partida va ULTIMA, y con otro color: es lo unico de la
	// pantalla que escribio un modelo, y quien lee tiene derecho a saber cual
	// es cual. Los tips de arriba salen de datos verificados.
	//
	// Ultima y no primera porque llega tarde: el modelo tarda unos segundos,
	// asi que cuando aparecia arriba empujaba hacia abajo todo lo que la
	// persona estaba leyendo en ese momento. Abajo de todo, aparecer no mueve
	// nada. Lo pidio el usuario mirando la pantalla en una partida.
	if len(w.analysis) > 0 {
		alto := inner + altoPastilla + scaled(6) + inner
		altos := make([]int, len(w.analysis))
		for i, linea := range w.analysis {
			altos[i] = medirTexto(hdc, w.fonts.cuerpo, linea, ancho-2*pad-2*inner)
			alto += altos[i]
			if i > 0 {
				alto += scaled(4)
			}
		}

		if !medir {
			tarjeta := rect{Left: int32(pad), Top: int32(y),
				Right: int32(ancho - pad), Bottom: int32(y + alto)}
			rellenar(hdc, tarjeta, colBordeIA)
			rellenar(hdc, rect{Left: tarjeta.Left + 1, Top: tarjeta.Top + 1,
				Right: tarjeta.Right - 1, Bottom: tarjeta.Bottom - 1}, colTarjetaIA)

			etiqueta := T("lectura con IA", "AI read")
			anchoEtiqueta := medirAncho(hdc, w.fonts.etiqueta, etiqueta) + scaled(16)
			p := rect{Left: int32(pad + inner), Top: int32(y + inner),
				Right: int32(pad + inner + anchoEtiqueta), Bottom: int32(y + inner + altoPastilla)}
			pastilla(hdc, p, colPastillaIA)
			dibujarTexto(hdc, w.fonts.etiqueta, etiqueta, p, colEtiquetaIA, dtSingle|dtVCenter|dtCenter)

			ty := y + inner + altoPastilla + scaled(6)
			for i, linea := range w.analysis {
				r := rect{Left: int32(pad + inner), Top: int32(ty),
					Right: int32(ancho - pad - inner), Bottom: int32(ty + altos[i])}
				dibujarTexto(hdc, w.fonts.cuerpo, linea, r, colTexto, dtWordBreak)
				ty += altos[i] + scaled(4)
			}
		}
		y += alto + gap
	}

	if len(w.entries) == 0 && !medir {
		r := rect{Left: int32(pad * 2), Top: int32(y + pad),
			Right: int32(ancho - pad*2), Bottom: int32(y + pad + scaled(200))}
		dibujarTexto(hdc, w.fonts.cuerpo, tipsText(nil), r, colSinNombre, dtWordBreak)
	}

	return y - inicio + pad - gap
}

// grupo son los tips de un mismo campeon, que van juntos en una tarjeta.
type grupo struct {
	cabecera TipEntry
	textos   []string
}

// agrupar junta en una tarjeta todos los tips del mismo campeon, esten
// seguidos o no.
//
// Sin esto, dos consejos sobre Malphite salen como dos tarjetas con la misma
// cara y el mismo nombre, y eso se lee como que el programa duplico algo.
//
// Que mire TODAS las anteriores y no solo la de arriba es la parte que
// importa: el reparto de tips es round-robin —una vuelta toma el primer tip
// de cada rival y recien la siguiente los segundos— asi que los dos tips de
// un mismo campeon nunca caen juntos. Mirar solo el anterior no agrupaba
// nada, y en pantalla aparecia Blitzcrank, Swain, Yi,
// Blitzcrank, Swain. Paso en una partida real.
//
// El orden lo sigue fijando la primera aparicion de cada campeon, que es la
// vuelta 0 del reparto: el round-robin decide que rival va antes, esto decide
// que sus tips van juntos.
//
// Los que no tienen campeon —el tip de composicion— nunca se agrupan: hablan
// del equipo, no de alguien.
func agrupar(entries []TipEntry) []grupo {
	out := make([]grupo, 0, len(entries))
	donde := make(map[string]int, len(entries))
	for _, e := range entries {
		if e.Enemy != "" {
			if i, ok := donde[e.Enemy]; ok {
				out[i].textos = append(out[i].textos, e.Text)
				continue
			}
			donde[e.Enemy] = len(out)
		}
		out = append(out, grupo{cabecera: e, textos: []string{e.Text}})
	}
	return out
}

func medirAncho(hdc, font syscall.Handle, text string) int {
	procSelectObject.Call(uintptr(hdc), uintptr(font))
	r := rect{Right: 4000}
	utf := syscall.StringToUTF16(text)
	procDrawText.Call(uintptr(hdc), uintptr(unsafe.Pointer(&utf[0])), uintptr(len(utf)-1),
		uintptr(unsafe.Pointer(&r)), dtSingle|dtCalcRect|dtNoPrefix)
	return int(r.Right - r.Left)
}

// actualizarScroll recalcula el alto del contenido y ajusta la barra.
func (w *tipsWindow) actualizarScroll() {
	var client rect
	procGetClientRect.Call(uintptr(w.hwnd), uintptr(unsafe.Pointer(&client)))
	alto := int(client.Bottom) - w.topContenido
	if alto <= 0 {
		return
	}

	w.contenido = w.dibujarTarjetas(0, int(client.Right), 0)
	if w.scroll > w.contenido-alto {
		w.scroll = w.contenido - alto
	}
	if w.scroll < 0 {
		w.scroll = 0
	}

	si := scrollInfo{
		Size: uint32(unsafe.Sizeof(scrollInfo{})),
		Mask: sifRange | sifPage | sifPos,
		Max:  int32(w.contenido),
		Page: uint32(alto),
		Pos:  int32(w.scroll),
	}
	procSetScrollInfo.Call(uintptr(w.hwnd), sbVert, uintptr(unsafe.Pointer(&si)), 1)
}

func (w *tipsWindow) mover(delta int) {
	antes := w.scroll
	w.scroll += delta
	w.actualizarScroll()
	if w.scroll != antes {
		procInvalidateRct.Call(uintptr(w.hwnd), 0, 0)
	}
}
