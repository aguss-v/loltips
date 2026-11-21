// Package ui es el panel de configuracion: una ventana nativa de Windows
// hecha con syscall sobre user32/comctl32, sin dependencias.
//
// Por que Win32 a mano y no un navegador embebido: el resto del rubro (Blitz,
// las apps de Overwolf, op.gg) renderiza su interfaz con un Chromium propio y
// paga 150-400 MB de RAM por eso. LolTips apunta a maquinas con pocos
// recursos, corriendo al lado de LoL, asi que la ventana pesa lo que pesa una
// ventana: unos pocos MB, sin procesos extra y sin instalador
// ([ADR 0008]).
//
// [ADR 0008]: docs/adr/0008-distribuir-un-solo-exe-sin-instalador.md
package ui

import (
	"errors"

	"github.com/aguss-v/loltips/internal/config"
)

// ErrUnsupported lo devuelven las plataformas sin implementacion. El paquete
// compila en todas para que el CI pueda correr en Linux.
var ErrUnsupported = errors.New("ui: la interfaz grafica solo existe en Windows")

// ShowError y ShowWarning muestran un cartel del sistema.
//
// Existen porque el binario de release no tiene consola: si alguien lo abre con
// doble clic y algo falla, escribir en stderr es escribir en el vacio. Un
// programa que no arranca y no dice nada es lo peor que le podemos dar a
// alguien que no sabe abrir una terminal.

// TipEntry es un tip ya listo para mostrar en la ventana.
//
// El paquete ui no importa internal/tips a proposito: recibe texto y se ocupa
// de dibujarlo. Asi la ventana no sabe nada de relaciones ni de fichas, y el
// motor de tips no sabe nada de Win32.
type TipEntry struct {
	Label string // "duo", "carril?", "jungla"
	Enemy string // nombre del campeon, en el idioma del cliente
	Text  string
}

// TrayHandlers son los avisos que la bandeja le manda al resto del programa.
// Vive aca y no en el archivo de Windows para que el stub de las otras
// plataformas pueda nombrarlo.
type TrayHandlers struct {
	// OnSettingsChanged se llama cuando el usuario guarda en el panel, para
	// que el watcher se reconecte con la configuracion nueva sin reiniciar.
	OnSettingsChanged func(config.Settings)

	// OnQuit se llama cuando el usuario elige Salir, antes de cerrar todo.
	OnQuit func()
}
