package crawl

import (
	"net/netip"
	"net/url"
)

// Dictionary requests are restricted to a directly connected local lab.
func localLabFallback(root *url.URL, c Config) bool {
	addr, err := netip.ParseAddr(root.Hostname())
	return err == nil && addr.IsLoopback() && root.Path == "/" && c.Proxy == "" && c.MaxDepth > 0
}
