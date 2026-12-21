package idle

import (
	"context"
	"time"

	"apontador/internal/clock"
)

// Handler receives the Monitor's callbacks. They run synchronously inside
// Tick, on the goroutine that calls it.
type Handler interface {
	// OnIdle reports the start of an idle period: the last keyboard or mouse
	// input, or the last check before a suspension.
	OnIdle(lastActivity time.Time)
	// OnHeartbeat reports that the app is alive at now.
	OnHeartbeat(now time.Time)
}

// Config holds the Monitor's intervals.
type Config struct {
	Threshold         time.Duration // idle time that counts as inactivity
	PollInterval      time.Duration // time between ticks in Run
	SuspendGap        time.Duration // gap between ticks that means a suspension
	HeartbeatInterval time.Duration // time between heartbeats
}

// DefaultConfig returns the intervals of ADR-0006 and ADR-0007.
func DefaultConfig() Config {
	return Config{
		Threshold:         5 * time.Minute,
		PollInterval:      5 * time.Second,
		SuspendGap:        60 * time.Second,
		HeartbeatInterval: 30 * time.Second,
	}
}

// Monitor turns idle durations and clock gaps into Handler callbacks.
type Monitor struct {
	detector Detector
	clock    clock.Clock
	handler  Handler
	cfg      Config

	// reported is true while the current idle period has been reported.
	reported bool
	// lastTick is the instant of the previous Tick; valid when ticked.
	lastTick time.Time
	ticked   bool
	// lastHeartbeat is the instant of the last OnHeartbeat; valid when
	// heartbeatSent.
	lastHeartbeat time.Time
	heartbeatSent bool
}

// NewMonitor returns a Monitor. A zero or negative field of cfg takes its
// value from DefaultConfig, so an incomplete Config never disables detection
// nor makes Run fail.
func NewMonitor(d Detector, clk clock.Clock, h Handler, cfg Config) *Monitor {
	return &Monitor{detector: d, clock: clk, handler: h, cfg: cfg.withDefaults()}
}

func (c Config) withDefaults() Config {
	def := DefaultConfig()
	orDefault := func(v, fallback time.Duration) time.Duration {
		if v <= 0 {
			return fallback
		}
		return v
	}
	return Config{
		Threshold:         orDefault(c.Threshold, def.Threshold),
		PollInterval:      orDefault(c.PollInterval, def.PollInterval),
		SuspendGap:        orDefault(c.SuspendGap, def.SuspendGap),
		HeartbeatInterval: orDefault(c.HeartbeatInterval, def.HeartbeatInterval),
	}
}

// Tick runs one check at clk.Now(), in order: suspension, inactivity and
// heartbeat. At most one OnIdle is reported per idle period, whichever way it
// was detected. Tick is synchronous and not safe for concurrent use; Run calls
// it from a single goroutine.
func (m *Monitor) Tick() {
	now := m.clock.Now()
	m.checkSuspension(now)
	m.checkInactivity(now)
	m.sendHeartbeat(now)
	m.lastTick, m.ticked = now, true
}

// checkSuspension treats a gap longer than SuspendGap since the previous tick
// as a suspension: the idle period started at that tick (RN-09). It is not
// reported again if the period was already reported.
func (m *Monitor) checkSuspension(now time.Time) {
	if !m.ticked || m.reported || now.Sub(m.lastTick) <= m.cfg.SuspendGap {
		return
	}
	m.reported = true
	m.handler.OnIdle(m.lastTick)
}

// checkInactivity reports idle time of at least Threshold once per idle
// period, at the last input (RN-07). Idle time below Threshold means the user
// is back and ends the period. A detector error says nothing either way.
func (m *Monitor) checkInactivity(now time.Time) {
	d, err := m.detector.IdleDuration()
	if err != nil {
		return
	}
	if d < m.cfg.Threshold {
		m.reported = false
		return
	}
	if !m.reported {
		m.reported = true
		m.handler.OnIdle(now.Add(-d))
	}
}

// sendHeartbeat calls OnHeartbeat on the first tick and then whenever
// HeartbeatInterval has passed since the last one (RN-10).
func (m *Monitor) sendHeartbeat(now time.Time) {
	if m.heartbeatSent && now.Sub(m.lastHeartbeat) < m.cfg.HeartbeatInterval {
		return
	}
	m.lastHeartbeat, m.heartbeatSent = now, true
	m.handler.OnHeartbeat(now)
}

// Run calls Tick right away and then every PollInterval, on the calling
// goroutine, until ctx is done. It does not tick if ctx is already done.
func (m *Monitor) Run(ctx context.Context) {
	ticker := time.NewTicker(m.cfg.PollInterval)
	defer ticker.Stop()
	for {
		if ctx.Err() != nil {
			return
		}
		m.Tick()
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
