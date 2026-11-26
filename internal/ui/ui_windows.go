//go:build windows

package ui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/aguss-v/loltips/internal/autostart"
	"github.com/aguss-v/loltips/internal/config"
	"github.com/aguss-v/loltips/internal/lcu"
	"github.com/aguss-v/loltips/internal/llm"
	"github.com/aguss-v/loltips/internal/secrets"
)

// probeTimeout es lo que espera el boton "Probar". Es mucho mas generoso que
// los 4 segundos del camino normal a proposito: la primera llamada a un
// servidor local puede tardar en cargar el modelo en memoria, y acá el usuario
// esta esperando una respuesta, no una partida.
const probeTimeout = 20 * time.Second

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	ole32    = syscall.NewLazyDLL("ole32.dll")

	procRegisterClassEx      = user32.NewProc("RegisterClassExW")
	procCreateWindowEx       = user32.NewProc("CreateWindowExW")
	procDefWindowProc        = user32.NewProc("DefWindowProcW")
	procDestroyWindow        = user32.NewProc("DestroyWindow")
	procShowWindow           = user32.NewProc("ShowWindow")
	procUpdateWindow         = user32.NewProc("UpdateWindow")
	procGetMessage           = user32.NewProc("GetMessageW")
	procTranslateMessage     = user32.NewProc("TranslateMessage")
	procDispatchMessage      = user32.NewProc("DispatchMessageW")
	procPostQuitMessage      = user32.NewProc("PostQuitMessage")
	procIsDialogMessage      = user32.NewProc("IsDialogMessageW")
	procSendMessage          = user32.NewProc("SendMessageW")
	procSetWindowText        = user32.NewProc("SetWindowTextW")
	procGetWindowText        = user32.NewProc("GetWindowTextW")
	procGetWindowTextLength  = user32.NewProc("GetWindowTextLengthW")
	procMessageBox           = user32.NewProc("MessageBoxW")
	procLoadCursor           = user32.NewProc("LoadCursorW")
	procGetSystemMetrics     = user32.NewProc("GetSystemMetrics")
	procEnableWindow         = user32.NewProc("EnableWindow")
	procAdjustWindowRect     = user32.NewProc("AdjustWindowRect")
	procSetProcessDPIAware   = user32.NewProc("SetProcessDPIAware")
	procGetDC                = user32.NewProc("GetDC")
	procReleaseDC            = user32.NewProc("ReleaseDC")
	procSetFocus             = user32.NewProc("SetFocus")
	procSetForegroundWindow  = user32.NewProc("SetForegroundWindow")
	procPostMessage          = user32.NewProc("PostMessageW")
	procCreatePopupMenu      = user32.NewProc("CreatePopupMenu")
	procAppendMenu           = user32.NewProc("AppendMenuW")
	procTrackPopupMenu       = user32.NewProc("TrackPopupMenu")
	procDestroyMenu          = user32.NewProc("DestroyMenu")
	procGetCursorPos         = user32.NewProc("GetCursorPos")
	procLoadIcon             = user32.NewProc("LoadIconW")
	procShellNotifyIcon      = shell32.NewProc("Shell_NotifyIconW")
	procGetClientRect        = user32.NewProc("GetClientRect")
	procMoveWindow           = user32.NewProc("MoveWindow")
	procSystemParametersInfo = user32.NewProc("SystemParametersInfoW")

	procCreateFont    = gdi32.NewProc("CreateFontW")
	procDeleteObject  = gdi32.NewProc("DeleteObject")
	procGetDeviceCaps = gdi32.NewProc("GetDeviceCaps")

	procGetModuleHandle = kernel32.NewProc("GetModuleHandleW")

	procSHBrowseForFolder   = shell32.NewProc("SHBrowseForFolderW")
	procSHGetPathFromIDList = shell32.NewProc("SHGetPathFromIDListW")

	procOleInitialize = ole32.NewProc("OleInitialize")
	procCoTaskMemFree = ole32.NewProc("CoTaskMemFree")
)

// Constantes de Win32, con el nombre original en el comentario para poder
// buscarlas en la documentacion de Microsoft.
const (
	wsCaption      = 0x00C00000
	wsSysMenu      = 0x00080000
	wsChild        = 0x40000000
	wsVisible      = 0x10000000
	wsTabStop      = 0x00010000
	wsVScroll      = 0x00200000
	wsExClientEdge = 0x00000200

	esAutoHScroll = 0x0080
	esPassword    = 0x0020

	bsDefPushButton = 0x0001
	bsAutoCheckBox  = 0x0003

	cbsDropDownList = 0x0003
	cbsHasStrings   = 0x0200

	wmDestroy   = 0x0002
	wmClose     = 0x0010
	wmCommand   = 0x0111
	bmGetCheck  = 0x00F0 // bmSetCheck ya esta en tipswindow_windows.go
	wmSetFont   = 0x0030
	cbAddString = 0x0143
	cbSetCurSel = 0x014E
	cbGetCurSel = 0x0147

	cbnSelChange = 1

	swShowNormal = 1
	smCXScreen   = 0
	smCYScreen   = 1
	logPixelsY   = 90
	idcArrow     = 32512

	mbIconError   = 0x00000010
	mbIconInfo    = 0x00000040
	mbIconWarning = 0x00000030

	// IDOK / IDCANCEL: los manda IsDialogMessageW con Enter y con Escape.
	idOK     = 1
	idCancel = 2

	bifReturnOnlyFSDirs = 0x0001
	bifNewDialogStyle   = 0x0040
)

