package node

import (
	"context"
	"io"
	"net"
	"net/netip"
	"testing"
	"time"

	"github.com/metacubex/mihomo/adapter"
	C "github.com/metacubex/mihomo/constant"
	"github.com/metacubex/mihomo/listener"

	"mikan/internal/proto"
)

type snellEcho struct{ recordingTunnel }

func (*snellEcho) HandleTCPConn(c net.Conn, m *C.Metadata) {
	if m.InUser == "" {
		_, _ = io.Copy(c, c)
	}
}

// A client ID outside the slot registry must work through the shared listener.
// Use mihomo at both ends and terminate the request inside the node.
func TestSnellV6RoundTrip(t *testing.T) {
	tpl, err := proto.Parse("type: snell\nversion: 6\npsk: snell-test-secret\nmode: default\nmikan: {client: {userkey: example}}")
	if err != nil {
		t.Fatal(err)
	}
	l, err := proto.Listener(tpl, "snell-v6", "127.0.0.1", "0", nil, proto.Cert{}, proto.Options{})
	if err != nil {
		t.Fatal(err)
	}
	in, err := listener.ParseListener(l)
	if err != nil {
		t.Fatal(err)
	}
	reg := NewRegistry("e", 0, time.Minute, time.Now)
	reg.SetShared([]string{"snell-v6"})
	if err := in.Listen(&Tunnel{inner: &snellEcho{}, reg: reg}); err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	addr, err := netip.ParseAddrPort(in.Address())
	if err != nil {
		t.Fatal(err)
	}
	client, err := proto.ClientConfig(tpl, proto.ClientInput{Name: "Snell", Host: addr.Addr().String(), Port: int(addr.Port())})
	if err != nil {
		t.Fatal(err)
	}
	out, err := adapter.ParseProxy(client.Mihomo)
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	conn, err := out.DialContext(ctx, &C.Metadata{NetWork: C.TCP, Host: "echo.invalid", DstPort: 443})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	deadline, _ := ctx.Deadline()
	if err := conn.SetDeadline(deadline); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Write([]byte("ping")); err != nil {
		t.Fatal(err)
	}
	var reply [4]byte
	if _, err := io.ReadFull(conn, reply[:]); err != nil || string(reply[:]) != "ping" {
		t.Fatalf("Snell reply %q, error %v", reply, err)
	}
}
