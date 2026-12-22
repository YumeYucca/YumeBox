// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"net/url"
	"regexp"
	"sort"
	"strings"
	"sync"
	"unicode"

	"github.com/YumeYucca/YumeBox/internal/lucide"
	"github.com/YumeYucca/YumeBox/resources"

	"github.com/egoist/mygo/ui"
)

const qureBaseURL = "https://cdn.jsdelivr.net/gh/appshubcc/Qure_Style_SVG@main/icon/svg/"

var (
	iconSchemeURI     = regexp.MustCompile(`^[a-zA-Z][a-zA-Z\d+.-]*:.*$`)
	iconBareHostURI   = regexp.MustCompile(`^[^/\s]+\.[^/\s]+(?:/.*)?$`)
	iconTokenSplit    = regexp.MustCompile(`[-_.\s]+`)
	iconTrailingDigit = regexp.MustCompile(`\d+$`)
	iconTokens        = regexp.MustCompile(`[a-z0-9]+`)
)

var iconAffixSuffixes = []string{
	"-!cn", "-cn", "-ads-all", "-ads", "-all", "-global", "-intl",
	"-international", "-dev", "-app", "-apps", "-cdn", "-games", "-game",
	"-tv", "-music", "-video", "-cloud", "-api", "-shop", "-store",
}

// normalizeIconURI turns a group's explicit icon into a URL, as YumeBox's
// ProxyGroupIconMatcher does.
func normalizeIconURI(raw string) string {
	normalized := strings.TrimSpace(raw)
	if strings.HasPrefix(normalized, "//") {
		return "https:" + normalized
	}
	if strings.HasPrefix(strings.ToLower(normalized), "www.") {
		return "https://" + normalized
	}
	if iconSchemeURI.MatchString(normalized) {
		return normalized
	}
	if iconBareHostURI.MatchString(normalized) {
		return "https://" + normalized
	}
	return normalized
}

// resolveGroupIconURL picks a group's icon: the profile's explicit icon,
// else a matching Qure_Style_SVG catalog entry, else the type fallback.
func resolveGroupIconURL(groupName, groupType, explicitIcon string) string {
	if icon := strings.TrimSpace(explicitIcon); icon != "" {
		return normalizeIconURI(icon)
	}
	if path := matchGroupIconPath(groupName); path != "" {
		return qureIconURL(path)
	}
	return qureIconURL(fallbackGroupIconPath(groupType))
}

func qureIconURL(relativePath string) string {
	trimmed := strings.TrimPrefix(strings.TrimSpace(relativePath), "/")
	full := trimmed
	if !strings.HasPrefix(trimmed, "flag/") && !strings.HasPrefix(trimmed, "common/") {
		full = "common/" + trimmed
	}
	segments := strings.Split(full, "/")
	for i, segment := range segments {
		segments[i] = url.PathEscape(segment)
	}
	return qureBaseURL + strings.Join(segments, "/")
}

func matchGroupIconPath(groupName string) string {
	clean := strings.ToLower(strings.TrimSpace(stripInvisible(groupName)))
	if clean == "" {
		return ""
	}
	if path, ok := exactGroupAlias(clean); ok {
		return path
	}
	compacted := qureKey(clean)
	if compacted != "" {
		if path, ok := exactGroupAlias(compacted); ok {
			return path
		}
	}
	if path := matchQureCatalog(clean); path != "" {
		return path
	}
	tokens := iconTokens.FindAllString(clean, -1)
	tokenSet := make(map[string]bool, len(tokens))
	for _, token := range tokens {
		if !tokenSet[token] {
			tokenSet[token] = true
			if path, ok := brandAliases[token]; ok {
				return path
			}
		}
	}
	for _, key := range brandHanKeys {
		if strings.Contains(clean, key) {
			return brandAliases[key]
		}
	}
	for _, token := range tokens {
		if len(token) < 2 {
			continue
		}
		if _, control := controlAliases[token]; control {
			continue
		}
		if _, region := regionAliases[token]; region {
			continue
		}
		if path := matchQureCatalog(token); path != "" {
			return path
		}
	}
	if path := matchAliasTier(clean, tokens, categoryHanKeys, categoryAliases); path != "" {
		return path
	}
	if path := matchAliasTier(clean, tokens, regionHanKeys, regionAliases); path != "" {
		return path
	}
	return matchAliasTier(clean, tokens, controlHanKeys, controlAliases)
}

func stripInvisible(s string) string {
	return strings.Map(func(r rune) rune {
		switch r {
		case '\u200B', '\u200E', '\u200F', '\uFEFF':
			return -1
		}
		return r
	}, s)
}

