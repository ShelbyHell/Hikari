package proto

import "fmt"

// Version is a core release, major.minor.patch. Zero means unknown or no
// specific requirement.
type Version [3]int

func (v Version) Known() bool { return v != Version{} }

func (v Version) AtLeast(o Version) bool {
	for i := range v {
		if v[i] != o[i] {
			return v[i] > o[i]
		}
	}
	return true
}

func (v Version) Release() string {
	if !v.Known() {
		return ""
	}
	return fmt.Sprintf("%d.%d.%d", v[0], v[1], v[2])
}

// mihomoSince lists newer proxy types. An older core rejects the entire
// subscription when it sees a proxy type it doesn't know.
var mihomoSince = map[string]Version{
	"anytls": {1, 19, 3}, "mieru": {1, 19, 0}, "sudoku": {1, 19, 17}, "trusttunnel": {1, 19, 21}, "shadowquic": {1, 19, 29},
	"naive": {1, 19, 36}, "sudoku-v2": {1, 19, 36},
}

// MihomoClient returns the client release required by this template. For apps
// that omit the core version, preserve the subscription compatibility defaults.
func (n Needs) MihomoClient(known bool) Version {
	var need Version
	if known || n.Type != "anytls" {
		need = mihomoSince[n.Type]
	}
	require := func(v Version) {
		if v.AtLeast(need) {
			need = v
		}
	}
	if known && n.Transport == "xhttp" {
		require(Version{1, 19, 22})
	}
	if known && n.Encryption {
		require(Version{1, 19, 13})
	}
	switch n.SnellVersion {
	case 4, 5:
		require(Version{1, 19, 26})
	case 6:
		require(Version{1, 19, 34})
		if n.SnellUserKey {
			require(Version{1, 19, 35})
		}
	}
	if n.Gecko {
		require(Version{1, 19, 26})
	}
	return need
}

// MihomoNode returns the first release with the listener. Some listeners
// arrived later than their proxies. Snell userkey is a client-only setting.
func (n Needs) MihomoNode() Version {
	switch n.Type {
	case "mieru":
		return Version{1, 19, 16}
	case "snell":
		if n.SnellVersion <= 3 {
			return Version{1, 19, 28}
		}
		n.SnellUserKey = false
	}
	need := n.MihomoClient(true)
	if need.Known() {
		return need
	}
	switch n.Type {
	case "vless":
		return Version{1, 19, 2}
	case "trojan":
		return Version{1, 19, 3}
	case "vmess", "shadowsocks", "tuic", "hysteria2":
		return Version{1, 18, 8}
	}
	return Version{}
}
