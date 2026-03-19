package turn

import (
	"context"
	"fmt"
	"net"
	"sync"
	"syscall"

	"github.com/pion/turn/v5"
)

type Creds struct {
	// Addr is the TURN server address.
	Addr string

	// STUN is the STUN server address.
	// If empty, Addr is used.
	STUN string

	// Network is the network to connect to the TURN server.
	// Defaults to "udp".
	Network string

	// Username / Credential for TURN long-term credential auth.
	Username   string
	Credential string
}

// Config holds all parameters needed to connect to and use a TURN server.
type Config struct {
	// Creds is the TURN server credentials.
	Creds Creds

	// Dialer is used to dial the TURN server.
	Dialer net.Dialer

	// IPv6 indicates whether to request IPv6 adress family to allocate.
	IPv6 bool

	// MaxAllocations is the maximum number of concurrent relay allocations.
	// If <= 0, 1 is used.
	MaxAllocations int
}

func (c Config) normalize() Config {
	c.MaxAllocations = max(c.MaxAllocations, 1)
	return c
}

func New(cfg Config) *Listener {
	cfg = cfg.normalize()
	fam := turn.RequestedAddressFamilyIPv4
	if cfg.IPv6 {
		fam = turn.RequestedAddressFamilyIPv6
	}
	return &Listener{
		creds:  cfg.Creds,
		dialer: cfg.Dialer,
		family: fam,
		limit:  uint(cfg.MaxAllocations),
	}
}

type Listener struct {
	creds  Creds
	dialer net.Dialer
	family turn.RequestedAddressFamily

	mut    sync.Mutex
	idle   []*serverConn
	limit  uint
	allocs uint
}

func (l *Listener) Listen(ctx context.Context) (net.PacketConn, error) {
	l.mut.Lock()

	if l.allocs >= l.limit {
		l.mut.Unlock()
		return nil, fmt.Errorf("turn: too many allocations: %w", syscall.ENOSPC)
	}

	var conn *serverConn
	if n := len(l.idle); n > 0 {
		conn = l.idle[n-1]
		l.idle = l.idle[:n-1]
	}

	l.allocs++
	l.mut.Unlock()

	if conn == nil {
		var err error
		conn, err = l.dialConn(ctx)
		if err != nil {
			l.mut.Lock()
			l.allocs--
			l.mut.Unlock()
			return nil, err
		}
	}

	r, err := conn.client.Allocate()
	if err != nil {
		l.releaseConn(conn)
		return nil, err
	}

	return &relay{
		PacketConn: r,
		factory:    l,
		conn:       conn,
	}, nil
}

func (l *Listener) dialConn(ctx context.Context) (*serverConn, error) {
	network := l.creds.Network
	if network == "" {
		network = "udp"
	}
	raw, err := l.dialer.DialContext(ctx, network, l.creds.Addr)
	if err != nil {
		return nil, err
	}

	var lconn net.PacketConn
	if udp, ok := raw.(*net.UDPConn); ok {
		// Suppress UDP WriteTo errors on connected UDPConn.
		lconn = &udpConn{UDPConn: udp}
	} else {
		lconn = turn.NewSTUNConn(raw)
	}

	client, err := l.dialClient(lconn)
	if err != nil {
		return nil, err
	}

	return &serverConn{
		client: client,
		socket: lconn,
	}, nil
}

type udpConn struct {
	*net.UDPConn
}

func (u *udpConn) WriteTo(payload []byte, _ net.Addr) (n int, err error) {
	return u.UDPConn.Write(payload)
}

func (l *Listener) dialClient(lconn net.PacketConn) (*turn.Client, error) {
	stun := l.creds.STUN
	if stun == "" {
		stun = l.creds.Addr
	}
	client, err := turn.NewClient(&turn.ClientConfig{
		STUNServerAddr:         stun,
		TURNServerAddr:         l.creds.Addr,
		Username:               l.creds.Username,
		Password:               l.creds.Credential,
		RequestedAddressFamily: l.family,
		Conn:                   lconn,
	})
	if err != nil {
		return nil, fmt.Errorf("turn: new client: %w", err)
	}

	if err := client.Listen(); err != nil {
		client.Close()
		return nil, fmt.Errorf("turn: client listen: %w", err)
	}

	return client, nil
}

func (l *Listener) releaseConn(conn *serverConn) {
	l.mut.Lock()
	l.allocs--
	l.idle = append(l.idle, conn)
	l.mut.Unlock()
}
