package lcu

import (
	"context"
	"errors"
	"time"
)

// WatchConfig controla el ritmo del polling.
//
// Pollear es necesario porque, aunque la LCU tiene un WebSocket de eventos, el
// polling de dos endpoints baratos es mucho mas simple y con intervalos
// adaptativos el costo es despreciable. (Fase 2 puede migrar al WebSocket.)
type WatchConfig struct {
	// IdleInterval: cada cuanto preguntamos la fase cuando NO estamos en champ
	// select. Un valor alto mantiene el consumo cerca de cero.
	IdleInterval time.Duration

	// ActiveInterval: cada cuanto refrescamos durante champ select, donde los
	// picks cambian a cada segundo.
	ActiveInterval time.Duration
}

// DefaultWatchConfig es un compromiso razonable entre reaccion y consumo.
func DefaultWatchConfig() WatchConfig {
	return WatchConfig{IdleInterval: 3 * time.Second, ActiveInterval: time.Second}
}

func (c WatchConfig) withDefaults() WatchConfig {
	d := DefaultWatchConfig()
	if c.IdleInterval <= 0 {
		c.IdleInterval = d.IdleInterval
	}
	if c.ActiveInterval <= 0 {
		c.ActiveInterval = d.ActiveInterval
	}
	return c
}

// Handlers son los callbacks del watcher. Cualquiera puede ser nil.
type Handlers struct {
	// OnPhase se llama cuando cambia la fase del flujo de juego.
	OnPhase func(prev, curr GameflowPhase)

	// OnChampSelect se llama cuando entras a champ select y cada vez que algo
	// relevante cambia (un pick, un hover, un rol). No se llama en cada poll.
	OnChampSelect func(*ChampSelectView)

	// OnChampSelectEnd se llama al salir de champ select.
	OnChampSelectEnd func()
}

// Watch pollea hasta que el contexto se cancele o aparezca un error de
// conexion. Devolver el error en vez de reintentar adentro es deliberado: si
// el cliente de LoL se cerro, las credenciales ya no valen y quien llama tiene
// que volver a DiscoverAll(). Ese reintento vive en cmd/loltips.
func (c *Client) Watch(ctx context.Context, cfg WatchConfig, h Handlers) error {
	cfg = cfg.withDefaults()

	var (
		prevPhase GameflowPhase = PhaseNone
		state     watchState
		first     = true
	)

	timer := time.NewTimer(0)
	defer timer.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timer.C:
		}

		phase, err := c.GameflowPhase(ctx)
		if err != nil {
			return err
		}

		if first || phase != prevPhase {
			if h.OnPhase != nil {
				h.OnPhase(prevPhase, phase)
			}
			if prevPhase == PhaseChampSelect && phase != PhaseChampSelect {
				state = watchState{} // la proxima partida arranca de cero
				if h.OnChampSelectEnd != nil {
					h.OnChampSelectEnd()
				}
			}
			prevPhase = phase
			first = false
		}

		interval := cfg.IdleInterval
		if phase == PhaseChampSelect {
			interval = cfg.ActiveInterval

			if err := c.emitChampSelect(ctx, h, &state); err != nil {
				return err
			}
		}

		timer.Reset(interval)
	}
}

// watchState es lo que el watcher recuerda dentro de una misma champ select.
type watchState struct {
	lastPrint string // fingerprint de la ultima vista emitida
	mode      Mode
	modeKnown bool
}

func (c *Client) emitChampSelect(ctx context.Context, h Handlers, state *watchState) error {
	session, err := c.ChampSelectSession(ctx)
	if err != nil {
		// Carrera normal: la fase decia ChampSelect pero la sesion ya se cerro
		// (dodge, acepto/cancelo). No es un error del que haya que recuperarse.
		if errors.Is(err, ErrNotFound) {
			return nil
		}
		return err
	}

	// Si el catalogo falla seguimos con los ids: mejor informacion parcial que
	// cortar el watcher.
	catalog, err := c.ChampionCatalog(ctx)
	if err != nil && ctx.Err() != nil {
		return ctx.Err()
	}

	view := BuildView(session, catalog)
	if view == nil {
		return nil
	}

	fp := view.Fingerprint()
	if fp == state.lastPrint {
		return nil // nada cambio desde el poll anterior
	}
	state.lastPrint = fp

	// El modo de juego no cambia dentro de una misma partida, asi que se pide
	// una vez y se reusa. Si falla seguimos sin el: es contexto, no un dato
	// imprescindible.
	if !state.modeKnown {
		if mode, err := c.Mode(ctx); err == nil {
			state.mode = mode
			state.modeKnown = true
		} else if ctx.Err() != nil {
			return ctx.Err()
		}
	}
	view.Mode = state.mode

	if h.OnChampSelect != nil {
		h.OnChampSelect(view)
	}
	return nil
}