// IDs de los controles.
const (
	idEditDir = 1001 + iota
	idBtnBrowse
	idBtnDetect
	idComboProvider
	idEditModel
	idEditEndpoint
	idEditKey
	idBtnDeleteKey
	idBtnTest
	idBtnSave
	idBtnClose
	idComboLang
	idChkAutostart
)

type wndClassExW struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   syscall.Handle
	Icon       syscall.Handle
	Cursor     syscall.Handle
	Background syscall.Handle
	MenuName   *uint16
	ClassName  *uint16
	IconSm     syscall.Handle
}

type msgW struct {
	Hwnd    syscall.Handle
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      struct{ X, Y int32 }
}

type rect struct{ Left, Top, Right, Bottom int32 }

type browseInfoW struct {
	Owner       syscall.Handle
	Root        uintptr
	DisplayName *uint16
	Title       *uint16
	Flags       uint32
	Callback    uintptr
	LParam      uintptr
	Image       int32
}

const className = "LolTipsSettingsWindow"

var (
	classOnce sync.Once
	classErr  error

	// La ventana es unica, asi que el estado vive en el paquete: el WndProc es
	// un callback que llama Windows y no puede recibir un puntero propio.
	current *panel
)

type panel struct {
	hwnd      syscall.Handle
	editDir   syscall.Handle
	lblDir    syscall.Handle
	combo     syscall.Handle
	editModel syscall.Handle
	lblModel  syscall.Handle
	editEnd   syscall.Handle
	lblEnd    syscall.Handle
	btnTest   syscall.Handle
	editKey   syscall.Handle
	lblKey    syscall.Handle
	btnDelKey syscall.Handle
	comboLang syscall.Handle
	chkAuto   syscall.Handle
	font      syscall.Handle

	dpi      int
	settings config.Settings

	// standalone distingue `loltips -config`, donde la ventana ES el programa
	// y al cerrarla el proceso termina, de la ventana abierta desde la
	// bandeja, donde el message loop de la bandeja tiene que seguir vivo.
	// PostQuitMessage encola WM_QUIT para TODO el hilo, asi que llamarlo desde
	// la ventana hija mataria la bandeja.
	standalone bool
	destroyed  bool

	// reopen pide que showPanel vuelva a crear la ventana al cerrarse esta.
	// Es como se aplica un cambio de idioma: las etiquetas ya creadas no se
	// pueden retraducir, y recrear la ventana con los valores guardados es
	// mas corto y mas seguro que guardar el handle de cada una.
	reopen bool

	// onSaved avisa que la configuracion cambio, para que el watcher se
	// reconecte con la carpeta nueva sin reiniciar el programa.
	onSaved func(config.Settings)
}

// ShowSettings abre el panel de configuracion y bloquea hasta que se cierra.
func ShowSettings() error {
	// El message loop tiene que vivir en el mismo hilo del sistema operativo
	// que creo la ventana. Sin esto el scheduler de Go puede mover la goroutine
	// a otro hilo y los mensajes dejan de llegar.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	procSetProcessDPIAware.Call()
	procOleInitialize.Call(0) // BIF_NEWDIALOGSTYLE lo necesita

	settings, err := config.Load()
	if err != nil {
		// Un config roto no puede impedir abrir justamente la ventana que
		// sirve para arreglarlo.
		settings = config.Settings{}
	}

	return showPanel(settings, true, nil)
}

// showPanel crea la ventana y corre su message loop hasta que se cierra.
func showPanel(settings config.Settings, standalone bool, onSaved func(config.Settings)) error {
	// Si ya hay una abierta, la traemos al frente en vez de crear otra.
	if current != nil {
		procSetForegroundWindow.Call(uintptr(current.hwnd))
		return nil
	}

	// El registro de la clase va aca y no en ShowSettings porque esta funcion
	// tiene DOS entradas: `loltips -config` y el menu de la bandeja. Tenerlo
	// solo en una fue exactamente el bug que tuvo esto: desde la bandeja,
	// CreateWindowExW fallaba con "Cannot find window class".
	if err := registerClass(); err != nil {
		return err
	}

	defer func() { current = nil }()

	// El for existe por el cambio de idioma: la ventana se cierra y se vuelve
	// a crear, ya con los textos del idioma nuevo y con lo que se guardo.
	for {
		p := &panel{settings: settings, dpi: screenDPI(), standalone: standalone, onSaved: onSaved}
		if err := p.create(); err != nil {
			return err
		}
		current = p

		p.loop()
		if !p.reopen {
			return nil
		}
		settings = p.settings
	}
}

