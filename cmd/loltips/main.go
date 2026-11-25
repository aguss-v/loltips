// Command loltips detecta la pantalla de seleccion de campeones en el cliente
// de League of Legends e imprime los campeones de la partida con sus roles.
//
// Uso:
//
//	loltips                 # corre en la bandeja, junto al reloj, sin consola
//	loltips -console        # en primer plano, con la tabla por consola
//	loltips -config         # abre el panel de configuracion
//	loltips -once           # imprime el estado actual y sale
//	loltips -paths          # diagnostico: donde busca el lockfile
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"sync"
	"text/tabwriter"
	"time"

	"github.com/aguss-v/loltips/internal/config"
	"github.com/aguss-v/loltips/internal/lcu"
	"github.com/aguss-v/loltips/internal/llm"
	"github.com/aguss-v/loltips/internal/tips"
	"github.com/aguss-v/loltips/internal/ui"
)

// version la inyecta el linker en los builds de release, con el tag de git.
// Ver .github/workflows/release.yml. En un build local vale "dev".
var version = "dev"

func main() {
	// Antes que nada, porque de esto depende que lo que sigue se vea. Sin
	// consola, los errores van a un cartel: el binario de release es del
	// subsistema GUI y escribir en stderr seria escribir en el vacio.
	hasConsole := attachParentConsole()

	var (
		showVersion    = flag.Bool("version", false, "imprime la version y termina")
		activeInterval = flag.Duration("interval", time.Second, "intervalo de refresco durante champ select")
		idleInterval   = flag.Duration("idle-interval", 3*time.Second, "intervalo de sondeo fuera de champ select")
		once           = flag.Bool("once", false, "imprime el estado actual una vez y termina")
		showPaths      = flag.Bool("paths", false, "lista las rutas donde se busca el lockfile y termina")
		showConfig     = flag.Bool("config", false, "abre el panel de configuracion y termina")
		consoleMode    = flag.Bool("console", false, "corre en primer plano con la tabla por consola, en vez del icono en la bandeja")
		skipCertCheck  = flag.Bool("skip-cert-check", false,
			"no verificar el certificado del cliente de LoL (solo si Riot roto su certificado y la app dejo de conectar)")
	)
	flag.Parse()

	if *showVersion {
		fmt.Printf("loltips %s\n", version)
		return
	}

	// La configuracion no es critica para arrancar: si el archivo esta roto,
	// avisamos y seguimos con autodeteccion en vez de no abrir.
	settings, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "aviso: %v\n", err)
	}

	// El idioma de la interfaz, antes de que haya algo que mostrar. Al conectar
	// se vuelve a resolver con el idioma del cliente de LoL, que es el que mas
	// sabe; esto es lo que se puede saber sin el cliente abierto.
	ui.SetLang(string(tips.ResolveLang(settings.Language, tips.SystemLanguage())))
	ui.SetVersion(version)

	if *showPaths {
		printLockfilePaths(os.Stdout, settings.LeagueDir)
		return
	}

	if *showConfig {
		if err := ui.ShowSettings(); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	var opts []lcu.Option
	if *skipCertCheck {
		opts = append(opts, lcu.SkipCertificateCheck())
		// El aviso dice que se arriesga, no solo que algo se desactivo: con la
		// verificacion apagada, LolTips no puede distinguir al cliente de LoL
		// de cualquier otro proceso que haya tomado ese puerto, y le manda el
		// token de la LCU igual.
		aviso := ui.T(
			"Sin la verificacion del certificado, LolTips no puede saber si del otro lado "+
				"esta el cliente de LoL o cualquier otro programa de tu PC que haya tomado ese puerto, "+
				"y le manda el token de la LCU igual. Quien reciba ese token puede usar tu cuenta desde "+
				"el cliente mientras lo tengas abierto.\n\n"+
				"Usalo solo si Riot cambio su certificado y LolTips dejo de conectar.\n"+
				"La conexion sigue restringida a 127.0.0.1.",
			"Without certificate verification, LolTips can't tell whether the other end is the "+
				"League client or any other program on your PC that took that port, and it sends "+
				"the LCU token anyway. Whoever receives that token can use your account from the "+
				"client while you have it open.\n\n"+
				"Only use it if Riot changed their certificate and LolTips stopped connecting.\n"+
				"The connection is still restricted to 127.0.0.1.")

		fmt.Println(ui.T("AVISO: -skip-cert-check desactiva la verificacion del certificado.",
			"WARNING: -skip-cert-check turns off certificate verification."))
		fmt.Println(aviso)
		// Sin consola ese aviso no se ve en ningun lado, y es justo el que no
		// puede pasar desapercibido.
		if !hasConsole {
			ui.ShowWarning(ui.T("LolTips: verificación de certificado desactivada",
				"LolTips: certificate verification is off"), aviso)
		}
	}

	// Ctrl+C cancela el contexto y el apagado baja ordenado por los defer.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	cfg := lcu.WatchConfig{IdleInterval: *idleInterval, ActiveInterval: *activeInterval}

	switch {
	case *once:
		err = runOnce(ctx, settings, opts)
	case *consoleMode:
		err = runForever(ctx, cfg, settings, opts)
	default:
		// El default es la bandeja: es como lo va a usar la gente, con doble
		// clic y sin ventana negra.
		err = runTray(ctx, cfg, settings, opts)
	}

	switch {
	case err == nil, errors.Is(err, context.Canceled):
		fmt.Println(ui.T("\nChau.", "\nBye."))
	default:
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		if !hasConsole {
			ui.ShowError(ui.T("LolTips no pudo arrancar", "LolTips couldn't start"), err.Error())
		}
		os.Exit(1)
	}
}

