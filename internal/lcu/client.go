package lcu

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// Endpoints de la LCU que usa la Fase 1.
const (
	pathGameflowPhase   = "/lol-gameflow/v1/gameflow-phase"
	pathGameflowSession = "/lol-gameflow/v1/session"
	pathChampSelect     = "/lol-champ-select/v1/session"
	pathChampionSummary = "/lol-game-data/assets/v1/champion-summary.json"
	pathRegionLocale    = "/riotclient/region-locale"
	pathChampionDetail  = "/lol-game-data/assets/v1/champions/%d.json"
	pathChampionIcon    = "/lol-game-data/assets/v1/champion-icons/%d.png"
)

// riotRootPEM es el certificado raiz publico de Riot, descargado de
// https://static.developer.riotgames.com/docs/lol/riotgames.pem
//
//	Subject/Issuer: CN=LoL Game Engineering Certificate Authority
//	Valido hasta:   2043-11-26
//
// Es una clave publica, no un secreto: va versionada en el repo a proposito,
// para que el binario pueda verificar la conexion sin depender de internet.
//
//go:embed riotgames.pem
var riotRootPEM []byte

// riotRoot parsea el certificado embebido una sola vez.
var riotRoot = sync.OnceValues(func() (*x509.CertPool, error) {
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(riotRootPEM) {
		return nil, errors.New("lcu: no se pudo parsear el riotgames.pem embebido")
	}
	return pool, nil
})

// ErrNotFound es un 404 de la LCU. No siempre es un error: pedir la sesion de
// champ select cuando no estas en champ select devuelve 404.
var ErrNotFound = errors.New("lcu: recurso no encontrado (404)")

// ErrUnauthorized es un 401: normalmente el cliente se reinicio y el token del
// lockfile cambio. La solucion es volver a DiscoverAll().
var ErrUnauthorized = errors.New("lcu: no autorizado (401); el token del lockfile cambio")

// ErrStaleLockfile indica que el lockfile existe pero nadie escucha en ese
// puerto. Pasa cuando el cliente de LoL muere de forma abrupta (crash, kill,
// corte de luz): al no cerrarse ordenadamente nunca borra el lockfile, y queda
// un archivo con un puerto y un token que ya no valen.
//
// Es la razon por la que la existencia del lockfile NO alcanza como prueba de
// que el cliente este corriendo: hay que hacer un request de verdad.
var ErrStaleLockfile = errors.New("lcu: el lockfile apunta a un puerto cerrado (lockfile obsoleto: el cliente de LoL no esta corriendo)")

// ErrCertificate indica que el servidor del otro lado presento un certificado
// que no fue emitido por la autoridad certificante de Riot. O sea: lo que
// escucha en ese puerto no es el cliente de LoL.
var ErrCertificate = errors.New("lcu: el certificado del servidor no fue emitido por Riot")

// Option configura un Client.
type Option func(*clientOptions)

type clientOptions struct {
	skipCertCheck bool
}

// SkipCertificateCheck desactiva la verificacion del certificado.
//
// Es una valvula de escape, no el camino normal: existe para el dia en que
// Riot rote su autoridad certificante y el certificado embebido quede viejo,
// de modo que la app siga siendo usable mientras se publica una version nueva.
// Incluso con esta opcion la conexion sigue restringida a loopback.
func SkipCertificateCheck() Option {
	return func(o *clientOptions) { o.skipCertCheck = true }
}

// Client es un cliente HTTP para la LCU API. Es seguro usarlo desde varias
// goroutines.
type Client struct {
	creds *Credentials
	base  string
	httpc *http.Client

	// El catalogo de campeones (id -> nombre) no cambia durante la sesion, asi
	// que lo pedimos una vez y lo guardamos.
	catalogMu sync.RWMutex
	catalog   map[int]Champion

	ratingsMu sync.RWMutex
	ratings   map[int]Ratings

	iconMu sync.RWMutex
	icons  map[int][]byte
}