func registerClass() error {
	classOnce.Do(func() {
		instance, _, _ := procGetModuleHandle.Call(0)
		cursor, _, _ := procLoadCursor.Call(0, idcArrow)
		grande, chico := iconosApp()

		class := wndClassExW{
			Size:       uint32(unsafe.Sizeof(wndClassExW{})),
			WndProc:    syscall.NewCallback(wndProc),
			Instance:   syscall.Handle(instance),
			Icon:       grande,
			IconSm:     chico,
			Cursor:     syscall.Handle(cursor),
			Background: syscall.Handle(16), // COLOR_BTNFACE + 1
			ClassName:  utf16Ptr(className),
		}
		if ret, _, callErr := procRegisterClassEx.Call(uintptr(unsafe.Pointer(&class))); ret == 0 {
			classErr = fmt.Errorf("ui: RegisterClassExW fallo: %w", callErr)
		}
	})
	return classErr
}

func (p *panel) create() error {
	instance, _, _ := procGetModuleHandle.Call(0)
	style := uintptr(wsCaption | wsSysMenu)

	// Tamanio fijo: es un formulario de tres campos y no hay nada que
	// redimensionar. AdjustWindowRect convierte el area de cliente que
	// queremos en el tamanio total de la ventana, bordes y titulo incluidos.
	want := rect{Right: int32(p.s(470)), Bottom: int32(p.s(576))}
	procAdjustWindowRect.Call(uintptr(unsafe.Pointer(&want)), style, 0)
	width := int(want.Right - want.Left)
	height := int(want.Bottom - want.Top)

	screenW, _, _ := procGetSystemMetrics.Call(smCXScreen)
	screenH, _, _ := procGetSystemMetrics.Call(smCYScreen)

	hwnd, _, callErr := procCreateWindowEx.Call(
		0,
		uintptr(unsafe.Pointer(utf16Ptr(className))),
		uintptr(unsafe.Pointer(utf16Ptr(T("LolTips - Configuración", "LolTips - Settings")))),
		style,
		uintptr((int(screenW)-width)/2),
		uintptr((int(screenH)-height)/2),
		uintptr(width), uintptr(height),
		0, 0, instance, 0,
	)
	if hwnd == 0 {
		return fmt.Errorf("ui: CreateWindowExW fallo: %w", callErr)
	}
	p.hwnd = syscall.Handle(hwnd)
	p.font = p.createUIFont()

	p.buildControls(syscall.Handle(instance))
	p.fillValues()

	procShowWindow.Call(hwnd, swShowNormal)
	procUpdateWindow.Call(hwnd)
	procSetFocus.Call(uintptr(p.editDir))
	return nil
}

func (p *panel) buildControls(instance syscall.Handle) {
	const pad = 16
	y := pad

	p.static(T("Idioma", "Language"), pad, y, 300, 18, instance)
	y += 22
	p.comboLang = p.comboBox(pad, y, 300, 140, idComboLang, instance)
	y += 36

	p.chkAuto = p.checkBox(T("Abrir LolTips al encender la computadora",
		"Open LolTips when the computer starts"), pad, y, 400, 20, idChkAutostart, instance)
	y += 22
	// Por que esta aclaracion y no una segunda casilla de "abrir al abrir
	// League": no existe forma de que Windows lance algo cuando arranca otro
	// proceso sin administrador y sin que el antivirus marque la app. Lo que
	// la gente quiere igual pasa, porque esperar no cuesta nada: 16,8 MB y
	// 0,06% de un nucleo, medido con el programa en vacio.
	p.static(T("Queda esperando sin hacer nada (unos 16 MB) hasta que abrís League.",
		"It waits doing nothing (about 16 MB) until you open League."),
		pad+16, y, 422, 18, instance)
	y += 26

	p.static(T("Carpeta de League of Legends", "League of Legends folder"), pad, y, 300, 18, instance)
	y += 22
	p.editDir = p.edit(pad, y, 300, 24, 0, idEditDir, instance)
	p.button(T("Buscar...", "Browse..."), pad+308, y, 70, 24, idBtnBrowse, instance, false)
	p.button(T("Detectar", "Detect"), pad+384, y, 70, 24, idBtnDetect, instance, false)
	y += 30
	p.lblDir = p.static("", pad, y, 438, 34, instance)
	y += 44

	p.static(T("Proveedor de los tips", "Tip provider"), pad, y, 300, 18, instance)
	y += 22
	p.combo = p.comboBox(pad, y, 300, 140, idComboProvider, instance)
	y += 36

	p.static(T("Modelo (opcional)", "Model (optional)"), pad, y, 300, 18, instance)
	y += 22
	p.editModel = p.edit(pad, y, 300, 24, 0, idEditModel, instance)
	y += 28
	p.lblModel = p.static("", pad, y, 438, 18, instance)
	y += 28

	p.static(T("Dirección del modelo local", "Local model address"), pad, y, 300, 18, instance)
	y += 22
	p.editEnd = p.edit(pad, y, 300, 24, 0, idEditEndpoint, instance)
	y += 28
	p.lblEnd = p.static("", pad, y, 438, 18, instance)
	y += 28

	p.static(T("API key", "API key"), pad, y, 300, 18, instance)
	y += 22
	p.editKey = p.edit(pad, y, 300, 24, esPassword, idEditKey, instance)
	p.btnDelKey = p.button(T("Borrar", "Delete"), pad+308, y, 70, 24, idBtnDeleteKey, instance, false)
	y += 30
	p.lblKey = p.static("", pad, y, 438, 34, instance)
	y += 46

	p.btnTest = p.button(T("Probar", "Test"), pad, y, 90, 28, idBtnTest, instance, false)
	p.button(T("Guardar", "Save"), pad+248, y, 100, 28, idBtnSave, instance, true)
	p.button(T("Cerrar", "Close"), pad+356, y, 100, 28, idBtnClose, instance, false)
}

