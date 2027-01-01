package proto

import (
	"crypto/ecdh"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"math"
	"strconv"
)

type paddingBounds struct {
	min, max int
	rate     float64
}

// mihomo's weakly typed decoder also accepted quoted integers in v1 templates.
func legacyPercent(v any) (int, bool) {
	if s, ok := v.(string); ok {
		n, err := strconv.ParseInt(s, 0, 32)
		return int(n), err == nil
	}
	return toInt(v)
}

// Old templates stay editable without rewriting stored keys. Since 1.19.36
// the only configurable bound is the upper probability, expressed as a fraction.
func sudokuPadding(t Template) (paddingBounds, error) {
	rawMin, hasMin := t["padding-min"]
	rawMax, hasMax := t["padding-max"]
	if raw, set := t["padding-rate"]; set {
		rate, ok := raw.(float64)
		if !ok {
			n, integer := toInt(raw)
			rate, ok = float64(n), integer
		}
		if hasMin || hasMax || !ok || math.IsNaN(rate) || rate < 0 || rate > 1 {
			return paddingBounds{}, fail("sudoku_padding", "padding-rate")
		}
		return paddingBounds{max: int(math.Round(rate * 100)), rate: rate}, nil
	}
	// Match v1.19.35 ResolvePadding when only one legacy bound was set.
	lo, hi := 10, 30
	if hasMin {
		n, ok := legacyPercent(rawMin)
		if !ok || n < 0 || n > 100 {
			return paddingBounds{}, fail("sudoku_padding", "padding-min")
		}
		lo, hi = n, max(n, hi)
	}
	if hasMax {
		n, ok := legacyPercent(rawMax)
		if !ok || n < 0 || n > 100 || (hasMin && n < lo) {
			return paddingBounds{}, fail("sudoku_padding", "padding-max")
		}
		lo, hi = min(lo, n), n
	}
	return paddingBounds{min: lo, max: hi, rate: float64(hi) / 100}, nil
}

func validateSudokuV2(t Template) error {
	raw, err := base64.RawURLEncoding.Strict().DecodeString(t.str("key"))
	if err != nil || len(raw) != 32 {
		return fail("sudoku_v2_key", "key")
	}
	if mode, set := t["udp-mode"]; set && mode != "on" && mode != "off" && mode != "force" {
		return fail("sudoku_udp_mode", "udp-mode")
	}
	if raw, set := t["conns"]; set {
		// The client allocates all session slots while loading the profile.
		if n, ok := toInt(raw); !ok || n < 1 || n > 65535 {
			return fail("sudoku_conns", "conns")
		}
	}
	if table, set := t["table-type"]; set && table != "prefer_ascii" && table != "prefer_entropy" {
		return fail("sudoku_table", "table-type")
	}
	if _, set := t["httpmask"]; set {
		h := t.section("httpmask")
		if h == nil {
			return fail("config_key", "httpmask")
		}
		for k, v := range h {
			if _, ok := v.(bool); k != "disable" || !ok {
				return fail("config_key", "httpmask."+k)
			}
		}
		if h["disable"] != true && t.str("udp-mode") == "force" {
			return fail("sudoku_httpmask", "httpmask")
		}
	}
	if _, set := t["padding-rate"]; set {
		_, err = sudokuPadding(t)
	}
	return err
}

// Scope the user key to this listener and slot. The panel and node derive the
// same bytes on restart, and rotating either secret changes the key.
func sudokuUserKey(t Template, s Slot) ([]byte, error) {
	if s.Name == "" || s.Secret == "" {
		return nil, errors.New("Sudoku v2 requires a named slot with a secret")
	}
	mac := hmac.New(sha256.New, []byte(t.str("key")))
	mac.Write([]byte("hikari/sudoku-v2/user\x00" + s.Name + "\x00" + s.Secret))
	return mac.Sum(nil), nil
}

func sudokuV2Listener(t Template, l map[string]any, slots []Slot) error {
	// An empty list makes mihomo fall back to the shared v1 protocol.
	if len(slots) == 0 {
		return errors.New("Sudoku v2 requires at least one slot")
	}
	users := make([]map[string]any, 0, len(slots))
	for _, s := range slots {
		raw, err := sudokuUserKey(t, s)
		if err != nil {
			return err
		}
		k, err := ecdh.X25519().NewPrivateKey(raw)
		if err != nil {
			return err
		}
		// tsudoku/session.Credential encodes the 8-byte UID and X25519
		// public key. Keep the shared panel package independent of mihomo.
		uid := sha256.Sum256(raw)
		credential := base64.RawURLEncoding.EncodeToString(append(uid[:8], k.PublicKey().Bytes()...))
		users = append(users, map[string]any{"key": credential, "alias": s.Name})
	}
	l["type"], l["users"] = "sudoku", users
	delete(l, "conns")
	delete(l, "table-type")
	return nil
}

func (c *clientBuilder) sudokuV2() (Client, error) {
	raw, err := sudokuUserKey(c.t, c.in.Slot)
	if err != nil {
		return Client{}, err
	}
	pub, err := x25519PublicKey(c.t.str("key"))
	if err != nil {
		return Client{}, err
	}
	c.y["type"], c.y["server-key"], c.y["key"] = "sudoku", pub, base64.RawURLEncoding.EncodeToString(raw)
	c.y["udp"] = true // "off" still carries UDP over the TCP session
	for _, k := range []string{"padding-rate", "udp-mode", "conns", "table-type", "httpmask"} {
		if v, ok := c.t[k]; ok {
			c.y[k] = deepCopy(v)
		}
	}
	return Client{Mihomo: c.y}, nil
}
