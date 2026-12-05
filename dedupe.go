// Collapsing dashboard items that link to the same place

package main

import (
	"net/url"
	"strings"
)

// urlIdentity is what two links pointing to the same place have in common: the
// host (lower-cased, without the scheme's default port) and the path (without
// its trailing slash), query included. The scheme is left out on purpose, so
// that http:// and https:// variants of one service fall together.
// ok is false for a URL that cannot be parsed or has no host; such an item is
// never merged with another one.
func urlIdentity(raw string) (identity string, https bool, ok bool) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" {
		return "", false, false
	}
	scheme := strings.ToLower(u.Scheme)
	host := strings.ToLower(u.Hostname())
	if port := u.Port(); port != "" && !(scheme == "http" && port == "80") && !(scheme == "https" && port == "443") {
		host += ":" + port
	}
	identity = host + strings.TrimRight(u.EscapedPath(), "/")
	if u.RawQuery != "" {
		identity += "?" + u.RawQuery
	}
	return identity, scheme == "https", true
}

// dedupeByURL returns the items with a single one kept per link. The same
// service is often exposed several times, e.g. by an Ingress and an HTTPRoute
// during a migration, or over both http:// and https://. Out of a group, an
// https:// item wins over a plain http:// one; between equals the smallest
// store key wins, so the choice does not change from one request to the next.
func dedupeByURL(items map[string]DashEntry) map[string]DashEntry {
	type pick struct {
		key   string
		https bool
	}
	winners := make(map[string]pick, len(items))
	result := make(map[string]DashEntry, len(items))

	for key, item := range items {
		identity, https, ok := urlIdentity(item.URL)
		if !ok {
			result[key] = item
			continue
		}
		current, seen := winners[identity]
		if !seen || (https && !current.https) || (https == current.https && key < current.key) {
			winners[identity] = pick{key: key, https: https}
		}
	}
	for _, winner := range winners {
		result[winner.key] = items[winner.key]
	}
	return result
}