// connect hace el camino completo: lockfile -> credenciales -> cliente, y
// verifica con un request real que la conexion funciona.
// Prueba TODOS los lockfiles que aparecen, en orden de prioridad, hasta que uno
// responda. Quedarse con el primero que parsea no alcanza: cada PC es un mundo
// aparte y es normal encontrar un lockfile de una instalacion vieja, de otra
// unidad, o uno que quedo de un cliente que murio sin borrarlo. El unico que
// vale es el que contesta.
func connect(ctx context.Context, leagueDir string, opts []lcu.Option) (*lcu.Client, error) {
	candidatos, err := lcu.DiscoverAll(leagueDir)
	if err != nil {
		return nil, err
	}

	var (
		fallos        []string
		hayCert       bool
		soloObsoletos = true
	)

	for _, creds := range candidatos {
		// Request de prueba: que el lockfile exista no prueba que el cliente
		// este corriendo. Si murio de forma abrupta, el archivo sigue ahi con
		// un puerto muerto.
		client, err := lcu.NewClient(creds, opts...)
		if err == nil {
			_, err = client.GameflowPhase(ctx)
		}
		if err == nil {
			// Logueamos puerto y ruta, NUNCA el token. El String() de
			// Credentials lo redacta, pero igual elegimos explicitamente que
			// mostrar.
			fmt.Printf("Conectado a la LCU en 127.0.0.1:%d  (lockfile: %s)\n", creds.Port, creds.LockfilePath)
			ui.SetTrayStatus(ui.T("LolTips - conectado al cliente de LoL",
				"LolTips - connected to the League client"))
			return client, nil
		}
		// Ctrl+C no es un candidato fallido: hay que salir ya.
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}

		if errors.Is(err, lcu.ErrCertificate) {
			hayCert = true
		}
		if !errors.Is(err, lcu.ErrStaleLockfile) {
			soloObsoletos = false
		}
		fallos = append(fallos, fmt.Sprintf("  %s (PID %d, puerto %d): %s",
			creds.LockfilePath, creds.PID, creds.Port, motivo(err)))
	}

	msg := fmt.Sprintf("ningun lockfile respondio (probe %d):\n%s", len(fallos), strings.Join(fallos, "\n"))
	switch {
	case hayCert:
		msg += "\n  Si Riot cambio su certificado, actualiza LolTips; para conectar igual: -skip-cert-check"
	case soloObsoletos:
		msg += "\n  Abri el cliente de LoL: al arrancar reescribe el lockfile con un puerto y token nuevos"
	}
	return nil, errors.New(msg)
}

// motivo traduce el error de un candidato a una linea corta, para que el
// listado de fallos se lea de un saque.
func motivo(err error) string {
	switch {
	case errors.Is(err, lcu.ErrStaleLockfile):
		return "obsoleto, nadie escucha en ese puerto"
	case errors.Is(err, lcu.ErrCertificate):
		return "lo que escucha ahi no presento un certificado de Riot"
	case errors.Is(err, lcu.ErrUnauthorized):
		return "token rechazado (el lockfile quedo viejo)"
	default:
		return err.Error()
	}
}

// runOnce es el modo de verificacion rapida.
func runOnce(ctx context.Context, settings config.Settings, opts []lcu.Option) error {
	client, err := connect(ctx, settings.LeagueDir, opts)
	if err != nil {
		return err
	}
	lang := resolveLang(ctx, client, settings)
	ui.SetLang(string(lang))

	phase, err := client.GameflowPhase(ctx)
	if err != nil {
		return err
	}
	fmt.Printf(ui.T("Fase actual: %s\n", "Current phase: %s\n"), phase)

	if phase != lcu.PhaseChampSelect {
		fmt.Println(ui.T("No estas en champ select; no hay campeones para mostrar.",
			"You're not in champion select; there are no champions to show."))
		return nil
	}

	session, err := client.ChampSelectSession(ctx)
	if err != nil {
		return err
	}
	catalog, err := client.ChampionCatalog(ctx)
	if err != nil {
		return err
	}

	view := lcu.BuildView(session, catalog)
	if mode, err := client.Mode(ctx); err == nil {
		view.Mode = mode
	}
	client.FillRatings(ctx, view)
	printView(os.Stdout, view, lang)
	return nil
}

// resolveLang decide en que idioma van los tips: lo que el usuario eligio a
// mano, si no el idioma del cliente de LoL, y si no el de Windows.
//
// El del cliente le gana al del sistema a proposito: si alguien juega con el
// juego en ingles, los nombres de campeon que ve en pantalla son los ingleses,
// y un tip en espaniol hablando de "Nunu y Willump" no le sirve.
func resolveLang(ctx context.Context, client *lcu.Client, settings config.Settings) tips.Lang {
	return tips.ResolveLang(settings.Language, client.Locale(ctx), tips.SystemLanguage())
}

