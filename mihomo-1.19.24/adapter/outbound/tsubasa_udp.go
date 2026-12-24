package outbound

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"os"
	"sync"
	"time"

	"github.com/AFK-in-RL/tsubasa/relay"
	C "github.com/metacubex/mihomo/constant"
)

func (t *Tsubasa) ListenPacketContext(ctx context.Context, m *C.Metadata) (C.PacketConn, error) {
	if !t.SupportUDP() {
		return nil, errors.New("tsubasa: UDP disabled")
	}
	if err := t.ResolveUDP(ctx, m); err != nil {
		return nil, err
	}
	c, err := t.getSession(ctx)
	if err != nil {
		return nil, err
	}
	if !c.DatagramsAvailable() {
		return nil, errors.New("tsubasa: exit did not negotiate datagrams")
	}
	p := newTsubasaPackets(c.OpenUDP)
	p.stop = context.AfterFunc(t.ctx, func() { p.shutdown() })
	return newPacketConn(p, t), nil
}

type tsReply struct {
	data []byte
	src  netip.AddrPort
}
type tsFlow struct {
	relay.DatagramFlow
	last time.Time
}
type tsPackets struct {
	mu            sync.Mutex
	flows         map[netip.AddrPort]*tsFlow
	open          func(string) (relay.DatagramFlow, error)
	replies       chan tsReply
	done, changed chan struct{}
	rd, wd        time.Time
	stop          func() bool
}

func newTsubasaPackets(open func(string) (relay.DatagramFlow, error)) *tsPackets {
	return &tsPackets{open: open, flows: make(map[netip.AddrPort]*tsFlow), replies: make(chan tsReply, 128), done: make(chan struct{}), changed: make(chan struct{})}
}
func (p *tsPackets) LocalAddr() net.Addr { return &net.UDPAddr{IP: net.IPv4zero} }
func (p *tsPackets) Close() error {
	if p.stop != nil {
		p.stop()
	}
	p.shutdown()
	return nil
}
func (p *tsPackets) shutdown() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.flows == nil {
		return
	}
	close(p.done)
	for _, f := range p.flows {
		f.Close()
	}
	p.flows = nil
}
func (p *tsPackets) WriteTo(b []byte, addr net.Addr) (int, error) {
	a, ok := addr.(*net.UDPAddr)
	if !ok || a == nil || !a.AddrPort().IsValid() || a.Port <= 0 || a.Port > 65535 {
		return 0, net.InvalidAddrError("UDP destination required")
	}
	k := a.AddrPort()
	k = netip.AddrPortFrom(k.Addr().Unmap(), k.Port())
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.flows == nil {
		return 0, net.ErrClosed
	}
	if !p.wd.IsZero() && !time.Now().Before(p.wd) {
		return 0, os.ErrDeadlineExceeded
	}
	f := p.flows[k]
	if f == nil {
		if len(p.flows) >= 64 {
			var victim netip.AddrPort
			for key, v := range p.flows {
				if !victim.IsValid() || v.last.Before(p.flows[victim].last) {
					victim = key
				}
			}
			p.flows[victim].Close()
			delete(p.flows, victim)
		}
		stream, err := p.open(k.String())
		if err != nil {
			return 0, err
		}
		f = &tsFlow{stream, time.Now()}
		p.flows[k] = f
		go p.receive(k, f)
	}
	f.last = time.Now()
	if err := f.SendDatagram(b); err != nil {
		if !errors.Is(err, relay.ErrDatagramTooLarge) {
			delete(p.flows, k)
			f.Close()
		}
		return 0, err
	}
	return len(b), nil
}
func (p *tsPackets) receive(k netip.AddrPort, f *tsFlow) {
	defer func() {
		p.mu.Lock()
		if p.flows[k] == f {
			delete(p.flows, k)
			f.Close()
		}
		p.mu.Unlock()
	}()
	for {
		b, err := f.ReadDatagram()
		if err != nil {
			return
		}
		select {
		case p.replies <- tsReply{b, k}:
		case <-p.done:
			return
		default:
		}
	}
}
func (p *tsPackets) ReadFrom(b []byte) (int, net.Addr, error) {
	for {
		p.mu.Lock()
		rd, changed, closed := p.rd, p.changed, p.flows == nil
		p.mu.Unlock()
		if closed {
			return 0, nil, net.ErrClosed
		}
		var timeout <-chan time.Time
		var timer *time.Timer
		if !rd.IsZero() {
			if !time.Now().Before(rd) {
				return 0, nil, os.ErrDeadlineExceeded
			}
			timer = time.NewTimer(time.Until(rd))
			timeout = timer.C
		}
		select {
		case <-timeout:
			continue
		case <-changed:
			if timer != nil {
				timer.Stop()
			}
			continue
		case <-p.done:
			if timer != nil {
				timer.Stop()
			}
			return 0, nil, net.ErrClosed
		case r := <-p.replies:
			if timer != nil {
				timer.Stop()
			}
			return copy(b, r.data), net.UDPAddrFromAddrPort(r.src), nil
		}
	}
}
func (p *tsPackets) setDeadline(d time.Time, r, w bool) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.flows == nil {
		return net.ErrClosed
	}
	if r {
		p.rd = d
		close(p.changed)
		p.changed = make(chan struct{})
	}
	if w {
		p.wd = d
	}
	return nil
}
func (p *tsPackets) SetDeadline(d time.Time) error      { return p.setDeadline(d, true, true) }
func (p *tsPackets) SetReadDeadline(d time.Time) error  { return p.setDeadline(d, true, false) }
func (p *tsPackets) SetWriteDeadline(d time.Time) error { return p.setDeadline(d, false, true) }
