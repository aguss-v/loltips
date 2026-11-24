package ui

import "sync/atomic"

// Los textos de la interfaz salen de llamadas a [T], con las dos versiones
// escritas en el lugar donde se usan y no en un catalogo aparte.
//
// Con dos idiomas eso es lo mas barato y lo mas dificil de romper: no hay ids
// que mantener, no hay forma de dejar una clave sin traducir, y al leer el
// codigo se ve exactamente lo que va a decir la pantalla. Un catalogo con ids
// recien se paga cuando los textos se repiten o cuando los traduce alguien que
// no toca el codigo, y no es el caso.
//
// shortcut: solo español e inglés; con un tercer idioma esto pasa a ser un
// map[Lang]string por texto y T deja de alcanzar.

// spanish es el idioma de la interfaz. Lo escribe [SetLang] desde el hilo
// principal y lo leen las ventanas desde el suyo, de ahi el atomic.
var spanish atomic.Bool

// SetLang fija el idioma de la interfaz a partir de un codigo ya resuelto
// ("es", "en"). Cualquier otra cosa cae en ingles, igual que el motor de tips.
//
// Se puede llamar en cualquier momento: los menues de la bandeja y el contenido
// de la ventana de tips se arman cada vez que se muestran, asi que el cambio se
// ve enseguida. El panel de configuracion, que ya tiene sus etiquetas creadas,
// se reabre solo cuando el idioma cambia desde ahi.
func SetLang(code string) { spanish.Store(code == "es") }

// T elige la version del texto que corresponde al idioma actual.
func T(es, en string) string {
	if spanish.Load() {
		return es
	}
	return en
}

// appVersion la escribe [SetVersion] al arrancar y la lee la bandeja cuando
// arma su menu, desde otro hilo: de ahi el atomic, igual que el idioma.
var appVersion atomic.Value

// SetVersion fija la version que muestra el menu de la bandeja. El numero lo
// inyecta el linker en cmd/loltips, asi que este paquete no tiene de donde
// sacarlo solo.
//
// Existe para que alguien que reporta un bug pueda decir que version tiene sin
// abrir una terminal: el publico de esto no corre -version.
func SetVersion(v string) { appVersion.Store(v) }

// Version devuelve lo que fijo [SetVersion], o "dev" si nadie la fijo.
func Version() string {
	v, _ := appVersion.Load().(string)
	if v == "" {
		return "dev"
	}
	return v
}