// languages son las opciones del combo de idioma. El codigo vacio es el
// automatico, que es el default: lo normal es no tocar esto.
//
// Es una funcion y no una variable porque T tiene que correr cuando se abre la
// ventana, no cuando arranca el programa: ahi SetLang todavia no corrio.
// Español e English van sin traducir a proposito: un idioma se nombra en si
// mismo, para que lo reconozca quien no entiende el idioma actual.
func languages() []struct{ code, label string } {
	return []struct{ code, label string }{
		{"", T("Automático (el del cliente de LoL)", "Automatic (your League client's)")},
		{"es", "Español"},
		{"en", "English"},
	}
}

func (p *panel) fillValues() {
	// El arranque automatico sale del registro y no de config.json: ahi esta
	// la verdad de lo que Windows va a hacer. Ver internal/autostart. Si no se
	// puede leer, queda destildado, que es el estado seguro: prometer menos de
	// lo que pasa es mejor que prometer mas.
	if on, err := autostart.Enabled(); err == nil && on {
		procSendMessage.Call(uintptr(p.chkAuto), bmSetCheck, 1, 0)
	}

	setText(p.editDir, p.settings.LeagueDir)
	setText(p.editModel, p.settings.Model)
	setText(p.editEnd, p.settings.LocalEndpoint)

	actual := config.ProviderByID(p.settings.Provider)
	for i, provider := range config.Providers {
		procSendMessage.Call(uintptr(p.combo), cbAddString, 0,
			uintptr(unsafe.Pointer(utf16Ptr(providerLabel(provider)))))
		if provider.ID == actual.ID {
			procSendMessage.Call(uintptr(p.combo), cbSetCurSel, uintptr(i), 0)
		}
	}

	for i, lang := range languages() {
		procSendMessage.Call(uintptr(p.comboLang), cbAddString, 0,
			uintptr(unsafe.Pointer(utf16Ptr(lang.label))))
		if lang.code == p.settings.Language {
			procSendMessage.Call(uintptr(p.comboLang), cbSetCurSel, uintptr(i), 0)
		}
	}

	p.refreshDirStatus()
	p.refreshModelStatus()
	p.refreshEndpointStatus()
	p.refreshKeyStatus()
}