// runForever mantiene el watcher vivo a traves de reinicios del cliente de
// LoL. Toda la logica de reconexion vive aca, no dentro del paquete lcu.
func runForever(ctx context.Context, cfg lcu.WatchConfig, settings config.Settings, opts []lcu.Option) error {
	const retryDelay = 3 * time.Second
	warned := false

	// last es la ultima champ select vista, y sobrevive a propósito al final de
	// la selección: los tips tienen que seguir estando durante la pantalla de
	// carga y la partida, por si hay que volver a mirarlos. Se descarta solo
	// cuando empieza otra selección o cuando se vuelve al lobby.
	//
	// Vive afuera del for para que tambien sobreviva a una reconexión con el
	// cliente de LoL.
	var (
		last *lcu.ChampSelectView

		// currentPhase lo escribe OnPhase, que el watcher llama ANTES de
		// OnChampSelectEnd. Asi sabemos si la selección terminó porque arrancó
		// la partida o porque alguien la canceló, sin hacer otro request.
		currentPhase lcu.GameflowPhase
	)

	// El reescritor de tips con IA. Si no hay proveedor configurado queda en
	// nil y todo sigue funcionando con los tips deterministas: es el camino
	// normal, no un error.
	upgrader := &tipUpgrader{parent: ctx}
	defer upgrader.stop()

	if rewriter, err := llm.New(settings); err == nil {
		upgrader.client = rewriter
		fmt.Printf(ui.T("Tips con IA: %s\n", "AI tips: %s\n"), rewriter.Name())
	} else if !errors.Is(err, llm.ErrNoProvider) {
		// Una key ilegible si merece un aviso; que no haya proveedor, no.
		fmt.Printf(ui.T("Tips con IA desactivados: %v\n", "AI tips are off: %v\n"), err)
	}

	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		client, err := connect(ctx, settings.LeagueDir, opts)
		if err != nil {
			if errors.Is(err, context.Canceled) {
				return err
			}
			if !warned {
				// Solo una vez: si el cliente esta cerrado no tiene sentido
				// escribir la misma linea cada 3 segundos.
				fmt.Printf(ui.T("Esperando el cliente de LoL... (%v)\n",
					"Waiting for the League client... (%v)\n"), err)
				ui.SetTrayStatus(ui.T("LolTips - esperando el cliente de LoL",
					"LolTips - waiting for the League client"))
				warned = true
			}
			if !sleepCtx(ctx, retryDelay) {
				return ctx.Err()
			}
			continue
		}
		warned = false
		lang := resolveLang(ctx, client, settings)
		// Ahora que hay cliente, la interfaz habla el mismo idioma que los
		// tips: si alguien juega en ingles con Windows en castellano, el
		// idioma que importa es el del juego que esta mirando.
		ui.SetLang(string(lang))

		// elegido es el carril que el usuario marcó a mano, para los modos que
		// no asignan roles. Lo escribe el hilo de la ventana y lo lee este, de
		// ahi que tenga su propio mutex adentro.
		elegido := &rolePick{}

		// render muestra una champ select en los tres lados: consola, ventana
		// y bandeja. Es una variable y no una funcion suelta porque se pasa a
		// si misma a la ventana: los botones de rol rehacen los tips con el
		// carril elegido, que es volver a renderizar la misma vista.
		var render func(*lcu.ChampSelectView)
		render = func(v *lcu.ChampSelectView) {
			elegido.aplicar(v)
			advice := tips.Advise(v, lang)

			// Lo que la IA ya reescribio antes va de entrada, sin esperar ni
			// volver a pedirlo.
			req := llmRequest(v, lang, advice)
			advice = upgrader.conLoYaReescrito(req, advice)

			// Primero lo determinista, siempre. La IA viene despues y solo si
			// llega: nunca se espera por ella para mostrar algo.
			huella := huellaComposicion(v)

			printView(os.Stdout, v, lang)
			ui.ShowTips(tipsViewFor(v, advice, elegido, render, upgrader.lecturaActual(huella)))
			ui.SetTrayStatus(trayLine(v))

			// Y solo se le pide algo con la composicion enemiga completa.
			//
			// Mientras los picks van llegando, los tips cambian en cada uno:
			// pedir una reescritura por pick es gastar llamadas en textos que
			// en diez segundos ya no van a estar en pantalla. Los tips
			// deterministas se ven igual desde el primer pick.
			if !composicionCompleta(v) {
				return
			}
			upgrader.schedule(llmRequest(v, lang, advice), func(lines []string) {
				mejorados := withLines(advice, lines)
				ui.ShowTips(tipsViewFor(v, mejorados, elegido, render, upgrader.lecturaActual(huella)))
				printTips(os.Stdout, ui.T("TIPS (reescritos con IA)", "TIPS (rewritten by AI)"), mejorados)
			})

			// Y la lectura de la partida, que es otra pregunta: no "decime
			// mejor esto" sino "con esta composicion enfrente, como se juega".
			upgrader.analizar(analysisRequest(v, lang), huella, func(lineas []string) {
				ui.ShowTips(tipsViewFor(v, advice, elegido, render, upgrader.lecturaActual(huella)))
				fmt.Println()
				fmt.Println("  " + ui.T("LECTURA DE LA PARTIDA (IA)", "GAME READ (AI)"))
				for _, l := range lineas {
					for _, linea := range wrap("  - ", asciiFold(l), consoleWidth) {
						fmt.Println(linea)
					}
				}
			})
		}

		handlers := lcu.Handlers{
			OnPhase: func(prev, curr lcu.GameflowPhase) {
				currentPhase = curr
				fmt.Printf("[%s] fase: %s\n", time.Now().Format("15:04:05"), curr)

				// Mientras la partida siga viva, el tooltip sigue mostrando el
				// matchup y no la fase: la idea es que los tips no se vayan.
				if gameRunning(curr) && last != nil {
					ui.SetTrayStatus(trayLine(last))
					return
				}
				if !gameRunning(curr) {
					last = nil // volvimos al lobby: esos tips ya no sirven
					// Y el carril elegido a mano tampoco: en la proxima
					// partida podes jugar otra cosa.
					elegido.set(lcu.PosUnknown)
				}
				ui.SetTrayStatus("LolTips - " + string(curr))
			},
			OnChampSelect: func(v *lcu.ChampSelectView) {
				// Los numeros con los que Riot describe a cada campeon. Van
				// antes de Advise porque son la base de los tips de los ~140
				// campeones sin ficha. Si el cliente no contesta, quedan en
				// cero y los tips degradan solos.
				client.FillRatings(ctx, v)
				client.FillIcons(ctx, v)

				last = v
				render(v)
			},
			OnChampSelectEnd: func() {
				if last == nil {
					return
				}
				// Si no arrancó la partida fue un dodge: ahi si no hay nada
				// que conservar.
				if !gameRunning(currentPhase) {
					fmt.Println("Selección cancelada.")
					ui.SetTrayStatus(ui.T("LolTips - esperando la próxima partida",
						"LolTips - waiting for the next game"))
					last = nil
					elegido.set(lcu.PosUnknown)
					return
				}

				// La partida arrancó: reimprimimos la vista para que los tips
				// queden al final de la pantalla y no enterrados bajo las
				// lineas de fase que vienen despues.
				fmt.Println("\nLa partida arrancó. Los tips de este matchup quedan acá:")
				printView(os.Stdout, last, lang)
				ui.SetTrayStatus(trayLine(last))
			},
		}

		err = client.Watch(ctx, cfg, handlers)
		switch {
		case err == nil, errors.Is(err, context.Canceled):
			return err
		default:
			// Caso tipico: cerraste el cliente de LoL. Volvemos a descubrir el
			// lockfile, porque el puerto y el token cambian en cada arranque.
			upgrader.stop() // no reescribir tips de una partida que ya murio
			fmt.Printf("Conexion perdida (%v). Reintentando...\n", err)
			if !sleepCtx(ctx, retryDelay) {
				return ctx.Err()
			}
		}
	}
}

