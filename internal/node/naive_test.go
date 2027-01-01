//go:build !no_naive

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

	"mikan/internal/panel/presets"
	"mikan/internal/panel/tlscert"
	"mikan/internal/proto"
)

// Reply with the identity Hikari uses for accounting. The destination never
// leaves the test, including for UDP over a CONNECT stream.
type naiveEcho struct{}

func (naiveEcho) NatTable() C.NatTable { return nil }

func (naiveEcho) HandleTCPConn(c net.Conn, m *C.Metadata) {
	defer c.Close()
	if _, err := io.ReadFull(c, make([]byte, 1)); err == nil {
		_, _ = io.WriteString(c, m.InUser)
	}
}

func (naiveEcho) HandleUDPPacket(p C.UDPPacket, m *C.Metadata) {
	defer p.Drop()
	_, _ = p.WriteBack([]byte(m.InUser), m.UDPAddr())
}

// Exercise both mihomo parsers, TLS with Hikari's self-signed leaf, and the
// username delivered by a real HTTPS or QUIC listener for both traffic types.
func TestNaiveRoundTrip(t *testing.T) {
	for _, tc := range []struct{ id, host string }{{"naive", "127.0.0.1"}, {"naive_quic", "naive.example"}} {
		t.Run(tc.id, func(t *testing.T) {
			src, err := presets.NewConfig(tc.id, "")
			if err != nil {
				t.Fatal(err)
			}
			tpl, err := proto.Parse(src)
			if err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			pair, err := tlscert.LoadOrCreateSelfSigned(dir, tc.host, time.Now())
			if err != nil {
				t.Fatal(err)
			}
			cert, key, pin, err := tlscert.PEM(dir)
			if err != nil {
				t.Fatal(err)
			}
			slots := []proto.Slot{{Name: "s1", Secret: "first"}, {Name: "s2", Secret: "S3cr3t+/="}}
			options, err := proto.Listener(tpl, tc.id, "127.0.0.1", "0", slots, proto.Cert{CertPath: cert, KeyPath: key}, proto.Options{})
			if err != nil {
				t.Fatal(err)
			}
			in, err := listener.ParseListener(options)
			if err != nil {
				t.Fatal(err)
			}
			if err := in.Listen(naiveEcho{}); err != nil {
				t.Fatal(err)
			}
			defer in.Close()
			addr, err := netip.ParseAddrPort(in.Address())
			if err != nil {
				t.Fatal(err)
			}
			input := proto.ClientInput{Name: tc.id, Host: addr.Addr().String(), Port: int(addr.Port()), Slot: slots[1], PinSHA256: pin, PinnedLeaf: pair.Leaf}
			if tc.host != input.Host {
				input.SNI = tc.host
			}
			client, err := proto.ClientConfig(tpl, input)
			if err != nil {
				t.Fatal(err)
			}
			out, err := adapter.ParseProxy(client.Mihomo)
			if err != nil {
				t.Fatal(err)
			}
			defer out.Close()
			if !out.SupportUDP() || !out.SupportUOT() {
				t.Fatal("proxy must route UDP through UoT")
			}
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			until, _ := ctx.Deadline()
			target := C.Metadata{NetWork: C.TCP, DstIP: netip.MustParseAddr("203.0.113.1"), DstPort: 443}
			conn, err := out.DialContext(ctx, &target)
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			_ = conn.SetDeadline(until)
			if _, err := conn.Write([]byte("x")); err != nil {
				t.Fatal(err)
			}
			buf := make([]byte, 16)
			if n, err := io.ReadFull(conn, buf[:len(input.Slot.Name)]); err != nil || string(buf[:n]) != input.Slot.Name {
				t.Fatalf("TCP username %q, error %v", buf[:n], err)
			}
			udp := C.Metadata{NetWork: C.UDP, DstIP: target.DstIP, DstPort: target.DstPort}
			pc, err := out.ListenPacketContext(ctx, &udp)
			if err != nil {
				t.Fatal(err)
			}
			defer pc.Close()
			_ = pc.SetDeadline(until)
			if _, err := pc.WriteTo([]byte("x"), udp.UDPAddr()); err != nil {
				t.Fatal(err)
			}
			if n, _, err := pc.ReadFrom(buf); err != nil || string(buf[:n]) != input.Slot.Name {
				t.Fatalf("UoT username %q, error %v", buf[:n], err)
			}
		})
	}
}
