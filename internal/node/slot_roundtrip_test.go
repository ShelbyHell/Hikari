package node

import (
	"context"
	"errors"
	"io"
	"net"
	"net/netip"
	"testing"
	"time"

	"github.com/metacubex/mihomo/adapter"
	C "github.com/metacubex/mihomo/constant"
	"github.com/metacubex/mihomo/listener"

	"mikan/internal/nodeapi"
	"mikan/internal/panel/presets"
	"mikan/internal/panel/secure"
	"mikan/internal/proto"
)

// Each transport must carry both TCP streams and UDP datagrams with the
// authenticated user's alias, even when only one kind of socket is bound.
func TestSudokuV2RoundTrip(t *testing.T) {
	src, err := presets.NewConfig("sudoku_v2", "")
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"on", "off", "force", "httpmask"} {
		t.Run(mode, func(t *testing.T) {
			tpl, err := proto.Parse(src)
			if err != nil {
				t.Fatal(err)
			}
			if mode == "httpmask" {
				tpl["httpmask"] = map[string]any{"disable": false}
			} else {
				tpl["udp-mode"] = mode
			}
			checkSlotRoundTrip(t, tpl, proto.Cert{}, proto.ClientInput{Name: "sudoku-v2"})
		})
	}
}

// Reply with the identity Hikari uses for accounting. Signal after Write
// returns so the registry has counted the reply before the test reads it.
type slotEcho struct{ done chan struct{} }

func (slotEcho) NatTable() C.NatTable { return nil }

func (e slotEcho) HandleTCPConn(c net.Conn, m *C.Metadata) {
	defer c.Close()
	if _, err := io.ReadFull(c, make([]byte, 1)); err == nil {
		_, _ = io.WriteString(c, m.InUser)
	}
	e.done <- struct{}{}
	// Closing a QUIC stream immediately can cancel a pending reply.
	// Let the client close after reading.
	_, _ = io.Copy(io.Discard, c)
}

func (e slotEcho) HandleUDPPacket(p C.UDPPacket, m *C.Metadata) {
	defer p.Drop()
	_, _ = p.WriteBack([]byte(m.InUser), m.UDPAddr())
	e.done <- struct{}{}
}

func checkSlotRoundTrip(t *testing.T, tpl proto.Template, cert proto.Cert, input proto.ClientInput) {
	t.Helper()
	slots := []nodeapi.Slot{
		{Name: "s000001", UUID: "00000000-0000-4000-8000-000000000001", Secret: secure.Token(32)},
		{Name: "s000002", UUID: "00000000-0000-4000-8000-000000000002", Secret: secure.Token(32)},
	}
	input.Slot = slots[1]
	user := input.Slot.Name
	want := nodeapi.Traffic{Up: 2, Down: int64(2 * len(user))}
	reg := NewRegistry("e", 0, time.Minute, time.Now)
	reg.SetSlots(slots)
	reg.SetPolicies("e", []nodeapi.Policy{
		{Slot: slots[0].Name, Allowed: true, QuotaRemaining: -1},
		{Slot: user, Allowed: true, Inbounds: []string{input.Name}, DeviceLimit: 1, QuotaRemaining: want.Up + want.Down},
	})
	inbound := nodeapi.Inbound{Name: input.Name, Listen: "127.0.0.1", Port: "0", Config: tpl.JSON()}
	cfg, err := listenerFor(inbound, slots, cert, proto.Options{})
	if err != nil {
		t.Fatal(err)
	}
	in, err := listener.ParseListener(cfg)
	if err != nil {
		t.Fatal(err)
	}
	echo := slotEcho{done: make(chan struct{}, 2)}
	tun := &Tunnel{inner: echo, reg: reg}
	// Sudoku in dual mode needs the same ephemeral port free on TCP and UDP.
	for attempt := 0; ; attempt++ {
		err = in.Listen(tun)
		if err == nil {
			break
		}
		var op *net.OpError
		if attempt >= 9 || !errors.As(err, &op) || op.Op != "listen" {
			t.Fatal(err)
		}
	}
	defer in.Close()
	addr, err := netip.ParseAddrPort(in.Address())
	if err != nil {
		t.Fatal(err)
	}
	input.Host, input.Port = addr.Addr().String(), int(addr.Port())
	client, err := proto.ClientConfig(tpl, input)
	if err != nil {
		t.Fatal(err)
	}
	out, err := adapter.ParseProxy(client.Mihomo)
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	if !out.SupportUDP() || tpl.Type() == "naive" && !out.SupportUOT() {
		t.Fatal("proxy must support UDP")
	}
	exchangeSlot(t, out, user)
	for range 2 {
		select {
		case <-echo.done:
		case <-time.After(time.Second):
			t.Fatal("reply not counted")
		}
	}
	if got := reg.Counters().Slots; len(got) != 1 || got[user] != want {
		t.Fatalf("traffic %v, want %s: %+v", got, user, want)
	}
	if devices := reg.Activity().Clients; len(devices) != 1 || devices[0].Slot != user || devices[0].IP != input.Host {
		t.Fatalf("expected a single device for %s at %s, got %v", user, input.Host, devices)
	}
	if reg.admit(user, input.Name, input.Host, false) != nil || reg.admit(slots[0].Name, input.Name, input.Host, false) == nil {
		t.Fatal("only the active user's quota should be exhausted")
	}
}

func exchangeSlot(t *testing.T, out C.Proxy, user string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	until, _ := ctx.Deadline()
	target := C.Metadata{NetWork: C.TCP, DstIP: netip.MustParseAddr("203.0.113.1"), DstPort: 443}
	conn, err := out.DialContext(ctx, &target)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := conn.SetReadDeadline(until); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Write([]byte("x")); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 16)
	if n, err := io.ReadFull(conn, buf[:len(user)]); err != nil || string(buf[:n]) != user {
		t.Fatalf("TCP username %q, error %v", buf[:n], err)
	}
	udp := C.Metadata{NetWork: C.UDP, DstIP: target.DstIP, DstPort: target.DstPort}
	pc, err := out.ListenPacketContext(ctx, &udp)
	if err != nil {
		t.Fatal(err)
	}
	defer pc.Close()
	if err := pc.SetReadDeadline(until); err != nil {
		t.Fatal(err)
	}
	if _, err := pc.WriteTo([]byte("x"), udp.UDPAddr()); err != nil {
		t.Fatal(err)
	}
	if n, _, err := pc.ReadFrom(buf); err != nil || string(buf[:n]) != user {
		t.Fatalf("UDP username %q, error %v", buf[:n], err)
	}
}