// runTray corre el watcher en una goroutine y la bandeja en la goroutine
// principal.
//
// El reparto no es negociable: Windows exige que el message loop corra en el
// hilo que creo la ventana, y el watcher es el que se bloquea esperando a la
// red. Al reves, un request lento congelaria el menu del icono.
func runTray(ctx context.Context, cfg lcu.WatchConfig, settings config.Settings, opts []lcu.Option) error {
	ctx, stop := context.WithCancel(ctx)
	defer stop()

	reload := make(chan config.Settings)
	go superviseWatcher(ctx, cfg, settings, opts, reload)

	return ui.RunTray(ui.TrayHandlers{
		// Se llama desde el hilo de la UI, asi que no puede bloquear: si
		// bloqueara, se congelaria la ventana que acaba de guardar.
		OnSettingsChanged: func(s config.Settings) {
			// SetLang es un store atomico, asi que no bloquea el hilo de la
			// UI. Sin el idioma del cliente de LoL, que se resuelve recien al
			// reconectar: lo que importa es que el panel que acaba de guardar
			// se reabra ya traducido.
			ui.SetLang(string(tips.ResolveLang(s.Language, tips.SystemLanguage())))

			go func() {
				select {
				case reload <- s:
				case <-ctx.Done():
				}
			}()
		},
		OnQuit: stop,
	})
}

// superviseWatcher mantiene un watcher corriendo y lo reinicia cuando cambia la
// configuracion.
//
// Reinicio completo y no un ajuste en caliente: si cambio la carpeta de LoL hay
// que volver a descubrir el lockfile desde cero, y el puerto y el token son
// distintos en cada arranque del cliente. Cortar y arrancar de nuevo es mas
// simple que mutar un cliente vivo, y pasa una vez por cada vez que alguien
// toca Guardar.
func superviseWatcher(ctx context.Context, cfg lcu.WatchConfig, settings config.Settings, opts []lcu.Option, reload <-chan config.Settings) {
	for {
		runCtx, cancel := context.WithCancel(ctx)
		done := make(chan struct{})

		go func(current config.Settings) {
			defer close(done)
			if err := runForever(runCtx, cfg, current, opts); err != nil && runCtx.Err() == nil {
				ui.SetTrayStatus("LolTips - error: " + err.Error())
			}
		}(settings)

		select {
		case <-ctx.Done():
			cancel()
			<-done
			return

		case nuevas := <-reload:
			settings = nuevas
			cancel()
			<-done // que termine de cortar antes de arrancar el siguiente
			ui.SetTrayStatus(ui.T("LolTips - aplicando la configuración nueva",
				"LolTips - applying the new settings"))
		}
	}
}

