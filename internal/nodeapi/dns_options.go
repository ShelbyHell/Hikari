package nodeapi

import (
	"errors"
	"net/netip"
	"net/url"
	"regexp"
	"slices"
	"strings"
)

// DNSOptions are shared by mihomo profiles and the exit resolver. The zero
// value preserves the previous YAML, including mihomo's defaults for hosts.
type DNSOptions struct {
	Direct         []string `json:"direct_nameserver,omitempty"`
	Fallback       []string `json:"fallback,omitempty"`
	FallbackDomain []string `json:"fallback_domain,omitempty" maxItems:"256"`
	FallbackIPCIDR []string `json:"fallback_ipcidr,omitempty" maxItems:"256"`
	FallbackLazy   bool     `json:"fallback_lazy_query,omitempty"`
	PreferH3       bool     `json:"prefer_h3,omitempty"`
	UseHosts       *bool    `json:"use_hosts,omitempty"`
	UseSystemHosts *bool    `json:"use_system_hosts,omitempty"`
	CacheAlgorithm string   `json:"cache_algorithm,omitempty" enum:"lru,arc"`
	CacheMaxSize   int      `json:"cache_max_size,omitempty" minimum:"0" maximum:"65536"`
	IPv6Timeout    int      `json:"ipv6_timeout,omitempty" minimum:"0" maximum:"60000"`
}

// ExitDNSOptions has a separate bootstrap and proxy resolver. On clients
// those lists are part of the original DNS settings.
type ExitDNSOptions struct {
	DNSOptions
	Default     []string `json:"default_nameserver,omitempty"`
	ProxyServer []string `json:"proxy_server_nameserver,omitempty"`
}

// DNSBootstrap reports whether a validated resolver can be reached without DNS.
func DNSBootstrap(server string) bool {
	if server == "system" || server == "system://" {
		return true
	}
	if strings.Contains(server, "://") {
		u, err := url.Parse(server)
		return err == nil && u.Scheme != "dhcp" && isAddr(u.Hostname())
	}
	host, _, ok := hostPort(server)
	return ok && isAddr(host)
}

var dnsLabel = regexp.MustCompile(`^[\p{L}\p{N}_-]{1,63}$`)

// DNSPattern accepts "+.example", ".example" and whole-label wildcards.
func DNSPattern(s string) bool {
	if len(s) > 253 {
		return false
	}
	if strings.HasPrefix(s, "+.") {
		s = s[2:]
	} else {
		s = strings.TrimPrefix(s, ".")
	}
	for _, label := range strings.Split(s, ".") {
		if label != "*" && !dnsLabel.MatchString(label) {
			return false
		}
	}
	return true
}

// Check validates the common fields. Resolver syntax differs on clients and nodes.
func (o DNSOptions) Check() error {
	if !slices.Contains([]string{"", "lru", "arc"}, o.CacheAlgorithm) ||
		o.CacheMaxSize < 0 || o.CacheMaxSize > 65536 || o.IPv6Timeout < 0 || o.IPv6Timeout > 60000 {
		return errors.New("dns_options")
	}
	if len(o.FallbackIPCIDR) > 256 || len(o.FallbackDomain) > 256 ||
		len(o.Fallback) == 0 && (o.FallbackLazy || len(o.FallbackIPCIDR)+len(o.FallbackDomain) > 0) {
		return errors.New("dns_fallback")
	}
	for _, s := range o.FallbackIPCIDR {
		if _, err := netip.ParsePrefix(s); err != nil {
			return errors.New("dns_fallback")
		}
	}
	for _, s := range o.FallbackDomain {
		if !DNSPattern(s) {
			return errors.New("dns_fallback")
		}
	}
	return nil
}

// Canonical validates each list at both ends of the sync, without mutating the snapshot.
func (o ExitDNSOptions) Canonical() (ExitDNSOptions, error) {
	if err := o.Check(); err != nil {
		return ExitDNSOptions{}, err
	}
	for _, list := range []*[]string{&o.Default, &o.ProxyServer, &o.Direct, &o.Fallback} {
		if len(*list) > MaxDNSServers {
			return ExitDNSOptions{}, errors.New("exit_dns_advanced")
		}
		var out []string
		for _, server := range *list {
			v, ok := CanonDNSServer(server)
			if !ok {
				return ExitDNSOptions{}, errors.New("exit_dns_advanced")
			}
			if !slices.Contains(out, v) {
				out = append(out, v)
			}
		}
		*list = out
	}
	for _, s := range o.Default {
		if !DNSBootstrap(s) {
			return ExitDNSOptions{}, errors.New("dns_bootstrap")
		}
	}
	return o, nil
}

// Apply writes only explicitly configured fields to mihomo's dns section.
func (o DNSOptions) Apply(dns map[string]any) {
	if len(o.Direct) > 0 {
		dns["direct-nameserver"] = o.Direct
	}
	if len(o.Fallback) > 0 {
		dns["fallback"] = o.Fallback
		// Without this override mihomo loads GeoIP and filters by CN.
		filter := map[string]any{"geoip": false}
		if len(o.FallbackDomain) > 0 {
			filter["domain"] = o.FallbackDomain
		}
		if len(o.FallbackIPCIDR) > 0 {
			filter["ipcidr"] = o.FallbackIPCIDR
		}
		dns["fallback-filter"] = filter
		if o.FallbackLazy {
			dns["fallback-lazy-query"] = true
		}
	}
	if o.PreferH3 {
		dns["prefer-h3"] = true
	}
	if o.UseHosts != nil {
		dns["use-hosts"] = *o.UseHosts
	}
	if o.UseSystemHosts != nil {
		dns["use-system-hosts"] = *o.UseSystemHosts
	}
	if o.CacheAlgorithm != "" {
		dns["cache-algorithm"] = o.CacheAlgorithm
	}
	if o.CacheMaxSize != 0 {
		dns["cache-max-size"] = o.CacheMaxSize
	}
	if o.IPv6Timeout != 0 {
		dns["ipv6-timeout"] = o.IPv6Timeout
	}
}
