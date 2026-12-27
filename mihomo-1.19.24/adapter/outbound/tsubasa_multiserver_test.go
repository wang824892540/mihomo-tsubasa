package outbound

import "testing"

func TestTsubasaMultiServerOptions(t *testing.T) {
	o := TsubasaOption{
		Name: "multi", Password: "test", UDP: true, MTU: 1452, Paths: 4,
		Servers: []TsubasaServerOption{
			{Server: "jp.nanoo.uk", Port: 15300},
			{Server: "us.nanoo.uk", Port: 15300},
			{Server: "jp.nanoo.uk", Port: 15300},
		},
	}
	proxy, err := NewTsubasa(o)
	if err != nil {
		t.Fatal(err)
	}
	defer proxy.Close()
	if len(proxy.servers) != 2 || proxy.servers[0] != "jp.nanoo.uk:15300" || proxy.servers[1] != "us.nanoo.uk:15300" {
		t.Fatalf("official server list = %#v", proxy.servers)
	}
}

func TestTsubasaSingleServerCompatibility(t *testing.T) {
	proxy, err := NewTsubasa(TsubasaOption{Name: "single", Server: "jp.nanoo.uk", Port: 15300, Password: "test"})
	if err != nil {
		t.Fatal(err)
	}
	defer proxy.Close()
	if len(proxy.servers) != 1 || proxy.servers[0] != "jp.nanoo.uk:15300" {
		t.Fatalf("servers = %#v", proxy.servers)
	}
}

func TestTsubasaRejectsBadServerEntry(t *testing.T) {
	for _, servers := range [][]TsubasaServerOption{
		{{Server: "jp.nanoo.uk", Port: 0}},
		{{Server: "", Port: 15300}},
	} {
		if _, err := NewTsubasa(TsubasaOption{Name: "bad", Password: "test", Servers: servers}); err == nil {
			t.Fatalf("accepted %#v", servers)
		}
	}
}
