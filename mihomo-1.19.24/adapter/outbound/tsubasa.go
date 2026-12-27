package outbound

import (
	"context"
	"errors"
	"github.com/AFK-in-RL/tsubasa/crypto"
	"github.com/AFK-in-RL/tsubasa/relay"
	C "github.com/metacubex/mihomo/constant"
	"net"
	"strconv"
	"sync"
	"time"
)

type TsubasaServerOption struct {
	Server string `proxy:"server"`
	Port   int    `proxy:"port"`
}

type TsubasaOption struct {
	BasicOption
	Name     string                `proxy:"name"`
	Server   string                `proxy:"server,omitempty"`
	Port     int                   `proxy:"port,omitempty"`
	Servers  []TsubasaServerOption `proxy:"servers,omitempty"`
	Password string                `proxy:"password"`
	UDP      bool                  `proxy:"udp,omitempty"`
	MTU      int                   `proxy:"mtu,omitempty"`
	Paths    int                   `proxy:"paths,omitempty"`
	FEC      struct {
		Enabled bool    `proxy:"enabled,omitempty"`
		Gen     int     `proxy:"gen,omitempty"`
		Min     int     `proxy:"min,omitempty"`
		Target  float64 `proxy:"target,omitempty"`
		HARQ    bool    `proxy:"harq,omitempty"`
	} `proxy:"fec,omitempty"`
	Obfs struct {
		Enabled bool   `proxy:"enabled,omitempty"`
		Prefix  string `proxy:"prefix,omitempty"`
	} `proxy:"obfs,omitempty"`
}

// Stream-only sessions have no local IP packet producer.
type idlePackets struct{}

func (idlePackets) ReadPacket() ([]byte, error) {
	time.Sleep(50 * time.Millisecond)
	return nil, relay.ErrNoPacket
}
func (idlePackets) WritePacket([]byte) error { return nil }
func (idlePackets) Close() error             { return nil }

type Tsubasa struct {
	*Base
	cfg     relay.Config
	ctx     context.Context
	cancel  context.CancelFunc
	mu      sync.Mutex
	session *relay.Client
	pending chan struct{}
	failure error
	retry   time.Time
	servers []string
}

func NewTsubasa(o TsubasaOption) (*Tsubasa, error) {

	if o.Password == "" {
		return nil, errors.New("missing tsubasa password")
	}
	candidates := o.Servers
	if len(candidates) == 0 {
		candidates = []TsubasaServerOption{{Server: o.Server, Port: o.Port}}
	}
	var endpoints []string
	seen := make(map[string]bool)
	for _, candidate := range candidates {
		if candidate.Server == "" || candidate.Port < 1 || candidate.Port > 65535 {
			return nil, errors.New("invalid tsubasa endpoint")
		}
		endpoint := net.JoinHostPort(candidate.Server, strconv.Itoa(candidate.Port))
		if !seen[endpoint] {
			seen[endpoint] = true
			endpoints = append(endpoints, endpoint)
		}
	}
	if len(endpoints) == 0 {
		return nil, errors.New("missing tsubasa server")
	}
	if o.MTU == 0 {
		o.MTU = 1452
	}
	if o.Paths == 0 {
		o.Paths = 1
	}
	if o.FEC.Gen == 0 {
		o.FEC.Gen = 16
	}
	win, err := relay.ParseWindowIPTotal("auto")
	if err != nil {
		return nil, err
	}
	pol, err := relay.ParsePolicy("auto")
	if err != nil {
		return nil, err
	}
	cfg := relay.Config{PSK: crypto.DerivePSK(o.Password), Win: win, Policy: pol, MaxWire: o.MTU, Paths: o.Paths, Calibrate: true, Reorder: true,
		Obfs: o.Obfs.Enabled, ObfsPrefix: o.Obfs.Prefix,
		FEC: relay.FECConfig{Enabled: o.FEC.Enabled, MaxGen: o.FEC.Gen, MinRedundancy: o.FEC.Min, ResidualTarget: o.FEC.Target, HARQ: o.FEC.HARQ}}
	cfg.Calib.DiscoverMTU = true
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	return &Tsubasa{Base: NewBase(BaseOption{Name: o.Name, Addr: endpoints[0], Type: C.Tsubasa, UDP: o.UDP, ProviderName: o.ProviderName}), cfg: cfg, ctx: ctx, cancel: cancel, servers: endpoints}, nil
}

func (t *Tsubasa) connect(done chan struct{}) {
	var c *relay.Client
	var addrs []*net.UDPAddr
	var err error
	for _, endpoint := range t.servers {
		var addr *net.UDPAddr
		addr, err = resolveUDPAddr(t.ctx, "udp", endpoint, C.IPv4Prefer)
		if err != nil {
			continue
		}
		duplicate := false
		for _, existing := range addrs {
			if existing.String() == addr.String() {
				duplicate = true
				break
			}
		}
		if !duplicate {
			addrs = append(addrs, addr)
		}
	}
	if len(addrs) == 0 && err == nil {
		err = errors.New("tsubasa: no resolved server addresses")
	}
	if len(addrs) > 0 && t.ctx.Err() == nil {
		err = nil
		// The official relay client owns all multi-server failover decisions.
		c = relay.NewPacketClient(idlePackets{}, addrs, t.cfg, 15*time.Second)
		err = c.Start(t.ctx)
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if err == nil {
		t.session = c
	} else {
		t.retry = time.Now().Add(time.Second)
	}
	t.failure = err
	t.pending = nil
	close(done)
}
func (t *Tsubasa) DialContext(ctx context.Context, m *C.Metadata) (C.Conn, error) {
	c, err := t.getSession(ctx)
	if err != nil {
		return nil, err
	}
	conn, err := c.OpenStream(m.RemoteAddress())
	if err != nil {
		return nil, err
	}
	return NewConn(conn, t), nil
}
func (t *Tsubasa) getSession(ctx context.Context) (*relay.Client, error) {
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		t.mu.Lock()
		if t.ctx.Err() != nil {
			t.mu.Unlock()
			return nil, net.ErrClosed
		}
		if c := t.session; c != nil {
			t.mu.Unlock()
			return c, nil
		}
		if time.Now().Before(t.retry) {
			err := t.failure
			t.mu.Unlock()
			return nil, err
		}
		if t.pending == nil {
			t.pending = make(chan struct{})
			go t.connect(t.pending)
		}
		done := t.pending
		t.mu.Unlock()
		select {
		case <-done:
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-t.ctx.Done():
			return nil, net.ErrClosed
		}
	}
}
func (t *Tsubasa) Close() error {
	t.cancel()
	t.mu.Lock()
	done := t.pending
	t.mu.Unlock()
	if done != nil {
		<-done
	}
	t.mu.Lock()
	c := t.session
	t.mu.Unlock()
	if c != nil {
		c.Wait()
	}
	return nil
}