func (p *panel) loop() {
	var m msgW
	// La condicion mira destroyed y no solo el WM_QUIT: cuando la ventana se
	// abre desde la bandeja no hay WM_QUIT que la cierre, porque ese mensaje
	// terminaria tambien con la bandeja.
	for !p.destroyed {
		ret, _, _ := procGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(ret) <= 0 { // 0 = WM_QUIT, -1 = error
			break
		}
		// Hace funcionar Tab entre controles, Enter como Guardar y Escape como
		// Cerrar, sin escribir el manejo de teclado a mano.
		if handled, _, _ := procIsDialogMessage.Call(uintptr(p.hwnd), uintptr(unsafe.Pointer(&m))); handled != 0 {
			continue
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
	if p.font != 0 {
		procDeleteObject.Call(uintptr(p.font))
	}
}

func wndProc(hwnd syscall.Handle, message uint32, wparam, lparam uintptr) uintptr {
	switch message {
	case wmCommand:
		if current != nil {
			current.onCommand(wparam)
		}
		return 0
	case wmClose:
		procDestroyWindow.Call(uintptr(hwnd))
		return 0
	case wmDestroy:
		if current != nil && current.hwnd == hwnd {
			current.destroyed = true
			// Si la ventana se va a reabrir no hay que encolar WM_QUIT: ese
			// mensaje es del hilo, y el message loop de la ventana nueva lo
			// leeria y se cortaria antes de empezar.
			if current.standalone && !current.reopen {
				procPostQuitMessage.Call(0)
			}
		}
		return 0
	}
	ret, _, _ := procDefWindowProc.Call(uintptr(hwnd), uintptr(message), wparam, lparam)
	return ret
}

func (p *panel) onCommand(wparam uintptr) {
	id := int(wparam & 0xFFFF)
	notification := int(wparam >> 16 & 0xFFFF)

	switch id {
	case idBtnBrowse:
		if dir := p.pickFolder(); dir != "" {
			setText(p.editDir, dir)
			p.refreshDirStatus()
		}
	case idBtnDetect:
		if dir := detectLeagueDir(); dir != "" {
			setText(p.editDir, dir)
			p.refreshDirStatus()
		} else {
			p.box(T("No la encontré", "Couldn't find it"),
				T("No pude detectar la carpeta de LoL.\n\n"+
					"Probá con «Buscar...» y elegí la carpeta donde está LeagueClient.exe.",
					"I couldn't detect the League folder.\n\n"+
						"Use «Browse...» and pick the folder that contains LeagueClient.exe."), mbIconInfo)
		}
	case idComboProvider:
		if notification == cbnSelChange {
			p.refreshModelStatus()
			p.refreshEndpointStatus()
			p.refreshKeyStatus()
		}
	case idBtnTest:
		p.probe()
	case idBtnDeleteKey:
		p.deleteKey()
	case idBtnSave, idOK:
		p.save()
	case idBtnClose, idCancel:
		procDestroyWindow.Call(uintptr(p.hwnd))
	}
}

// providerLabel traduce el unico nombre de proveedor que no es un nombre
// propio. "Anthropic (Claude)" y "OpenAI" se llaman igual en los dos idiomas.
func providerLabel(provider config.Provider) string {
	if provider.ID == "local" {
		return T("Modelo local (nada sale de tu PC)", "Local model (nothing leaves your PC)")
	}
	return provider.Label
}

func (p *panel) selectedLanguage() string {
	index, _, _ := procSendMessage.Call(uintptr(p.comboLang), cbGetCurSel, 0, 0)
	options := languages()
	i := int(int32(index))
	if i < 0 || i >= len(options) {
		return ""
	}
	return options[i].code
}

func (p *panel) selectedProvider() config.Provider {
	index, _, _ := procSendMessage.Call(uintptr(p.combo), cbGetCurSel, 0, 0)
	i := int(int32(index))
	if i < 0 || i >= len(config.Providers) {
		return config.Providers[0]
	}
	return config.Providers[i]
}

func (p *panel) refreshDirStatus() {
	dir := strings.TrimSpace(textOf(p.editDir))

	switch {
	case dir == "":
		setText(p.lblDir, T("Vacío: LolTips va a autodetectar la carpeta.",
			"Empty: LolTips will detect the folder on its own."))
	default:
		if err := config.CheckLeagueDir(dir); err != nil {
			setText(p.lblDir, T("Ojo: ", "Careful: ")+err.Error())
		} else if config.HasLockfile(dir) {
			setText(p.lblDir, T("Carpeta válida. El cliente de LoL está abierto.",
				"Valid folder. The League client is open."))
		} else {
			setText(p.lblDir, T("Carpeta válida. El cliente está cerrado, por eso todavía no hay lockfile.",
				"Valid folder. The client is closed, so there's no lockfile yet."))
		}
	}
}

// refreshModelStatus explica qué pasa si el campo queda vacío, que es lo que
// nadie puede adivinar: con el modelo local se le pregunta al servidor qué
// tiene, y con un proveedor por internet hay un default elegido por ser el más
// rápido y barato.
func (p *panel) refreshModelStatus() {
	provider := p.selectedProvider()

	if strings.TrimSpace(textOf(p.editModel)) != "" {
		setText(p.lblModel, "")
		return
	}
	if porDefecto := llm.DefaultModelFor(provider.ID); porDefecto != "" {
		setText(p.lblModel, T("Vacío: se usa "+porDefecto+", el más rápido y barato.",
			"Empty: uses "+porDefecto+", the fastest and cheapest one."))
		return
	}
	setText(p.lblModel, T("Vacío: se le pregunta al servidor qué modelos tiene y se usa uno.",
		"Empty: asks the server which models it has and uses one."))
}

// probe prueba la configuración actual con una llamada de verdad.
//
// Usa la key que esté escrita en el campo, y si está vacío la que ya estaba
// guardada: así se puede probar una key antes de guardarla, que es el orden en
// que uno quiere hacer las cosas.
//
// La ventana se queda quieta mientras dura la llamada. Es deliberado: la
// alternativa es marshalar el resultado al hilo de la UI desde otra goroutine,
// y para algo que el usuario dispara a mano y dura unos segundos no vale la
// complejidad. Lo que sí hace falta es que el botón lo diga.
func (p *panel) probe() {
	provider := p.selectedProvider()

	key := strings.TrimSpace(textOf(p.editKey))
	if key == "" && provider.NeedsKey {
		if guardada, err := secrets.Get(secrets.Target(provider.ID)); err == nil {
			key = guardada
		}
	}
	if key != "" && provider.NeedsKey {
		if problema := keyMismatch(provider, key); problema != "" {
			p.box(T("Esa key no es de ese proveedor", "That key isn't from that provider"), problema, mbIconError)
			return
		}
	}

	settings := p.settings
	settings.Provider = provider.ID
	settings.Model = strings.TrimSpace(textOf(p.editModel))
	settings.LocalEndpoint = strings.TrimSpace(textOf(p.editEnd))

	setText(p.btnTest, T("Probando...", "Testing..."))
	enable(p.btnTest, false)
	procUpdateWindow.Call(uintptr(p.btnTest)) // repintar antes de bloquear

	ctx, cancel := context.WithTimeout(context.Background(), probeTimeout)
	defer cancel()
	err := llm.Probe(ctx, settings, key)

	setText(p.btnTest, T("Probar", "Test"))
	enable(p.btnTest, true)

	// Dos resultados posibles y nada mas: funciona o no. Si no funciona va el
	// error, que es lo unico accionable; si funciona, una linea. Que modelo
	// contesto y que escribio es informacion de desarrollo.
	if err != nil {
		p.box(T("No funcionó", "It didn't work"), err.Error(), mbIconError)
		return
	}
	p.box(T("Funciona", "It works"),
		T("La conexión con la IA funciona.", "The AI connection works."), mbIconInfo)
}

// refreshEndpointStatus explica a qué dirección se le va a hablar. Es necesario
// porque el usuario no tiene por qué saber en qué puerto escucha su modelo
// local: Ollama usa uno, LM Studio otro.
func (p *panel) refreshEndpointStatus() {
	provider := p.selectedProvider()

	if provider.NeedsKey {
		enable(p.editEnd, false)
		setText(p.lblEnd, T("Solo se usa con el modelo local.", "Only used with the local model."))
		return
	}
	enable(p.editEnd, true)

	endpoint := strings.TrimSpace(textOf(p.editEnd))
	if err := config.CheckLocalEndpoint(endpoint); err != nil {
		setText(p.lblEnd, T("Ojo: ", "Careful: ")+err.Error())
		return
	}
	if endpoint == "" {
		setText(p.lblEnd, T("Vacío: se usa "+config.DefaultLocalEndpoint+" (Ollama). LM Studio usa el 1234.",
			"Empty: uses "+config.DefaultLocalEndpoint+" (Ollama). LM Studio uses 1234."))
		return
	}
	setText(p.lblEnd, T("Se le van a pedir los tips a "+endpoint+".",
		"Tips will be requested from "+endpoint+"."))
}

func (p *panel) refreshKeyStatus() {
	provider := p.selectedProvider()

	if !provider.NeedsKey {
		setText(p.lblKey, T("Este proveedor no usa API key: nada sale de tu PC.",
			"This provider doesn't use an API key: nothing leaves your PC."))
		enable(p.editKey, false)
		enable(p.btnDelKey, false)
		return
	}
	enable(p.editKey, true)
	enable(p.btnDelKey, true)

	secret, err := secrets.Get(secrets.Target(provider.ID))
	switch {
	case errors.Is(err, secrets.ErrNotFound):
		setText(p.lblKey, T("No configurada. Se guarda en el Credential Manager de Windows, no en un archivo.",
			"Not set. It's stored in the Windows Credential Manager, not in a file."))
	case err != nil:
		setText(p.lblKey, T("No se pudo leer el Credential Manager: ",
			"Couldn't read the Credential Manager: ")+err.Error())
	case secrets.Hint(secret) != "":
		setText(p.lblKey, T("Configurada. Termina en "+secrets.Hint(secret)+".",
			"Set. It ends in "+secrets.Hint(secret)+"."))
	default:
		setText(p.lblKey, T("Configurada.", "Set."))
	}
}

func (p *panel) save() {
	dir := strings.TrimSpace(textOf(p.editDir))
	if dir != "" {
		if err := config.CheckLeagueDir(dir); err != nil {
			p.box(T("Esa carpeta no sirve", "That folder won't work"), err.Error(), mbIconError)
			return
		}
	}

	endpoint := strings.TrimSpace(textOf(p.editEnd))
	if err := config.CheckLocalEndpoint(endpoint); err != nil {
		p.box(T("Esa dirección no sirve", "That address won't work"), err.Error(), mbIconError)
		return
	}

	provider := p.selectedProvider()
	key := strings.TrimSpace(textOf(p.editKey))

	// Todas las validaciones antes de escribir nada: guardar a medias es peor
	// que no guardar.
	if key != "" && provider.NeedsKey {
		if problema := keyMismatch(provider, key); problema != "" {
			p.box(T("Esa key no es de ese proveedor", "That key isn't from that provider"), problema, mbIconError)
			return
		}
	}

	updated := p.settings
	updated.LeagueDir = dir
	updated.Provider = provider.ID
	updated.Model = strings.TrimSpace(textOf(p.editModel))
	updated.LocalEndpoint = endpoint
	updated.Language = p.selectedLanguage()
	if err := config.Save(updated); err != nil {
		p.box(T("No se pudo guardar", "Couldn't save"), err.Error(), mbIconError)
		return
	}
	languageChanged := updated.Language != p.settings.Language
	p.settings = updated

	// El arranque automatico no vive en config.json, asi que se aplica aparte.
	// Enable pisa lo que haya y Disable tolera que no haya nada, asi que no
	// hace falta leer antes. Un fallo se dice en vez de tragarselo: el usuario
	// tildo una casilla y tiene que saber si quedo puesta.
	var autoErr error
	if checked(p.chkAuto) {
		autoErr = autostart.Enable()
	} else {
		autoErr = autostart.Disable()
	}
	if autoErr != nil {
		p.box(T("No se pudo cambiar el arranque automático", "Couldn't change the startup setting"),
			autoErr.Error(), mbIconError)
		return
	}

	if key != "" {
		switch {
		case !provider.NeedsKey:
			p.box(T("Ese proveedor no usa API key", "That provider doesn't use an API key"),
				T("El modelo local no manda nada afuera, así que no necesita una key.",
					"The local model doesn't send anything out, so it needs no key."), mbIconInfo)
		default:
			if err := secrets.Set(secrets.Target(provider.ID), key); err != nil {
				p.box(T("No se pudo guardar la API key", "Couldn't save the API key"), err.Error(), mbIconError)
				return
			}
		}
		// Nunca la dejamos escrita en pantalla despues de guardarla.
		setText(p.editKey, "")
	}

	p.refreshDirStatus()
	p.refreshModelStatus()
	p.refreshEndpointStatus()
	p.refreshKeyStatus()

	// onSaved primero: es quien resuelve el idioma elegido (el automatico sale
	// del cliente de LoL o de Windows, que el panel no conoce) y llama a
	// SetLang. Asi la ventana que se recrea abajo ya sale en el idioma nuevo.
	if p.onSaved != nil {
		p.onSaved(p.settings)
	}
	// En `loltips -config` no hay onSaved y nadie mas va a llamar a SetLang,
	// asi que el panel aplica lo que puede resolver solo: un idioma elegido a
	// mano. El automatico sale igual, porque es el que ya estaba puesto.
	if p.settings.Language != "" {
		SetLang(p.settings.Language)
	}
	p.box(T("Listo", "Done"), T("Configuración guardada.", "Settings saved."), mbIconInfo)

	if languageChanged {
		p.reopen = true
		procDestroyWindow.Call(uintptr(p.hwnd))
	}
}

// keyMismatch detecta la confusion mas facil del panel: elegir un proveedor y
// pegar la key de otro.
//
// Vale la pena atajarlo acá porque el sintoma de no hacerlo aparece mucho
// despues y no se parece en nada a la causa: un 401 del proveedor cuando ya
// nadie se acuerda de lo que configuro. Paso de verdad durante el desarrollo.
//
// Los prefijos son publicos y estables. Si alguno cambia, el peor caso es que
// esta funcion deje de avisar, no que bloquee una key valida de su proveedor.
func keyMismatch(provider config.Provider, key string) string {
	switch {
	case provider.ID != "anthropic" && strings.HasPrefix(key, "sk-ant-"):
		return T("Esa key parece de Anthropic: empieza con «sk-ant-».\n\n"+
			"Elegí «Anthropic (Claude)» como proveedor y volvé a pegarla.",
			"That key looks like an Anthropic one: it starts with «sk-ant-».\n\n"+
				"Pick «Anthropic (Claude)» as the provider and paste it again.")
	case provider.ID != "openai" && strings.HasPrefix(key, "sk-proj-"):
		return T("Esa key parece de OpenAI: empieza con «sk-proj-».\n\n"+
			"Elegí «OpenAI» como proveedor y volvé a pegarla.",
			"That key looks like an OpenAI one: it starts with «sk-proj-».\n\n"+
				"Pick «OpenAI» as the provider and paste it again.")
	default:
		return ""
	}
}

func (p *panel) deleteKey() {
	provider := p.selectedProvider()

	err := secrets.Delete(secrets.Target(provider.ID))
	if err != nil && !errors.Is(err, secrets.ErrNotFound) {
		p.box(T("No se pudo borrar", "Couldn't delete it"), err.Error(), mbIconError)
		return
	}
	setText(p.editKey, "")
	p.refreshKeyStatus()
}

func (p *panel) pickFolder() string {
	display := make([]uint16, 260)
	info := browseInfoW{
		Owner:       p.hwnd,
		DisplayName: &display[0],
		Title: utf16Ptr(T("Elegí la carpeta donde está LeagueClient.exe",
			"Pick the folder that contains LeagueClient.exe")),
		Flags: bifReturnOnlyFSDirs | bifNewDialogStyle,
	}

	pidl, _, _ := procSHBrowseForFolder.Call(uintptr(unsafe.Pointer(&info)))
	if pidl == 0 {
		return "" // el usuario cancelo
	}
	defer procCoTaskMemFree.Call(pidl)

	buf := make([]uint16, 260)
	if ret, _, _ := procSHGetPathFromIDList.Call(pidl, uintptr(unsafe.Pointer(&buf[0]))); ret == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}

// detectLeagueDir reusa el descubrimiento que ya hace internal/lcu: primero
// busca un lockfile de verdad (el cliente esta abierto) y, si no hay ninguno,
// una carpeta que parezca una instalacion (el cliente esta cerrado).
func detectLeagueDir() string {
	candidates := lcu.CandidateLockfiles()

	for _, path := range candidates {
		if st, err := os.Stat(path); err == nil && !st.IsDir() && st.Size() > 0 {
			return filepath.Dir(path)
		}
	}
	for _, path := range candidates {
		dir := filepath.Dir(path)
		if config.CheckLeagueDir(dir) == nil {
			return dir
		}
	}
	return ""
}

// --- helpers de creacion de controles ---

func (p *panel) static(text string, x, y, w, h int, instance syscall.Handle) syscall.Handle {
	return p.control("STATIC", text, 0, x, y, w, h, 0, 0, instance)
}

func (p *panel) edit(x, y, w, h, extraStyle, id int, instance syscall.Handle) syscall.Handle {
	return p.control("EDIT", "", wsExClientEdge, x, y, w, h,
		uintptr(wsTabStop|esAutoHScroll|extraStyle), id, instance)
}

func (p *panel) button(text string, x, y, w, h, id int, instance syscall.Handle, isDefault bool) syscall.Handle {
	style := uintptr(wsTabStop)
	if isDefault {
		style |= bsDefPushButton
	}
	return p.control("BUTTON", text, 0, x, y, w, h, style, id, instance)
}

// checked lee el estado de una casilla. BST_CHECKED es 1.
//
// shortcut: refleja lo que le pedimos a Windows, no lo que Windows va a hacer.
// El Administrador de tareas desactiva el arranque escribiendo en otra clave
// (StartupApproved\Run) y dejando la nuestra puesta, asi que la casilla puede
// decir que si mientras Windows lo bloquea. Leer esa otra clave es el triple
// de codigo para un caso raro; si alguien reporta la confusion, se agrega.
func checked(h syscall.Handle) bool {
	state, _, _ := procSendMessage.Call(uintptr(h), bmGetCheck, 0, 0)
	return state == 1
}

func (p *panel) checkBox(text string, x, y, w, h, id int, instance syscall.Handle) syscall.Handle {
	return p.control("BUTTON", text, 0, x, y, w, h, uintptr(wsTabStop|bsAutoCheckBox), id, instance)
}

func (p *panel) comboBox(x, y, w, h, id int, instance syscall.Handle) syscall.Handle {
	return p.control("COMBOBOX", "", 0, x, y, w, h,
		uintptr(wsTabStop|cbsDropDownList|cbsHasStrings|wsVScroll), id, instance)
}

func (p *panel) control(class, text string, exStyle, x, y, w, h int, style uintptr, id int, instance syscall.Handle) syscall.Handle {
	hwnd, _, _ := procCreateWindowEx.Call(
		uintptr(exStyle),
		uintptr(unsafe.Pointer(utf16Ptr(class))),
		uintptr(unsafe.Pointer(utf16Ptr(text))),
		style|wsChild|wsVisible,
		uintptr(p.s(x)), uintptr(p.s(y)), uintptr(p.s(w)), uintptr(p.s(h)),
		uintptr(p.hwnd), uintptr(id), uintptr(instance), 0,
	)
	if hwnd != 0 && p.font != 0 {
		procSendMessage.Call(hwnd, wmSetFont, uintptr(p.font), 1)
	}
	return syscall.Handle(hwnd)
}

func (p *panel) createUIFont() syscall.Handle { return newUIFont(p.dpi) }

// newUIFont pide Segoe UI, que es la fuente de la interfaz de Windows desde
// Vista. Sin esto los controles salen con la fuente de sistema de los 90.
//
// Cada ventana se queda con la suya y la libera al cerrarse: compartir una
// sola seria mas eficiente, pero entonces cerrar una ventana romperia el texto
// de la otra.
func newUIFont(dpi int) syscall.Handle {
	height := int32(-12)
	if dpi > 0 {
		height = int32(-(12 * dpi / 96))
	}

	font, _, _ := procCreateFont.Call(
		uintptr(height), 0, 0, 0,
		400, // FW_NORMAL
		0, 0, 0,
		1, // DEFAULT_CHARSET
		0, 0,
		5, // CLEARTYPE_QUALITY
		0,
		uintptr(unsafe.Pointer(utf16Ptr("Segoe UI"))),
	)
	return syscall.Handle(font)
}

// s escala una medida pensada para 96 DPI a la pantalla real.
func (p *panel) s(n int) int {
	if p.dpi <= 0 {
		return n
	}
	return n * p.dpi / 96
}

func screenDPI() int {
	dc, _, _ := procGetDC.Call(0)
	if dc == 0 {
		return 96
	}
	defer procReleaseDC.Call(0, dc)

	dpi, _, _ := procGetDeviceCaps.Call(dc, logPixelsY)
	if dpi == 0 {
		return 96
	}
	return int(dpi)
}

func (p *panel) box(title, text string, icon int) {
	procMessageBox.Call(
		uintptr(p.hwnd),
		uintptr(unsafe.Pointer(utf16Ptr(text))),
		uintptr(unsafe.Pointer(utf16Ptr(title))),
		uintptr(icon),
	)
}

func setText(h syscall.Handle, text string) {
	if h == 0 {
		return
	}
	procSetWindowText.Call(uintptr(h), uintptr(unsafe.Pointer(utf16Ptr(text))))
}

func textOf(h syscall.Handle) string {
	if h == 0 {
		return ""
	}
	length, _, _ := procGetWindowTextLength.Call(uintptr(h))
	if length == 0 {
		return ""
	}
	buf := make([]uint16, int(length)+1)
	procGetWindowText.Call(uintptr(h), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return syscall.UTF16ToString(buf)
}

func enable(h syscall.Handle, on bool) {
	if h == 0 {
		return
	}
	var flag uintptr
	if on {
		flag = 1
	}
	procEnableWindow.Call(uintptr(h), flag)
}

func utf16Ptr(s string) *uint16 {
	ptr, err := syscall.UTF16PtrFromString(s)
	if err != nil {
		// Solo falla con un NUL embebido, y todas las cadenas de este paquete
		// son literales o rutas del sistema.
		return &[]uint16{0}[0]
	}
	return ptr
}

// ShowError muestra un cartel de error del sistema y bloquea hasta que lo
// cierren. Es el unico canal que queda cuando el programa se abrio con doble
// clic y no tiene consola donde escribir.
func ShowError(title, message string) { messageBox(title, message, mbIconError) }

// ShowWarning es lo mismo con icono de advertencia, para lo que hay que leer
// pero no impide seguir.
func ShowWarning(title, message string) { messageBox(title, message, mbIconWarning) }

func messageBox(title, message string, icon int) {
	procMessageBox.Call(
		0, // sin ventana dueña: puede no haber ninguna todavia
		uintptr(unsafe.Pointer(utf16Ptr(message))),
		uintptr(unsafe.Pointer(utf16Ptr(title))),
		uintptr(icon),
	)
}