// NewClient construye el cliente a partir de las credenciales del lockfile.
func NewClient(creds *Credentials, opts ...Option) (*Client, error) {
	if creds == nil || creds.Port == 0 || creds.token == "" {
		return nil, errors.New("lcu: credenciales incompletas")
	}

	var cfg clientOptions
	for _, apply := range opts {
		apply(&cfg)
	}

	// La UNICA direccion a la que este cliente puede conectarse.
	allowedAddr := net.JoinHostPort("127.0.0.1", strconv.Itoa(creds.Port))

	tlsCfg, err := tlsConfig(cfg.skipCertCheck)
	if err != nil {
		return nil, err
	}

	dialer := &net.Dialer{Timeout: 3 * time.Second, KeepAlive: 30 * time.Second}

	transport := &http.Transport{
		// Candado de loopback: el socket no puede terminar en ningun host
		// remoto. Si alguien pasa una URL absoluta, un redirect o un hostname
		// raro, el dial falla aca antes de abrirse.
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			if addr != allowedAddr {
				return nil, fmt.Errorf("lcu: conexion bloqueada hacia %q (solo se permite %q)", addr, allowedAddr)
			}
			return dialer.DialContext(ctx, network, addr)
		},
		TLSClientConfig: tlsCfg,

		// Pocas conexiones, reutilizadas: la app corre en background y hace un
		// par de requests por segundo.
		MaxIdleConns:        4,
		MaxIdleConnsPerHost: 4,
		IdleConnTimeout:     30 * time.Second,
		ForceAttemptHTTP2:   false,
	}

	return &Client{
		creds: creds,
		base:  "https://" + allowedAddr,
		httpc: &http.Client{
			Transport: transport,
			Timeout:   10 * time.Second,
			// No seguimos redirects: la LCU no los usa y un redirect es
			// justamente la forma de sacarnos de loopback.
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return errors.New("lcu: redirects no permitidos")
			},
		},
	}, nil
}

// tlsConfig arma la configuracion TLS de la conexion a la LCU.
//
// El cliente de LoL presenta un certificado emitido por la autoridad
// certificante propia de Riot, no por una CA publica, y ademas NO esta emitido
// para el nombre "127.0.0.1". Entonces:
//
//   - La verificacion estandar de Go falla dos veces: no conoce la CA y el
//     nombre no coincide.
//   - Desactivarla por completo (InsecureSkipVerify a secas) aceptaria
//     cualquier certificado de cualquier proceso que escuche en ese puerto.
//
// La solucion es verificar lo que importa y solo eso: desactivamos la
// verificacion automatica y la reemplazamos por una propia que comprueba que
// el certificado este firmado por la CA de Riot, ignorando el hostname. Es el
// idiom documentado de crypto/tls para "verificar la cadena pero no el nombre".
//
// El hostname no aporta nada aca: el DialContext ya garantiza que el unico
// destino posible es 127.0.0.1 en el puerto del lockfile.
func tlsConfig(skipCertCheck bool) (*tls.Config, error) {
	cfg := &tls.Config{
		MinVersion: tls.VersionTLS12,
		// Siempre true: la verificacion real la hace VerifyPeerCertificate.
		InsecureSkipVerify: true, //nolint:gosec // ver VerifyPeerCertificate abajo
	}
	if skipCertCheck {
		return cfg, nil
	}

	roots, err := riotRoot()
	if err != nil {
		return nil, err
	}

	cfg.VerifyPeerCertificate = func(rawCerts [][]byte, _ [][]*x509.Certificate) error {
		if len(rawCerts) == 0 {
			return fmt.Errorf("%w: no presento ningun certificado", ErrCertificate)
		}

		certs := make([]*x509.Certificate, 0, len(rawCerts))
		for _, raw := range rawCerts {
			cert, err := x509.ParseCertificate(raw)
			if err != nil {
				return fmt.Errorf("%w: certificado ilegible: %v", ErrCertificate, err)
			}
			certs = append(certs, cert)
		}

		// El primero es el del servidor; el resto, intermedios de la cadena.
		intermediates := x509.NewCertPool()
		for _, cert := range certs[1:] {
			intermediates.AddCert(cert)
		}

		// Sin DNSName a proposito: no queremos verificar el nombre, solo quien
		// lo firmo.
		if _, err := certs[0].Verify(x509.VerifyOptions{
			Roots:         roots,
			Intermediates: intermediates,
			KeyUsages:     []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		}); err != nil {
			return fmt.Errorf("%w: %v", ErrCertificate, err)
		}
		return nil
	}
	return cfg, nil
}

