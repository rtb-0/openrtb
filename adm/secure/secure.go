// Package secure checks whether ad markup is safe to serve on an HTTPS page.
package secure

import "strings"

// xmlNamespacePrefix starts XML namespace URIs (VAST, SVG, XHTML). They are
// names, not loaded resources, and are always written with http://.
const xmlNamespacePrefix = "http://www.w3.org/"

// HasInsecureResource reports whether markup references a plain http:// URL,
// ignoring w3.org namespace URIs. The match is case-insensitive.
func HasInsecureResource(markup string) bool {
	lower := strings.ToLower(markup)
	for rest := lower; ; {
		i := strings.Index(rest, "http://")
		if i < 0 {
			return false
		}
		if !strings.HasPrefix(rest[i:], xmlNamespacePrefix) {
			return true
		}
		rest = rest[i+len("http://"):]
	}
}