// sleepCtx espera d o hasta que se cancele el contexto. Devuelve false si se
// cancelo.
func sleepCtx(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

// printView imprime la tabla de la partida. Usamos solo ASCII porque la
// consola de Windows no siempre esta en UTF-8 y los caracteres de caja
// terminan como basura.
func printView(w io.Writer, v *lcu.ChampSelectView, lang tips.Lang) {
	if v == nil {
		return
	}

	title := " CHAMP SELECT"
	if v.Mode.Label != "" {
		title += " - " + asciiFold(v.Mode.Label)
	}
	if v.TimerPhase != "" {
		title += " - " + v.TimerPhase
	}
	if v.TimeLeft > 0 {
		title += fmt.Sprintf(ui.T(" - quedan %ds", " - %ds left"), int(v.TimeLeft.Seconds()))
	}

	fmt.Fprintln(w)
	fmt.Fprintln(w, strings.Repeat("=", consoleWidth))
	fmt.Fprintln(w, title)
	fmt.Fprintln(w, strings.Repeat("=", consoleWidth))

	tw := tabwriter.NewWriter(w, 0, 2, 2, ' ', 0)
	fmt.Fprintln(tw, ui.T("  ROL\tTU EQUIPO\t\tENEMIGO\tROL", "  ROLE\tYOUR TEAM\t\tENEMY\tROLE"))
	fmt.Fprintln(tw, ui.T("  ---\t---------\t\t-------\t---", "  ----\t---------\t\t-----\t----"))

	rows := max(len(v.Allies), len(v.Enemies))

	for i := 0; i < rows; i++ {
		allyRole, allyName, mark := "", "-", ""
		if i < len(v.Allies) {
			a := v.Allies[i]
			allyRole, allyName = a.Position.Short(), asciiFold(a.Display())
			if a.IsLocalPlayer {
				mark = ui.T("<- VOS", "<- YOU")
			}
		}
		enemyRole, enemyName := "", "-"
		if i < len(v.Enemies) {
			e := v.Enemies[i]
			enemyRole, enemyName = e.Position.Short(), asciiFold(e.Display())
		}
		fmt.Fprintf(tw, "  %s\t%s\t%s\t%s\t%s\n", allyRole, allyName, mark, enemyName, enemyRole)
	}
	tw.Flush()

	if v.You != nil && v.You.Known() {
		// El carril solo si lo sabemos: donde no se asignan roles, un
		// "Vos: Vayne en ?" no informa nada y parece roto.
		if v.You.Position != lcu.PosUnknown {
			fmt.Fprintf(w, ui.T("\n  Vos: %s en %s\n", "\n  You: %s in %s\n"),
				asciiFold(v.You.Display()), v.You.Position.Short())
		} else {
			fmt.Fprintf(w, ui.T("\n  Vos: %s\n", "\n  You: %s\n"), asciiFold(v.You.Display()))
		}
	}

	printTips(w, "TIPS", tips.Advise(v, lang))

	// Avisos segun el modo, para que lo que falta no parezca un bug.
	switch {
	case !v.RolesAssigned:
		fmt.Fprintln(w, ui.T("  Nota: esta partida no asigna roles (personalizada, Practice Tool, ARAM o blind).",
			"  Note: this mode doesn't assign roles (custom, Practice Tool, ARAM or blind pick)."))
	default:
		fmt.Fprintln(w, ui.T("  Nota: la LCU no revela los roles del equipo enemigo.",
			"  Note: the LCU doesn't reveal the enemy team's roles."))
	}
	if len(v.Enemies) == 0 {
		fmt.Fprintln(w, ui.T("  Nota: todavia no hay oponentes en esta pantalla; en Practice Tool y partidas",
			"  Note: there are no opponents on this screen yet; in Practice Tool and bot"))
		fmt.Fprintln(w, ui.T("        con bots se agregan al entrar a la partida.",
			"        games they're added once the game starts."))
	}
}

// wrap corta text en lineas que no pasen de width, poniendo prefix en la
// primera y una sangria del mismo largo en las siguientes. Sin esto un tip de
// dos renglones se ve como un chorizo cortado al azar por la terminal.
func wrap(prefix, text string, width int) []string {
	indent := strings.Repeat(" ", len(prefix))

	var (
		lines   []string
		current = prefix
		empty   = true // la linea actual todavia no tiene ninguna palabra
	)
	for _, word := range strings.Fields(text) {
		switch {
		case empty:
			current += word
			empty = false
		case len(current)+1+len(word) <= width:
			current += " " + word
		default:
			lines = append(lines, current)
			current = indent + word
		}
	}
	if !empty {
		lines = append(lines, current)
	}
	return lines
}

// asciiFolder saca acentos y enies.
//
// Los textos de los tips y los nombres de campeon estan en castellano
// correcto, porque van a una UI y a prompts de LLM. La consola de Windows, en
// cambio, no siempre esta en UTF-8, y ahi un "daño" sale como basura. Asi que
// el que degrada es quien imprime, no el dato.
var asciiFolder = strings.NewReplacer(
	"á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n",
	"Á", "A", "É", "E", "Í", "I", "Ó", "O", "Ú", "U", "Ü", "U", "Ñ", "N",
	"¿", "", "¡", "", "°", "", "“", "\"", "”", "\"", "—", "-",
)

func asciiFold(s string) string { return asciiFolder.Replace(s) }

// adviceLabel es la etiqueta de un tip. El "?" dice que el rol del enemigo es
// una conjetura, igual que la columna de roles de la tabla: se juega en varios
// carriles y la LCU no dijo cual.
func adviceLabel(a tips.Advice) string {
	if a.Uncertain {
		return a.Label + "?"
	}
	return a.Label
}

// windowTitleFor y entriesFrom son lo que la ventana de tips necesita, y se
// usan por separado: el titulo se arma una vez y las entradas se rehacen
// cuando llega la reescritura con IA.
//
// Van sin asciiFold, al contrario que la consola: la ventana es UTF-16 y los
// acentos y las enies salen bien.
// analysisRequest arma la composicion que se le manda al modelo para la
// lectura de la partida.
//
// Lo que va: nombres de campeon, roles cuando los hay, y los numeros que da el
// cliente. Lo que no: absolutamente nada mas. Igual que el resto del paquete
// llm, no hay donde meter un dato de una persona porque nunca se cargo
// ninguno (ADR 0004 y 0018).
func analysisRequest(v *lcu.ChampSelectView, lang tips.Lang) llm.AnalysisRequest {
	req := llm.AnalysisRequest{Lang: string(lang)}
	if v == nil {
		return req
	}
	if v.You != nil && v.You.Known() {
		req.MyChamp = v.You.ChampionName
		if v.You.Position != lcu.PosUnknown {
			req.MyRole = v.You.Position.Short()
		}
	}
	req.Allies = champsFor(v.Allies)
	req.Enemies = champsFor(v.Enemies)
	return req
}

func champsFor(slots []lcu.Slot) []llm.Champ {
	out := make([]llm.Champ, 0, len(slots))
	for _, s := range slots {
		if !s.Known() || s.ChampionName == "" {
			continue
		}
		c := llm.Champ{
			Name:       s.ChampionName,
			Damage:     s.Ratings.Damage,
			Durability: s.Ratings.Durability,
			CrowdCtl:   s.Ratings.CrowdControl,
			Mobility:   s.Ratings.Mobility,
			DamageType: s.Ratings.DamageType,
		}
		if s.Position != lcu.PosUnknown {
			c.Role = s.Position.Short()
		}
		out = append(out, c)
	}
	return out
}

// huellaComposicion identifica QUIENES juegan esta partida y en que carril, y
// nada mas.
//
// Es a proposito mas pobre que [lcu.ChampSelectView.Fingerprint], que ademas
// incluye la fase del timer y quien ya bloqueo su pick porque sirve para saber
// si hay que volver a dibujar. Para la lectura de la IA eso es ruido caro: una
// vez que estan los diez campeones, pasar de "elegido" a "bloqueado" y despues
// a FINALIZATION no cambia en nada como se juega la partida, pero cambiaba la
// huella y disparaba otra llamada al modelo en cada paso. Y mientras la nueva
// no volvia, la lectura desaparecia de la pantalla de quien la estaba leyendo.
//
// El carril si entra: la lectura habla de tu rol y del de cada uno, asi que si
// cambia el reparto de carriles la respuesta tiene que cambiar.
func huellaComposicion(v *lcu.ChampSelectView) string {
	if v == nil {
		return ""
	}
	var b strings.Builder
	escribir := func(slots []lcu.Slot) {
		for _, s := range slots {
			fmt.Fprintf(&b, "|%d:%s", s.ChampionID, s.Position)
		}
	}
	escribir(v.Allies)
	b.WriteString("#")
	escribir(v.Enemies)
	return b.String()
}

// composicionCompleta dice si ya se sabe que eligieron todos los enemigos.
//
// Es la condicion para gastar una llamada a la IA: con la composicion a medio
// armar, los tips todavia van a cambiar. Un hover cuenta, porque el tip ya es
// el que corresponde a ese campeon.
func composicionCompleta(v *lcu.ChampSelectView) bool {
	if v == nil || len(v.Enemies) == 0 {
		return false
	}
	for _, e := range v.Enemies {
		if e.ChampionID == 0 {
			return false
		}
	}
	return true
}

// rolesEnOrden son los carriles que ofrecen los botones de la ventana, en el
// orden en que la gente los nombra.
var rolesEnOrden = []lcu.Position{lcu.PosTop, lcu.PosJungle, lcu.PosMid, lcu.PosBot, lcu.PosSupport}

// rolePick guarda el carril que el usuario eligió a mano.
//
// Hace falta porque el watcher rearma la vista en cada sondeo: sin guardarlo
// afuera, la eleccion se perderia un segundo despues de hacerla. Lo escribe el
// hilo de la ventana y lo lee el del watcher, de ahi el mutex.
type rolePick struct {
	mu  sync.Mutex
	pos lcu.Position
}

func (r *rolePick) set(p lcu.Position) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.pos = p
}

