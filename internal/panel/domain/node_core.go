package domain

import (
	"regexp"
	"strconv"
	"strings"

	"mikan/internal/proto"
)

// NodeCore is the node's last health report about its embedded core. Nodes
// that have not reported yet and development builds have an unknown version.
type NodeCore struct {
	Version proto.Version
	Offline bool
}

var coreRelease = regexp.MustCompile(`^(?:mihomo[ /])?v?([0-9]+)\.([0-9]+)\.([0-9]+)$`)

// ReportedCore accepts releases only. Pre-releases and custom builds still
// go through the target's own configuration parser.
func ReportedCore(core string) NodeCore {
	m := coreRelease.FindStringSubmatch(strings.TrimSpace(core))
	if m == nil {
		return NodeCore{}
	}
	var v proto.Version
	for i := range v {
		x, err := strconv.Atoi(m[i+1])
		if err != nil {
			return NodeCore{}
		}
		v[i] = x
	}
	return NodeCore{Version: v}
}

func (s *Inbounds) SetCoreLookup(lookup func(int64) NodeCore) { s.core = lookup }

func (s *Inbounds) NodeCore(id int64) NodeCore {
	if s.core == nil {
		return NodeCore{}
	}
	return s.core(id)
}

type NodeCoreError struct {
	Have, Need proto.Version
}

func (e *NodeCoreError) Error() string {
	return "node_core_old: node runs mihomo " + e.Have.Release() + ", listener requires " + e.Need.Release()
}

func (c NodeCore) TooOld(need proto.Version) bool {
	return !c.Offline && c.Version.Known() && !c.Version.AtLeast(need)
}
