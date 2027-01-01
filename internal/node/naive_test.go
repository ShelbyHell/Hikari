//go:build !no_naive

package node

import (
	"testing"
	"time"

	"mikan/internal/panel/presets"
	"mikan/internal/panel/tlscert"
	"mikan/internal/proto"
)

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
			input := proto.ClientInput{Name: tc.id, PinSHA256: pin, PinnedLeaf: pair.Leaf}
			if tc.host != "127.0.0.1" {
				input.SNI = tc.host
			}
			checkSlotRoundTrip(t, tpl, proto.Cert{CertPath: cert, KeyPath: key}, input)
		})
	}
}
