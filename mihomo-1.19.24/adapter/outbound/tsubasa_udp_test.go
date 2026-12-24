package outbound

import (
	"errors"
	"github.com/AFK-in-RL/tsubasa/relay"
	"net"
	"os"
	"testing"
	"time"
)

type echoDatagrams struct{ ch chan []byte }

func (f *echoDatagrams) SendDatagram(b []byte) error { f.ch <- append([]byte{}, b...); return nil }
func (f *echoDatagrams) ReadDatagram() ([]byte, error) {
	b, ok := <-f.ch
	if !ok || b == nil {
		return nil, net.ErrClosed
	}
	return b, nil
}
func (f *echoDatagrams) Close() error                    { close(f.ch); return nil }
func (f *echoDatagrams) SetReadDeadline(time.Time) error { return nil }
func TestTsubasaPackets(t *testing.T) {
	p := newTsubasaPackets(func(string) (relay.DatagramFlow, error) { return &echoDatagrams{make(chan []byte, 4)}, nil })
	defer p.Close()
	p.SetDeadline(time.Now().Add(2 * time.Second))
	for _, port := range []int{53, 123} {
		a := &net.UDPAddr{IP: net.IPv4(192, 0, 2, 1), Port: port}
		if _, err := p.WriteTo([]byte{byte(port)}, a); err != nil {
			t.Fatal(err)
		}
	}
	buf := make([]byte, 32)
	seen := map[int]bool{}
	for range 2 {
		n, a, err := p.ReadFrom(buf)
		if err != nil || n != 1 || int(buf[0]) != a.(*net.UDPAddr).Port {
			t.Fatal(n, a, err)
		}
		seen[int(buf[0])] = true
	}
	if !seen[53] || !seen[123] {
		t.Fatal(seen)
	}
	p.SetDeadline(time.Now().Add(-time.Second))
	if _, _, err := p.ReadFrom(buf); !errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatal(err)
	}
	p.SetDeadline(time.Time{})
	done := make(chan error, 1)
	go func() { _, _, err := p.ReadFrom(buf); done <- err }()
	p.Close()
	select {
	case err := <-done:
		if !errors.Is(err, net.ErrClosed) {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("read stuck")
	}
}

func TestTsubasaReopen(t *testing.T) {
	opens := 0
	p := newTsubasaPackets(func(dst string) (relay.DatagramFlow, error) {
		if dst != "192.0.2.1:53" {
			t.Fatalf("mapped address leaked: %s", dst)
		}
		opens++
		return &echoDatagrams{make(chan []byte, 2)}, nil
	})
	defer p.Close()
	a := &net.UDPAddr{IP: net.IPv4(192, 0, 2, 1), Port: 53}
	if _, err := p.WriteTo([]byte{1}, a); err != nil {
		t.Fatal(err)
	}
	p.mu.Lock()
	for _, f := range p.flows {
		f.DatagramFlow.(*echoDatagrams).ch <- nil
	}
	p.mu.Unlock()
	limit := time.Now().Add(time.Second)
	for {
		p.mu.Lock()
		empty := len(p.flows) == 0
		p.mu.Unlock()
		if empty {
			break
		}
		if time.Now().After(limit) {
			t.Fatal("failed to discard ended flow")
		}
		time.Sleep(time.Millisecond)
	}
	if _, err := p.WriteTo([]byte{2}, a); err != nil || opens != 2 {
		t.Fatal(err, opens)
	}
}
