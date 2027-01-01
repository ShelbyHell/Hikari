package presets

import (
	"crypto/rand"
	"encoding/base64"
	"net"
	"strings"

	"mikan/internal/panel/secure"
	"mikan/internal/proto"
)

// CloneTemplate works from the saved template, including edits after creation.
// Only the panel handles the old and new credentials.
func CloneTemplate(src string) (proto.Template, error) {
	t, err := proto.Parse(src)
	if err != nil {
		return nil, err
	}
	// The source can be behind its node's router or a separate front end.
	if err := proto.SetSNI443(t, false); err != nil {
		return nil, err
	}
	if err := proto.Validate(t, proto.Options{AnyDest: true}); err != nil {
		return nil, err
	}
	tuning, xhttp := proto.XHTTPOf(t)
	if ext, ok := t["mikan"].(map[string]any); ok {
		fp := t.Ext().Client.Fingerprint
		delete(ext, "client")
		if len(ext) == 0 {
			delete(t, "mikan")
		}
		if fp != "" && proto.UsesFingerprint(t) {
			if err := proto.SetFingerprint(t, fp); err != nil {
				return nil, err
			}
		}
	}
	if xhttp {
		// Rebuild from supported tuning fields, leaving the old Host and
		// any hand-written headers at the source.
		t["xhttp-config"] = map[string]any{"path": randomPath()}
		if err := proto.SetXHTTP(t, tuning); err != nil {
			return nil, err
		}
	}
	if _, ok := t["ws-path"]; ok {
		t["ws-path"] = randomPath()
	}
	if _, ok := t["grpc-service-name"]; ok {
		t["grpc-service-name"] = strings.ToLower(secure.Token(8))
	}
	if old, ok := t["reality-config"].(map[string]any); ok {
		dest, _ := Dest(t)
		host, _, _ := net.SplitHostPort(dest)
		local := !proto.PublicHost(host)
		if local {
			dest = DefaultDest
		}
		rc, err := NewReality(dest)
		if err != nil {
			return nil, err
		}
		if !local {
			rc["server-names"] = old["server-names"]
		}
		for _, k := range []string{"max-time-difference", "limit-fallback-upload", "limit-fallback-download"} {
			if v, ok := old[k]; ok {
				rc[k] = v
			}
		}
		t["reality-config"] = rc
	}
	switch t.Type() {
	case "hysteria2":
		if _, ok := t["obfs-password"]; ok {
			t["obfs-password"] = secure.Token(24)
		}
	case "sudoku":
		t["key"] = secure.Token(32)
	case "sudoku-v2":
		t["key"], err = newX25519()
	case "snell":
		t["psk"] = secure.Token(32)
	case "shadowsocks":
		// Validate already checked the size against the selected cipher.
		key, _ := base64.StdEncoding.DecodeString(t["password"].(string))
		_, err = rand.Read(key)
		t["password"] = base64.StdEncoding.EncodeToString(key)
	case "vless":
		if d, _ := t["decryption"].(string); d != "" && d != "none" {
			t["decryption"], err = rotateDecryption(d)
		}
	}
	if err != nil {
		return nil, err
	}
	return t, nil
}

// Preserve the validated mode, ticket, padding and key types in a custom
// VLESS Encryption chain. Replace every X25519 key and ML-KEM seed.
func rotateDecryption(d string) (string, error) {
	parts := strings.Split(d, ".")
	for i := 3; i < len(parts); i++ {
		if len(parts[i]) < 20 {
			continue
		}
		raw, err := base64.RawURLEncoding.DecodeString(parts[i])
		if err != nil {
			return "", err
		}
		if len(raw) == 32 {
			parts[i], err = newX25519()
		} else {
			_, err = rand.Read(raw)
			parts[i] = base64.RawURLEncoding.EncodeToString(raw)
		}
		if err != nil {
			return "", err
		}
	}
	return strings.Join(parts, "."), nil
}