// Credentials expone los datos no secretos de la conexion (para mostrar el
// puerto en un log, por ejemplo). El token sigue oculto.
func (c *Client) Credentials() *Credentials { return c.creds }

// GetJSON hace GET a un path de la LCU y deserializa la respuesta en out.
// Si out es nil, descarta el body.
func (c *Client) GetJSON(ctx context.Context, path string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+path, nil)
	if err != nil {
		return fmt.Errorf("lcu GET %s: %w", path, err)
	}

	// Autenticacion de la LCU: Basic Auth con usuario fijo "riot" y el token
	// del lockfile como password. net/http arma el header; el token no queda
	// en la URL, asi que no aparece en mensajes de error.
	req.SetBasicAuth("riot", c.creds.token)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpc.Do(req)
	if err != nil {
		cause := unwrapURLError(err)
		// "Connection refused" en el puerto de la LCU solo puede significar una
		// cosa: el lockfile quedo de una sesion anterior.
		if isConnRefused(cause) {
			return fmt.Errorf("lcu GET %s: %w", path, ErrStaleLockfile)
		}
		return fmt.Errorf("lcu GET %s: %w", path, cause)
	}
	defer resp.Body.Close()

	switch {
	case resp.StatusCode == http.StatusNotFound:
		drain(resp.Body)
		return fmt.Errorf("lcu GET %s: %w", path, ErrNotFound)
	case resp.StatusCode == http.StatusUnauthorized:
		drain(resp.Body)
		return fmt.Errorf("lcu GET %s: %w", path, ErrUnauthorized)
	case resp.StatusCode >= 300:
		drain(resp.Body)
		return fmt.Errorf("lcu GET %s: status HTTP %d", path, resp.StatusCode)
	}

	if out == nil {
		drain(resp.Body)
		return nil
	}

	// LimitReader: la LCU es local y confiable, pero un decoder sin tope es
	// una invitacion a que un body enorme nos coma la RAM.
	if err := json.NewDecoder(io.LimitReader(resp.Body, 16<<20)).Decode(out); err != nil {
		return fmt.Errorf("lcu GET %s: respuesta JSON invalida: %w", path, err)
	}
	return nil
}

// GameflowPhase devuelve en que parte del flujo de juego esta el cliente
// (Lobby, Matchmaking, ChampSelect, InProgress, ...). Es un endpoint muy
// barato: ideal para pollear seguido.
func (c *Client) GameflowPhase(ctx context.Context) (GameflowPhase, error) {
	// El endpoint devuelve un string JSON crudo: "ChampSelect"
	var phase GameflowPhase
	if err := c.GetJSON(ctx, pathGameflowPhase, &phase); err != nil {
		if errors.Is(err, ErrNotFound) {
			return PhaseNone, nil // cliente recien abierto, sin flujo activo
		}
		return "", err
	}
	// La fase tambien es texto de la LCU, y termina en la consola y en el
	// tooltip de la bandeja: se limpia como el resto (ADR 0010).
	phase = GameflowPhase(sanitize(string(phase)))
	if phase == "" {
		return PhaseNone, nil
	}
	return phase, nil
}

