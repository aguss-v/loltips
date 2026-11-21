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
	"text/tabwriter"
	"time"

	"github.com/aguss-v/loltips/internal/config"
	"github.com/aguss-v/loltips/internal/lcu"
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
		const aviso = "Sin la verificacion del certificado, LolTips no puede saber si del otro lado " +
			"esta el cliente de LoL o cualquier otro programa de tu PC que haya tomado ese puerto, " +
			"y le manda el token de la LCU igual. Quien reciba ese token puede usar tu cuenta desde " +
			"el cliente mientras lo tengas abierto.\n\n" +
			"Usalo solo si Riot cambio su certificado y LolTips dejo de conectar.\n" +
			"La conexion sigue restringida a 127.0.0.1."

		fmt.Println("AVISO: -skip-cert-check desactiva la verificacion del certificado.")
		fmt.Println(aviso)
		// Sin consola ese aviso no se ve en ningun lado, y es justo el que no
		// puede pasar desapercibido.
		if !hasConsole {
			ui.ShowWarning("LolTips: verificación de certificado desactivada", aviso)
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
		fmt.Println("\nChau.")
	default:
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		if !hasConsole {
			ui.ShowError("LolTips no pudo arrancar", err.Error())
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
			ui.SetTrayStatus("LolTips - conectado al cliente de LoL")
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

	phase, err := client.GameflowPhase(ctx)
	if err != nil {
		return err
	}
	fmt.Printf("Fase actual: %s\n", phase)

	if phase != lcu.PhaseChampSelect {
		fmt.Println("No estas en champ select; no hay campeones para mostrar.")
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
				fmt.Printf("Esperando el cliente de LoL... (%v)\n", err)
				ui.SetTrayStatus("LolTips - esperando el cliente de LoL")
				warned = true
			}
			if !sleepCtx(ctx, retryDelay) {
				return ctx.Err()
			}
			continue
		}
		warned = false
		lang := resolveLang(ctx, client, settings)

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
				}
				ui.SetTrayStatus("LolTips - " + string(curr))
			},
			OnChampSelect: func(v *lcu.ChampSelectView) {
				last = v
				printView(os.Stdout, v, lang)
				ui.ShowTips(tipsWindowContent(v, lang))
				ui.SetTrayStatus(trayLine(v))
			},
			OnChampSelectEnd: func() {
				if last == nil {
					return
				}
				// Si no arrancó la partida fue un dodge: ahi si no hay nada
				// que conservar.
				if !gameRunning(currentPhase) {
					fmt.Println("Selección cancelada.")
					ui.SetTrayStatus("LolTips - esperando la próxima partida")
					last = nil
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
			ui.SetTrayStatus("LolTips - aplicando la configuración nueva")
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
		title += fmt.Sprintf(" - quedan %ds", int(v.TimeLeft.Seconds()))
	}

	const width = 72
	fmt.Fprintln(w)
	fmt.Fprintln(w, strings.Repeat("=", width))
	fmt.Fprintln(w, title)
	fmt.Fprintln(w, strings.Repeat("=", width))

	tw := tabwriter.NewWriter(w, 0, 2, 2, ' ', 0)
	fmt.Fprintln(tw, "  ROL\tTU EQUIPO\t\tENEMIGO\tROL")
	fmt.Fprintln(tw, "  ---\t---------\t\t-------\t---")

	rows := max(len(v.Allies), len(v.Enemies))

	for i := 0; i < rows; i++ {
		allyRole, allyName, mark := "", "-", ""
		if i < len(v.Allies) {
			a := v.Allies[i]
			allyRole, allyName = a.Position.Short(), asciiFold(a.Display())
			if a.IsLocalPlayer {
				mark = "<- VOS"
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
		fmt.Fprintf(w, "\n  Vos: %s en %s\n", asciiFold(v.You.Display()), v.You.Position.Short())
	}

	if advice := tips.Advise(v, lang); len(advice) > 0 {
		fmt.Fprintln(w)
		fmt.Fprintln(w, "  TIPS")
		for _, a := range advice {
			head := fmt.Sprintf("  [%s] %s: ", adviceLabel(a), asciiFold(a.Enemy))
			for _, line := range wrap(head, asciiFold(a.Text), width) {
				fmt.Fprintln(w, line)
			}
		}
		fmt.Fprintln(w)
	}

	// Avisos segun el modo, para que lo que falta no parezca un bug.
	switch {
	case !v.RolesAssigned:
		fmt.Fprintln(w, "  Nota: esta partida no asigna roles (personalizada, Practice Tool, ARAM o blind).")
	default:
		fmt.Fprintln(w, "  Nota: la LCU no revela los roles del equipo enemigo.")
	}
	if len(v.Enemies) == 0 {
		fmt.Fprintln(w, "  Nota: todavia no hay oponentes en esta pantalla; en Practice Tool y partidas")
		fmt.Fprintln(w, "        con bots se agregan al entrar a la partida.")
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
		return a.Relation.Label() + "?"
	}
	return a.Relation.Label()
}

// tipsWindowContent traduce la vista a lo que necesita la ventana de tips.
//
// Sin asciiFold, al contrario que la consola: la ventana es UTF-16 y los
// acentos y las enies salen bien.
func tipsWindowContent(v *lcu.ChampSelectView, lang tips.Lang) (string, []ui.TipEntry) {
	var title string
	if v != nil && v.You != nil && v.You.Known() {
		title = v.You.Display() + " en " + v.You.Position.Short()
	}
	if v != nil && v.Mode.Label != "" {
		if title != "" {
			title += " - "
		}
		title += v.Mode.Label
	}

	advice := tips.Advise(v, lang)
	entries := make([]ui.TipEntry, 0, len(advice))
	for _, a := range advice {
		entries = append(entries, ui.TipEntry{
			Label: adviceLabel(a),
			Enemy: a.Enemy,
			Text:  a.Text,
		})
	}
	return title, entries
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

// trayLine resume la vista en una linea para el tooltip de la bandeja, que
// admite 127 caracteres y ningun salto de linea.
func trayLine(v *lcu.ChampSelectView) string {
	if v != nil && v.You != nil && v.You.Known() {
		return "LolTips - champ select, vos: " + v.You.Display()
	}
	return "LolTips - champ select"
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
