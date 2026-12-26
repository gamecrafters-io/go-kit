// Package netconn manages a single auto-reconnecting net.Conn using a
// context-bounded CSP state machine.
package netconn

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"time"

	"github.com/gamecrafters-io/go-kit/resilience/backoff"
)

// ErrUnavailable indicates that no healthy network connection is currently active.
var ErrUnavailable = errors.New("network connection unavailable")

// DialFunc establishes a network connection, matching (*net.Dialer).DialContext.
type DialFunc func(ctx context.Context, network, address string) (net.Conn, error)

// Manager maintains a single net.Conn and reconnects with backoff after write
// errors while Run(ctx) is active.
type Manager struct {
	dial    DialFunc
	network string
	address string
	backoff backoff.Strategy
	logger  *slog.Logger

	takeCh chan chan net.Conn
	putCh  chan error
}

// Option configures a Manager.
type Option func(*Manager)

// WithDialer overrides the DialFunc used to establish connections.
func WithDialer(fn DialFunc) Option {
	return func(m *Manager) {
		if fn != nil {
			m.dial = fn
		}
	}
}

// WithBackoff overrides the reconnection backoff strategy.
func WithBackoff(b backoff.Strategy) Option {
	return func(m *Manager) {
		if b != nil {
			m.backoff = b
		}
	}
}

// NewManager constructs a connection Manager for network and address.
// Call Run(ctx) to start managing the connection lifecycle.
func NewManager(network, address string, logger *slog.Logger, opts ...Option) *Manager {
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	var d net.Dialer
	m := &Manager{
		dial:    d.DialContext,
		network: network,
		address: address,
		backoff: backoff.NewFullJitter(500*time.Millisecond, 30*time.Second),
		logger:  logger,
		takeCh:  make(chan chan net.Conn),
		putCh:   make(chan error),
	}
	for _, opt := range opts {
		opt(m)
	}
	return m
}

// Write writes b to the currently active connection and reports any write error
// back to the reconnection loop.
func (m *Manager) Write(b []byte) (int, error) {
	reply := make(chan net.Conn, 1)
	select {
	case m.takeCh <- reply:
	default:
		// Fall back to blocking only briefly if Run is active; if not running, avoid hanging forever.
		timer := time.NewTimer(100 * time.Millisecond)
		select {
		case m.takeCh <- reply:
			timer.Stop()
		case <-timer.C:
			return 0, ErrUnavailable
		}
	}

	conn := <-reply
	if conn == nil {
		return 0, ErrUnavailable
	}
	n, err := conn.Write(b)
	if err != nil {
		select {
		case m.putCh <- err:
		default:
		}
	}
	return n, err
}

// Run dials and maintains the underlying connection until ctx is canceled,
// closing any active connection before returning ctx.Err().
func (m *Manager) Run(ctx context.Context) error {
	type dialResult struct {
		conn net.Conn
		err  error
	}

	var (
		conn        net.Conn
		attempt     int
		dialing     bool
		dialCh      = make(chan dialResult, 1)
		reconnectTm *time.Timer
		reconnectCh <-chan time.Time
	)

	stopTimer := func() {
		if reconnectTm != nil {
			reconnectTm.Stop()
			reconnectTm = nil
			reconnectCh = nil
		}
	}

	startDial := func() {
		if dialing {
			return
		}
		dialing = true
		go func() {
			c, err := m.dial(ctx, m.network, m.address)
			dialCh <- dialResult{conn: c, err: err}
		}()
	}

	startDial()

	defer func() {
		stopTimer()
		if conn != nil {
			_ = conn.Close()
		}
	}()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()

		case res := <-dialCh:
			dialing = false
			if ctx.Err() != nil {
				if res.conn != nil {
					_ = res.conn.Close()
				}
				return ctx.Err()
			}
			if res.err != nil {
				attempt++
				m.logger.LogAttrs(ctx, slog.LevelWarn, "dial failed", slog.String("addr", m.address), slog.Any("err", res.err))
				waitDur := max(m.backoff.Duration(attempt), time.Millisecond)
				reconnectTm = time.NewTimer(waitDur)
				reconnectCh = reconnectTm.C
				continue
			}
			attempt = 0
			conn = res.conn

		case <-reconnectCh:
			reconnectTm = nil
			reconnectCh = nil
			startDial()

		case reply := <-m.takeCh:
			reply <- conn

		case err := <-m.putCh:
			if err != nil && conn != nil {
				m.logger.LogAttrs(ctx, slog.LevelWarn, "connection write failed", slog.String("addr", m.address), slog.Any("err", err))
				_ = conn.Close()
				conn = nil
				stopTimer()
				startDial()
			}
		}
	}
}