func (r *rolePick) get() lcu.Position {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.pos
}

// aplicar pone el carril elegido en la vista, y **solo** si el cliente no dijo
// uno: lo que informa la LCU siempre gana, porque es un dato y no una
// eleccion.
func (r *rolePick) aplicar(v *lcu.ChampSelectView) {
	pos := r.get()
	if pos == lcu.PosUnknown || v == nil || v.You == nil {
		return
	}
	if v.You.Position == lcu.PosUnknown {
		v.You.Position = pos
	}
}

// tipsViewFor arma lo que ve la ventana, incluidos los botones de carril.
//
// Los botones salen solo cuando el cliente no asigna roles (blind,
// personalizadas, ARAM). En ranked y draft no hay nada que preguntar, y
// preguntar lo que ya se sabe es ruido.
func tipsViewFor(v *lcu.ChampSelectView, advice []tips.Advice, elegido *rolePick,
	render func(*lcu.ChampSelectView), lectura []string) ui.TipsView {

	view := ui.TipsView{
		Title:    windowTitleFor(v),
		Entries:  entriesFrom(v, advice),
		Analysis: lectura,
		Selected: -1,
	}
	if v == nil || v.You == nil || !v.You.Known() || v.RolesAssigned {
		return view
	}

	actual := elegido.get()
	for i, pos := range rolesEnOrden {
		view.Roles = append(view.Roles, pos.Short())
		if pos == actual {
			view.Selected = i
		}
	}
	view.OnRole = func(i int) {
		if i < 0 || i >= len(rolesEnOrden) {
			return
		}
		elegido.set(rolesEnOrden[i])
		render(v)
	}
	return view
}

func windowTitleFor(v *lcu.ChampSelectView) string {
	var title string
	if v != nil && v.You != nil && v.You.Known() {
		title = v.You.Display()
		// El rol solo si lo sabemos: en Practice Tool, ARAM y personalizadas
		// no hay roles, y un titulo que dice "Vayne en ?" no informa nada, solo
		// parece roto.
		if v.You.Position != lcu.PosUnknown {
			title += ui.T(" en ", " in ") + v.You.Position.Short()
		}
	}
	if v != nil && v.Mode.Label != "" {
		if title != "" {
			title += " - "
		}
		title += v.Mode.Label
	}
	return title
}

func entriesFrom(v *lcu.ChampSelectView, advice []tips.Advice) []ui.TipEntry {
	// Las miniaturas se buscan por el nombre con el que el motor de tips
	// identifica al enemigo. Es el unico puente: ui no conoce lcu, asi que la
	// foto tiene que llegarle ya resuelta.
	//
	// Por ChampionName y por alias, NO por Display(): Display le agrega
	// " (hover)" a los que todavia no confirmaron, y durante casi toda la
	// champ select los enemigos estan en hover. Con esa clave, justo cuando
	// mas se miran las caras, no habria ninguna.
	iconos := make(map[string]lcu.Slot, 2*len(v.Enemies)+2)
	indexar := func(s lcu.Slot) {
		if s.ChampionName != "" {
			iconos[s.ChampionName] = s
		}
		if s.ChampionAlias != "" {
			iconos[s.ChampionAlias] = s
		}
	}
	if v != nil {
		for _, e := range v.Enemies {
			indexar(e)
		}
		// Tu campeon tambien: la tarjeta de RelYou habla de vos y tiene que
		// llevar tu cara. Sin esto sale sin foto, justo la unica que el que
		// lee ya reconoce.
		if v.You != nil {
			indexar(*v.You)
		}
	}

	entries := make([]ui.TipEntry, 0, len(advice))
	for _, a := range advice {
		entry := ui.TipEntry{
			Label: adviceLabel(a),
			Enemy: a.Enemy,
			Text:  a.Text,
		}
		if slot, ok := iconos[a.Enemy]; ok {
			entry.ChampionID, entry.Icon = slot.ChampionID, slot.Icon
		}
		entries = append(entries, entry)
	}
	return entries
}

