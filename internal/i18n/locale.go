package i18n

import (
	"sort"
	"strconv"
	"strings"
)

const DefaultLanguage = "es"

// SupportedLanguages is the set of primary language subtags the API can serve.
var SupportedLanguages = map[string]struct{}{
	"en": {},
	"es": {},
	"fr": {},
	"de": {},
	"it": {},
	"pl": {},
	"pt": {},
	"ru": {},
	"tr": {},
	"uk": {},
	"zh": {},
	"ja": {},
}

// NormalizeLanguage maps a language tag to a supported primary subtag.
// Empty or unsupported values default to Spanish.
func NormalizeLanguage(language string) string {
	tag := NormalizeLanguageTag(language)
	if _, ok := SupportedLanguages[tag]; ok {
		return tag
	}
	return DefaultLanguage
}

// NormalizeLanguageTag extracts the primary language subtag, or "" if input is empty.
func NormalizeLanguageTag(language string) string {
	language = strings.TrimSpace(strings.ToLower(language))
	if language == "" {
		return ""
	}
	if idx := strings.IndexAny(language, "-_"); idx > 0 {
		language = language[:idx]
	}
	return language
}

// ParseAcceptLanguage parses an Accept-Language header and returns a supported language.
func ParseAcceptLanguage(header string) string {
	header = strings.TrimSpace(header)
	if header == "" {
		return DefaultLanguage
	}

	type candidate struct {
		lang string
		q    float64
	}

	candidates := make([]candidate, 0, 4)
	for _, part := range strings.Split(header, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		segments := strings.Split(part, ";")
		tag := NormalizeLanguageTag(segments[0])
		if _, ok := SupportedLanguages[tag]; !ok {
			continue
		}

		q := 1.0
		for _, segment := range segments[1:] {
			segment = strings.TrimSpace(segment)
			if !strings.HasPrefix(segment, "q=") {
				continue
			}
			if parsed, err := strconv.ParseFloat(strings.TrimPrefix(segment, "q="), 64); err == nil {
				q = parsed
			}
		}

		candidates = append(candidates, candidate{lang: tag, q: q})
	}

	if len(candidates) == 0 {
		return DefaultLanguage
	}

	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].q > candidates[j].q
	})

	return candidates[0].lang
}

// Lookup returns the string for lang, falling back to Spanish then English.
func Lookup(byLang map[string]string, lang string) string {
	lang = NormalizeLanguage(lang)
	if msg, ok := byLang[lang]; ok {
		return msg
	}
	if msg, ok := byLang[DefaultLanguage]; ok {
		return msg
	}
	if msg, ok := byLang["en"]; ok {
		return msg
	}
	return ""
}
