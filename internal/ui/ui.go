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

	// ChampionID y Icon son la miniatura del campeon: el id es la clave de la
	// cache, y el icono el PNG que da el cliente de LoL. Puede faltar, y
	// entonces la tarjeta va sin miniatura.
	//
	// Llegan como bytes y no como un handle de Windows para que el paquete de
	// tips no tenga que saber nada de GDI, y para que el stub de las otras
	// plataformas compile igual.
	ChampionID int
	Icon       []byte
}

// TipsView es todo lo que la ventana de tips tiene que mostrar.
//
// Es un struct y no cuatro parametros porque crece: la ventana se dibuja
// entera a partir de esto, y asi agregar algo no cambia la firma ni obliga a
// tocar los tres lugares que la llaman.
type TipsView struct {
	Title   string
	Entries []TipEntry

	// Roles dibuja una fila de botones para elegir tu carril, arriba de los
	// tips. Va vacia cuando el cliente de LoL ya dijo el rol, que es el caso
	// normal en ranked y draft: ahi no hay nada que preguntar.
	//
	// Existe para los modos que no asignan posiciones —blind, personalizadas—
	// donde el rol no se puede deducir del campeon sin equivocarse: alguien
	// puede estar jugando un campeon en un carril que no es el suyo, y es
	// justo ahi donde los tips importan.
	Roles []string

	// Analysis es la lectura de la partida que escribio el modelo, si hay uno
	// configurado. Va en una tarjeta aparte y marcada, porque es lo unico de
	// la pantalla que es una opinion y no un dato verificado.
	Analysis []string

	// Selected es el indice elegido en Roles, o -1 si todavia ninguno.
	Selected int

	// OnRole lo llama la ventana cuando se aprieta un boton. Corre en el hilo
	// de la UI, asi que no puede bloquear.
	OnRole func(int)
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