// Mode devuelve que tipo de partida se esta armando: ranked, normal, ARAM,
// co-op vs IA, personalizada, Practice Tool...
//
// Sirve para dos cosas: mostrar contexto, y saber si tiene sentido esperar
// roles asignados (una personalizada o el Practice Tool no los asignan).
func (c *Client) Mode(ctx context.Context) (Mode, error) {
	var session GameflowSession
	if err := c.GetJSON(ctx, pathGameflowSession, &session); err != nil {
		if errors.Is(err, ErrNotFound) {
			return Mode{}, nil // sin partida activa; no es un error
		}
		return Mode{}, err
	}
	return session.Mode(), nil
}

// ChampSelectSession devuelve la sesion de champ select en curso. Si no estas
// en champ select, el error envuelve ErrNotFound.
func (c *Client) ChampSelectSession(ctx context.Context) (*ChampSelectSession, error) {
	var s ChampSelectSession
	if err := c.GetJSON(ctx, pathChampSelect, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

// ChampionCatalog devuelve el mapa id -> nombre de campeon.
//
// Usamos el endpoint local del cliente en vez de Data Dragon por internet:
// no hay request externo, no hay que versionar nada contra el parche y
// funciona offline. Lo cacheamos porque no cambia mientras el cliente corre.
func (c *Client) ChampionCatalog(ctx context.Context) (map[int]Champion, error) {
	c.catalogMu.RLock()
	cached := c.catalog
	c.catalogMu.RUnlock()
	if cached != nil {
		return cached, nil
	}

	var list []ChampionSummary
	if err := c.GetJSON(ctx, pathChampionSummary, &list); err != nil {
		return nil, err
	}

	catalog := make(map[int]Champion, len(list))
	for _, ch := range list {
		// Los nombres se limpian antes de guardarlos: es el unico lugar por el
		// que entran al programa, asi que alcanza con hacerlo aca (ADR 0010).
		name := sanitize(ch.Name)
		// El catalogo trae una entrada con id -1 ("None") que no nos sirve.
		if ch.ID > 0 && name != "" {
			catalog[ch.ID] = Champion{
				Name:  name,
				Alias: sanitize(ch.Alias),
				Roles: sanitizeAll(ch.Roles),
			}
		}
	}
	if len(catalog) == 0 {
		return nil, errors.New("lcu: el catalogo de campeones vino vacio")
	}

	c.catalogMu.Lock()
	c.catalog = catalog
	c.catalogMu.Unlock()
	return catalog, nil
}

// Locale devuelve el idioma en el que esta el cliente de LoL, con la forma
// "es_AR". Devuelve "" si no se pudo averiguar.
//
// Sirve para mostrar los tips en el idioma en el que la persona juega, que es
// mas relevante que el idioma de Windows: si alguien tiene el juego en ingles,
// los nombres de campeon que ve son los ingleses.
//
// **Sin verificar contra un cliente real.** El endpoint es del Riot Client y el
// LCU lo expone, pero puede no estar o cambiar de forma. Por eso no devuelve
// error: si falla, quien llama sigue con el idioma del sistema operativo, que
// es un default razonable. Es informacion de presentacion, no un dato critico.
func (c *Client) Locale(ctx context.Context) string {
	var doc struct {
		Locale string `json:"locale"`
	}
	if err := c.GetJSON(ctx, pathRegionLocale, &doc); err != nil {
		return ""
	}
	return sanitize(doc.Locale)
}

// wsaeconnrefused es WSAECONNREFUSED, el codigo de Winsock para "conexion
// rechazada". Lo escribimos a mano por dos razones: syscall.WSAECONNREFUSED
// solo existe en Windows (y queremos que el paquete siga compilando en
// Linux/macOS para CI), y en Windows syscall.ECONNREFUSED es un valor
// placeholder que NO coincide con el que devuelve Winsock de verdad.
const wsaeconnrefused = syscall.Errno(10061)

// isConnRefused detecta "conexion rechazada" en cualquier plataforma.
func isConnRefused(err error) bool {
	if errors.Is(err, syscall.ECONNREFUSED) {
		return true // Linux, macOS
	}
	var errno syscall.Errno
	if errors.As(err, &errno) {
		return errno == wsaeconnrefused // Windows
	}
	return false
}

// unwrapURLError desenvuelve el *url.Error que agrega net/http. Nos quedamos
// con la causa real para que el mensaje no repita la URL completa.
func unwrapURLError(err error) error {
	var ue *url.Error
	if errors.As(err, &ue) && ue.Err != nil {
		return ue.Err
	}
	return err
}

// drain consume lo que queda del body para que la conexion keep-alive se
// pueda reutilizar en vez de descartarse.
func drain(r io.Reader) { _, _ = io.Copy(io.Discard, io.LimitReader(r, 4<<10)) }

// Ratings devuelve como describe Riot a un campeon, cacheado por proceso.
//
// Cada archivo pesa unos 88 KB —casi todo skins y locuciones que descartamos—
// pero viene del cliente local, no de internet, y se pide una sola vez por
// campeon. Si falla, devolvemos el cero: no tener estos numeros degrada los
// tips, no rompe nada.
func (c *Client) Ratings(ctx context.Context, championID int) Ratings {
	if championID <= 0 {
		return Ratings{}
	}

	c.ratingsMu.RLock()
	cached, ok := c.ratings[championID]
	c.ratingsMu.RUnlock()
	if ok {
		return cached
	}

	var detail championDetail
	if err := c.GetJSON(ctx, fmt.Sprintf(pathChampionDetail, championID), &detail); err != nil {
		// Un fallo definitivo —el cliente no tiene este endpoint— se cachea
		// como cero: no tiene sentido reintentar diez veces por champ select.
		//
		// Uno por tiempo agotado, NO. Es temporal por definicion, y cachearlo
		// dejaria a ese campeon sin numeros hasta que se cierre el programa,
		// aunque el cliente conteste bien un segundo despues.
		if !errors.Is(err, context.DeadlineExceeded) && !errors.Is(err, context.Canceled) {
			c.cacheRatings(championID, Ratings{})
		}
		return Ratings{}
	}

	r := Ratings{
		Damage:       detail.Playstyle.Damage,
		Durability:   detail.Playstyle.Durability,
		CrowdControl: detail.Playstyle.CrowdControl,
		Mobility:     detail.Playstyle.Mobility,
		DamageType:   damageType(detail.Tactical.DamageType),
	}
	c.cacheRatings(championID, r)
	return r
}

func (c *Client) cacheRatings(championID int, r Ratings) {
	c.ratingsMu.Lock()
	defer c.ratingsMu.Unlock()
	if c.ratings == nil {
		c.ratings = make(map[int]Ratings)
	}
	c.ratings[championID] = r
}

// damageType normaliza el enum de Riot ("kMagic") a algo con lo que se pueda
// escribir un tip. Lo que no reconocemos queda en "", y entonces no se dice
// nada: inventar que el daño es fisico seria peor que callarse.
func damageType(raw string) string {
	switch strings.ToLower(strings.TrimPrefix(raw, "k")) {
	case "magic":
		return "magic"
	case "physical":
		return "physical"
	case "mixed":
		return "mixed"
	default:
		return ""
	}
}

// fillRatingsBudget es todo lo que puede tardar FillRatings.
//
// Existe porque son pedidos secuenciales y el timeout del cliente HTTP es de
// 10 segundos: sin este tope, cinco campeones lentos frenan dos veces y media
// el hilo que ademas sondea la champ select, y la ventana se queda en
// "todavia no hay tips" durante el pick. Mejor mostrar los tips que haya.
const fillRatingsBudget = 2 * time.Second

// FillRatings completa los Ratings de los campeones **enemigos** de la vista.
//
// Solo los enemigos: no hay ninguna regla que mire los numeros de tu propio
// equipo, y pedirlos igual duplicaria la espera a cambio de nada.
//
// Vive aca y no en BuildView porque necesita pedirle cosas al cliente, y
// BuildView es una transformacion pura que los tests arman a mano.
func (c *Client) FillRatings(ctx context.Context, v *ChampSelectView) {
	if v == nil {
		return
	}

	ctx, cancel := context.WithTimeout(ctx, fillRatingsBudget)
	defer cancel()

	for i := range v.Enemies {
		if v.Enemies[i].ChampionID > 0 {
			v.Enemies[i].Ratings = c.Ratings(ctx, v.Enemies[i].ChampionID)
		}
	}

	// Tu campeon tambien, porque el consejo de penetracion depende de con que
	// pegas vos. Es un pedido mas al cliente local, dentro del mismo
	// presupuesto, y cacheado igual que los demas.
	if v.You != nil && v.You.ChampionID > 0 {
		v.You.Ratings = c.Ratings(ctx, v.You.ChampionID)
	}
}

// maxIconBytes acota lo que aceptamos como icono de campeon. Los del cliente
// rondan los 10 KB; 512 KB es holgado y evita que un asset raro se coma la RAM.
const maxIconBytes = 512 << 10

// ChampionIcon devuelve el retrato cuadrado del campeon en PNG, cacheado por
// proceso.
//
// Sale del cliente local, igual que todo lo demas: no hay request a internet
// ni assets empaquetados que haya que actualizar con cada campeon nuevo.
// Si falla devuelve nil, y la ventana dibuja la tarjeta sin miniatura.
func (c *Client) ChampionIcon(ctx context.Context, championID int) []byte {
	if championID <= 0 {
		return nil
	}

	c.iconMu.RLock()
	cached, ok := c.icons[championID]
	c.iconMu.RUnlock()
	if ok {
		return cached
	}

	raw, err := c.getBytes(ctx, fmt.Sprintf(pathChampionIcon, championID), maxIconBytes)
	if err != nil && (errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled)) {
		// Temporal: no lo cacheamos, igual que con los ratings.
		return nil
	}

	c.iconMu.Lock()
	if c.icons == nil {
		c.icons = make(map[int][]byte)
	}
	c.icons[championID] = raw // nil tambien se cachea: el fallo es definitivo
	c.iconMu.Unlock()
	return raw
}

// getBytes trae un recurso que no es JSON, acotado.
func (c *Client) getBytes(ctx context.Context, path string, max int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+path, nil)
	if err != nil {
		return nil, fmt.Errorf("lcu GET %s: %w", path, err)
	}
	req.SetBasicAuth("riot", c.creds.token)

	resp, err := c.httpc.Do(req)
	if err != nil {
		return nil, fmt.Errorf("lcu GET %s: %w", path, unwrapURLError(err))
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		drain(resp.Body)
		return nil, fmt.Errorf("lcu GET %s: status HTTP %d", path, resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, max))
}

// FillIcons completa las miniaturas de los campeones enemigos y la tuya.
//
// Comparte presupuesto con FillRatings y por la misma razon: son pedidos
// secuenciales, y una miniatura que tarda no puede demorar los tips.
func (c *Client) FillIcons(ctx context.Context, v *ChampSelectView) {
	if v == nil {
		return
	}

	ctx, cancel := context.WithTimeout(ctx, fillRatingsBudget)
	defer cancel()

	for i := range v.Enemies {
		if v.Enemies[i].ChampionID > 0 {
			v.Enemies[i].Icon = c.ChampionIcon(ctx, v.Enemies[i].ChampionID)
		}
	}

	// La tuya tambien, porque la tarjeta que habla de vos lleva tu cara. Es un
	// pedido mas al cliente local, dentro del mismo presupuesto y cacheado
	// igual que los demas.
	if v.You != nil && v.You.ChampionID > 0 {
		v.You.Icon = c.ChampionIcon(ctx, v.You.ChampionID)
	}
}
