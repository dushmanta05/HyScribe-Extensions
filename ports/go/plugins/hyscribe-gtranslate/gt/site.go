// SPDX-License-Identifier: AGPL-3.0-or-later

package gt

import "strings"

// Version is the GTranslate release ported, which its script URLs carry.
const Version = "5.0.2"

// Site is what one request knows: the stored option, the site's URLs and
// the host's helpers. The plugin's globals live here for the request.
type Site struct {
	Option     Value  // get_option( 'GTranslate' ), Null when absent
	PluginURL  string // plugins_url( '', __FILE__ )
	SiteURL    string // site_url()
	HomeURL    string // home_url()
	RequestURI string // $_SERVER['REQUEST_URI']
	Locale     string // get_locale()
	NavMenus   *Array // get_registered_nav_menus(), nil where the host has none

	AdminURL     func(path string) string
	EscURL       func(string) string
	KsesPost     func(string) string
	SanitizeText func(string) string
	AddQueryArg  func(uri string) string // add_query_arg( null, null ) for the request
	Rand         func(min, max int64) int64

	baseLoaded bool // $gtranslate_base_loaded
}

// Data is the option after load_defaults().
func (s *Site) Data() *Array { return LoadDefaults(s.Option, s.Locale) }

// urlHost is wp_parse_url( $url, PHP_URL_HOST ), "" for none.
func urlHost(url string) string {
	_, rest, ok := strings.Cut(url, "//")
	if !ok {
		return ""
	}
	if end := strings.IndexAny(rest, "/?#"); end >= 0 {
		rest = rest[:end]
	}
	if at := strings.LastIndexByte(rest, '@'); at >= 0 {
		rest = rest[at+1:]
	}
	if strings.HasPrefix(rest, "[") {
		if end := strings.IndexByte(rest, ']'); end >= 0 {
			return rest[:end+1]
		}
	}
	if colon := strings.IndexByte(rest, ':'); colon >= 0 {
		rest = rest[:colon]
	}
	return rest
}

// urlScheme is wp_parse_url( $url, PHP_URL_SCHEME ), "" for none.
func urlScheme(url string) string {
	scheme, rest, ok := strings.Cut(url, "://")
	if !ok || scheme == "" || strings.ContainsAny(scheme, "/?#") || strings.HasPrefix(rest, "/") {
		return ""
	}
	return scheme
}

// HostPort is the host and port of a URL, as HTTP_HOST names a site.
func HostPort(url string) string {
	_, rest, ok := strings.Cut(url, "//")
	if !ok {
		return ""
	}
	if end := strings.IndexAny(rest, "/?#"); end >= 0 {
		rest = rest[:end]
	}
	if at := strings.LastIndexByte(rest, '@'); at >= 0 {
		rest = rest[at+1:]
	}
	return rest
}

// makeLinkRelative is wp_make_link_relative(): |^(https?:)?//[^/]+(/?.*)|i to its path.
func makeLinkRelative(link string) string {
	lower := strings.ToLower(link)
	var rest string
	switch {
	case strings.HasPrefix(lower, "http://"):
		rest = link[7:]
	case strings.HasPrefix(lower, "https://"):
		rest = link[8:]
	case strings.HasPrefix(link, "//"):
		rest = link[2:]
	default:
		return link
	}
	if rest == "" || rest[0] == '/' {
		return link
	}
	if slash := strings.IndexByte(rest, '/'); slash >= 0 {
		return rest[slash:]
	}
	return ""
}

// origURL is strtok( $_SERVER['REQUEST_URI'], '?' ).
func origURL(uri string) string {
	uri = strings.TrimLeft(uri, "?")
	if i := strings.IndexByte(uri, '?'); i >= 0 {
		return uri[:i]
	}
	return uri
}