func exactGroupAlias(key string) (string, bool) {
	// Kotlin builds exactAliases control, region, category, brand in order,
	// so a later table wins a duplicate key.
	if path, ok := brandAliases[key]; ok {
		return path, true
	}
	if path, ok := categoryAliases[key]; ok {
		return path, true
	}
	if path, ok := regionAliases[key]; ok {
		return path, true
	}
	path, ok := controlAliases[key]
	return path, ok
}

func matchAliasTier(clean string, tokens []string, hanKeys []string, aliases map[string]string) string {
	for _, key := range hanKeys {
		if strings.Contains(clean, key) {
			return aliases[key]
		}
	}
	for _, token := range tokens {
		if path, ok := aliases[token]; ok {
			return path
		}
	}
	return ""
}

func matchQureCatalog(raw string) string {
	index := qureCatalog()
	find := func(value string) string {
		key := qureKey(value)
		if key == "" {
			return ""
		}
		return index[key]
	}
	if path := find(raw); path != "" {
		return path
	}
	base := raw
	if i := strings.IndexByte(base, '@'); i >= 0 {
		base = base[:i]
	}
	if path := find(base); path != "" {
		return path
	}
	changed := true
	for changed {
		changed = false
		if strings.HasPrefix(base, "category-") {
			base = strings.TrimPrefix(base, "category-")
			changed = true
		}
		for _, suffix := range iconAffixSuffixes {
			if len(base) > len(suffix)+1 && strings.HasSuffix(base, suffix) {
				base = base[:len(base)-len(suffix)]
				changed = true
			}
		}
	}
	if path := find(base); path != "" {
		return path
	}
	key := qureKey(base)
	for _, suffix := range []string{"cn", "intl", "tv", "app"} {
		if len(key) >= len(suffix)+4 && strings.HasSuffix(key, suffix) {
			if path := index[key[:len(key)-len(suffix)]]; path != "" {
				return path
			}
		}
	}
	parts := iconTokenSplit.Split(base, -1)
	filtered := parts[:0]
	for _, part := range parts {
		if part != "" {
			filtered = append(filtered, part)
		}
	}
	for count := len(filtered) - 1; count >= 1; count-- {
		prefixKey := qureKey(strings.Join(filtered[:count], ""))
		if len(prefixKey) < 3 {
			continue
		}
		if path := index[prefixKey]; path != "" {
			return path
		}
	}
	if digits := iconTrailingDigit.FindStringIndex(key); digits != nil && digits[0] >= 3 {
		if path := index[key[:digits[0]]]; path != "" {
			return path
		}
	}
	return ""
}

func fallbackGroupIconPath(groupType string) string {
	switch strings.ToLower(strings.TrimSpace(groupType)) {
	case "url-test", "urltest":
		return "Auto.svg"
	case "fallback", "load-balance", "loadbalance":
		return "Available.svg"
	case "direct":
		return "Direct.svg"
	case "reject", "rejectdrop":
		return "Reject.svg"
	default:
		return "Proxy.svg"
	}
}

func sortedHanKeys(aliases map[string]string) []string {
	var keys []string
	for key := range aliases {
		for _, r := range key {
			if unicode.Is(unicode.Han, r) {
				keys = append(keys, key)
				break
			}
		}
	}
	sort.SliceStable(keys, func(i, j int) bool {
		return len([]rune(keys[i])) > len([]rune(keys[j]))
	})
	return keys
}

var (
	brandHanKeys    = sortedHanKeys(brandAliases)
	categoryHanKeys = sortedHanKeys(categoryAliases)
	regionHanKeys   = sortedHanKeys(regionAliases)
	controlHanKeys  = sortedHanKeys(controlAliases)
)

// flagCache holds parsed circle-flag SVGs by entry name. Only the requested
// country's SVG is decoded; unknown codes fall back to other/earth.svg, as
// in YumeBox.
var flagCache sync.Map

func flagSVG(countryCode string) *ui.SVG {
	entry := "other/earth.svg"
	code := strings.TrimSpace(countryCode)
	letters := code != ""
	for _, r := range code {
		if !unicode.IsLetter(r) {
			letters = false
			break
		}
	}
	if letters && !strings.EqualFold(code, "xx") {
		entry = strings.ToLower(code) + ".svg"
	}
	if cached, ok := flagCache.Load(entry); ok {
		return cached.(*ui.SVG)
	}
	load := func(name string) *ui.SVG {
		raw, err := resources.Files.ReadFile("nav/flags/" + name)
		if err != nil {
			return nil
		}
		svg, err := ui.ParseSVG(raw)
		if err != nil {
			return nil
		}
		return svg
	}
	var svg *ui.SVG
	if entry != "other/earth.svg" {
		svg = load(entry)
	}
	if svg == nil {
		entry = "other/earth.svg"
		svg = load(entry)
		if svg == nil {
			svg = lucide.Globe()
		}
	}
	flagCache.Store(entry, svg)
	return svg
}