// gameRunning dice si la fase forma parte de la partida que salió de la champ
// select que estamos mostrando.
//
// Mientras lo sea, los tips siguen siendo los de esa partida y no se descartan:
// es lo que hace que queden a mano durante la pantalla de carga, que es
// justamente cuando hay tiempo de leerlos.
func gameRunning(phase lcu.GameflowPhase) bool {
	switch phase {
	case lcu.PhaseGameStart, lcu.PhaseInProgress, lcu.PhaseReconnect,
		lcu.PhaseWaitingForStats, lcu.PhasePreEndOfGame:
		return true
	default:
		return false
	}
}

const (
	// llmDebounce es lo que se espera despues del ultimo cambio de picks antes
	// de pedirle al modelo que reescriba. Durante la seleccion los picks
	// cambian cada pocos segundos y no tiene sentido pagar una llamada por
	// cada uno: la que vale es la ultima.
	llmDebounce = 2 * time.Second

	// llmTimeout es todo el presupuesto de la llamada. Pasado eso quedan los
	// tips deterministas, que ya estan en pantalla desde el primer segundo.
	llmTimeout = 4 * time.Second

	// llmAnalysisTimeout es mas generoso que el de los tips porque la lectura
	// de la partida es otra cosa: tres oraciones sobre diez campeones, no una
	// reescritura linea por linea. Puede llegar tarde sin molestar, porque
	// aparece en su propia tarjeta cuando esta.
	llmAnalysisTimeout = 12 * time.Second
)

// tipUpgrader le pide al modelo que reescriba los tips, con debounce y una sola
// llamada en vuelo.
//
// Es la pieza que hace cumplir la regla del diseño: la IA solo puede mejorar la
// salida, nunca demorarla. Los tips deterministas se muestran primero y esto
// los reemplaza despues, si llega a tiempo y si la respuesta cierra.
type tipUpgrader struct {
	parent context.Context
	client llm.Rewriter

	mu     sync.Mutex
	timer  *time.Timer
	cancel context.CancelFunc

	// lectura es el analisis de la composicion, con la huella de la
	// composicion que lo genero: mientras no cambien los campeones, no hay
	// nada que volver a preguntar.
	lectura   []string
	lecturaDe string

	// hecho guarda, por texto original, la version reescrita.
	//
	// Es lo que evita el problema que se vio probandolo: en una champ select
	// salieron NUEVE llamadas, porque cada pick nuevo mandaba a reescribir
	// todos los tips otra vez. Y no era solo gasto — el texto de un mismo tip
	// cambiaba de redaccion sola entre actualizacion y actualizacion, delante
	// de alguien que lo estaba leyendo.
	hecho map[string]string
}

// analizar pide la lectura de la partida, una sola vez por composicion.
//
// Va por un camino aparte del de los tips y no comparte su contrato: la
// lectura es lo unico donde el modelo opina, asi que si falla o tarda, no
// pasa nada — simplemente no hay lectura (ADR 0019).
func (u *tipUpgrader) analizar(req llm.AnalysisRequest, huella string, listo func([]string)) {
	if u == nil || u.client == nil {
		return
	}

	u.mu.Lock()
	if u.lecturaDe == huella {
		ya := u.lectura
		u.mu.Unlock()
		if len(ya) > 0 {
			listo(ya)
		}
		return
	}
	// Se marca antes de pedirla para no disparar dos veces la misma: el
	// watcher vuelve a renderizar cada segundo.
	u.lecturaDe, u.lectura = huella, nil
	u.mu.Unlock()

	go func() {
		ctx, cancel := context.WithTimeout(u.parent, llmAnalysisTimeout)
		defer cancel()

		lineas, err := u.client.Analyze(ctx, req)
		if err != nil || len(lineas) == 0 {
			return
		}

		u.mu.Lock()
		if u.lecturaDe != huella { // cambio la composicion mientras tanto
			u.mu.Unlock()
			return
		}
		u.lectura = lineas
		u.mu.Unlock()

		listo(lineas)
	}()
}

