package outbound

import (
	"context"
	"errors"
	C "github.com/metacubex/mihomo/constant"
	"net"
	"testing"
)

func TestTsubasaLifecycle(t *testing.T) {
	o := TsubasaOption{Name: "local", Server: "127.0.0.1", Port: 15300, Password: "test-only"}
	o.UDP = true
	if u, err := NewTsubasa(o); err != nil || !u.SupportUDP() {
		t.Fatal("UDP unavailable", err)
	} else {
		u.Close()
	}
	o.UDP = false
	a, err := NewTsubasa(o)
	if err != nil {
		t.Fatal(err)
	}
	if a.Type() != C.Tsubasa || a.SupportUDP() {
		t.Fatal("incorrect capabilities")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err = a.DialContext(ctx, &C.Metadata{}); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	a.Close()
	a.Close()
	if _, err = a.DialContext(context.Background(), &C.Metadata{}); !errors.Is(err, net.ErrClosed) {
		t.Fatal(err)
	}
}