// lecturaActual devuelve la lectura ya pedida para esa composicion, si hay.
func (u *tipUpgrader) lecturaActual(huella string) []string {
	if u == nil {
		return nil
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.lecturaDe == huella {
		return u.lectura
	}
	return nil
}

// clave identifica un tip a reescribir. Incluye el campeon y el rol propios
// porque el modelo los usa: "como Vayne, compra armadura" no sirve si despues
// elegis otro campeon.
func clave(req llm.Request, f llm.Fact) string {
	return req.Lang + "|" + req.MyChamp + "|" + req.MyRole + "|" + f.Text
}

// conLoYaReescrito reemplaza los textos que ya pasaron por el modelo.
//
// Se aplica ANTES de mostrar, no despues: asi el tip que ya se reescribio
// aparece bien redactado de entrada, sin el parpadeo de mostrar la version
// cruda y pisarla medio segundo despues.
func (u *tipUpgrader) conLoYaReescrito(req llm.Request, advice []tips.Advice) []tips.Advice {
	if u == nil || len(advice) != len(req.Facts) {
		return advice
	}

	u.mu.Lock()
	defer u.mu.Unlock()
	if len(u.hecho) == 0 {
		return advice
	}

	out := make([]tips.Advice, len(advice))
	copy(out, advice)
	for i, f := range req.Facts {
		if texto, ok := u.hecho[clave(req, f)]; ok {
			out[i].Text = texto
		}
	}
	return out
}

func (u *tipUpgrader) schedule(req llm.Request, apply func([]string)) {
	if u == nil || u.client == nil || len(req.Facts) == 0 {
		return
	}

	u.mu.Lock()
	defer u.mu.Unlock()

	// Si ya estan todos reescritos no hay nada que pedir. Es el caso normal
	// cuando la champ select se actualiza sin que cambien los campeones.
	faltan := 0
	for _, f := range req.Facts {
		if _, ok := u.hecho[clave(req, f)]; !ok {
			faltan++
		}
	}
	if faltan == 0 {
		return
	}

	// Lo que estaba en curso ya no sirve: los picks cambiaron.
	if u.cancel != nil {
		u.cancel()
		u.cancel = nil
	}
	if u.timer != nil {
		u.timer.Stop()
	}

	u.timer = time.AfterFunc(llmDebounce, func() {
		ctx, cancel := context.WithTimeout(u.parent, llmTimeout)
		defer cancel()

		u.mu.Lock()
		u.cancel = cancel
		u.mu.Unlock()

		lines, err := u.client.Rewrite(ctx, req)
		if err != nil || len(lines) != len(req.Facts) {
			// Silencio a proposito: no mostrar la version de IA no es una
			// falla, es el estado normal cuando no hay internet o el modelo
			// tarda. Los tips de siempre siguen en pantalla.
			return
		}

		u.mu.Lock()
		if u.hecho == nil {
			u.hecho = make(map[string]string, len(lines))
		}
		for i, f := range req.Facts {
			u.hecho[clave(req, f)] = lines[i]
		}
		u.mu.Unlock()

		apply(lines)
	})
}

// stop corta lo pendiente. Se llama al perder la conexion con el cliente de
// LoL, para no reescribir tips de una partida que ya termino.
func (u *tipUpgrader) stop() {
	if u == nil {
		return
	}
	u.mu.Lock()
	defer u.mu.Unlock()

	if u.timer != nil {
		u.timer.Stop()
	}
	if u.cancel != nil {
		u.cancel()
		u.cancel = nil
	}
}

// llmRequest arma el pedido para el modelo: los tips deterministas como unica
// fuente de hechos, mas con que campeon y rol esta jugando quien lee.
func llmRequest(v *lcu.ChampSelectView, lang tips.Lang, advice []tips.Advice) llm.Request {
	req := llm.Request{Lang: string(lang), Facts: make([]llm.Fact, 0, len(advice))}

	if v != nil && v.You != nil && v.You.Known() {
		req.MyChamp = v.You.ChampionName
		req.MyRole = v.You.Position.Short()
	}
	for _, a := range advice {
		req.Facts = append(req.Facts, llm.Fact{
			Label: adviceLabel(a),
			Enemy: a.Enemy,
			Text:  a.Text,
		})
	}
	return req
}

// withLines reemplaza los textos por los que escribio el modelo, conservando
// etiquetas, enemigos y orden: eso lo decide internal/tips y el modelo no lo
// toca. Es la mitad del contrato uno a uno.
func withLines(advice []tips.Advice, lines []string) []tips.Advice {
	out := make([]tips.Advice, len(advice))
	copy(out, advice)
	for i := range out {
		out[i].Text = lines[i]
	}
	return out
}

// trayLine resume la vista en una linea para el tooltip de la bandeja, que
// admite 127 caracteres y ningun salto de linea.
func trayLine(v *lcu.ChampSelectView) string {
	if v != nil && v.You != nil && v.You.Known() {
		return ui.T("LolTips - champ select, vos: ", "LolTips - champ select, you: ") + v.You.Display()
	}
	return "LolTips - champ select"
}

// consoleWidth es el ancho al que se envuelve la salida de consola. 72 entra en
// cualquier terminal sin que el usuario tenga que agrandarla.
const consoleWidth = 72

// printTips escribe el bloque de tips. El encabezado distingue los
// deterministas de la version reescrita por el modelo, que llega despues.
func printTips(w io.Writer, header string, advice []tips.Advice) {
	if len(advice) == 0 {
		return
	}

	fmt.Fprintln(w)
	fmt.Fprintln(w, "  "+header)
	for _, a := range advice {
		// Enemy vacio es el tip de composicion: habla del equipo entero, no
		// de un campeon, y poner ": " sin nombre adelante queda roto.
		head := fmt.Sprintf("  [%s] ", adviceLabel(a))
		if a.Enemy != "" {
			head += asciiFold(a.Enemy) + ": "
		}
		for _, line := range wrap(head, asciiFold(a.Text), consoleWidth) {
			fmt.Fprintln(w, line)
		}
	}
	fmt.Fprintln(w)
}

// printLockfilePaths es el modo diagnostico: muestra el orden de busqueda y
// cual existe realmente en esta maquina.
func printLockfilePaths(w io.Writer, leagueDir string) {
	if path, err := config.Path(); err == nil {
		fmt.Fprintf(w, "Configuracion: %s\n", path)
	}
	if leagueDir != "" {
		fmt.Fprintf(w, "Carpeta de LoL configurada: %s\n", leagueDir)
	} else {
		fmt.Fprintln(w, "Carpeta de LoL configurada: (ninguna, se autodetecta)")
	}
	fmt.Fprintln(w)

	fmt.Fprintln(w, "Orden de busqueda del lockfile:")
	for i, p := range lcu.CandidateLockfiles(leagueDir) {
		status := "no existe"
		if st, err := os.Stat(p); err == nil {
			status = fmt.Sprintf("EXISTE (%d bytes)", st.Size())
		}
		fmt.Fprintf(w, "  %2d. %-70s %s\n", i+1, p, status)
	}
	fmt.Fprintf(w, "\nPodes forzar la ruta con las variables de entorno %s o %s.\n",
		lcu.EnvLockfile, lcu.EnvInstallDir)
}
