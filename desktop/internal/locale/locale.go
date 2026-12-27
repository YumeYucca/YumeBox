// This file is part of YumeBox.
//
// YumeBox is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as
// published by the Free Software Foundation, either version 3 of the
// License.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program. If not, see <https://www.gnu.org/licenses/>.
//
// Copyright (c)  YumeYucca 2025 - Present

package locale

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path"
	"strings"
	"time"
)

// catalogs stores one directory per language. Each directory contains several
// namespace JSON files so related messages stay grouped together.
//
//go:embed catalogs/*/*.json
var catalogFiles embed.FS

var languageDirs = map[string]string{
	"Zh":     "zh-Hans",
	"ZhHant": "zh-Hant",
	"En":     "en",
	"Ja":     "ja",
	"Ru":     "ru",
}

var catalogs = loadCatalogs()

func loadCatalogs() map[string]map[string]string {
	out := make(map[string]map[string]string, len(languageDirs))
	for code, dir := range languageDirs {
		entries, err := fs.ReadDir(catalogFiles, "catalogs/"+dir)
		if err != nil {
			panic(fmt.Sprintf("locale %s: %v", dir, err))
		}
		messages := map[string]string{}
		for _, entry := range entries {
			if entry.IsDir() || path.Ext(entry.Name()) != ".json" {
				continue
			}
			name := "catalogs/" + dir + "/" + entry.Name()
			raw, err := catalogFiles.ReadFile(name)
			if err != nil {
				panic(fmt.Sprintf("locale %s: %v", name, err))
			}
			var file map[string]string
			if err := json.Unmarshal(raw, &file); err != nil {
				panic(fmt.Sprintf("locale %s: %v", name, err))
			}
			for key, value := range file {
				if key == "" || value == "" {
					panic(fmt.Sprintf("locale %s: empty message for key %q", name, key))
				}
				if _, exists := messages[key]; exists {
					panic(fmt.Sprintf("locale %s: duplicate key %q", name, key))
				}
				messages[key] = value
			}
		}
		if len(messages) == 0 {
			panic(fmt.Sprintf("locale %s: empty catalog", dir))
		}
		out[code] = messages
	}
	base := out["Zh"]
	for code, messages := range out {
		for key := range base {
			if _, ok := messages[key]; !ok {
				panic(fmt.Sprintf("locale %s: missing key %q", code, key))
			}
		}
		for key := range messages {
			if _, ok := base[key]; !ok {
				panic(fmt.Sprintf("locale %s: unknown key %q", code, key))
			}
		}
	}
	return out
}

func parseLocaleTag(raw string) (string, bool) {
	name := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(raw), "-", "_"))
	if i := strings.IndexAny(name, ".@"); i >= 0 {
		name = name[:i]
	}
	if name == "" || name == "c" || name == "posix" {
		return "", false
	}
	switch {
	case strings.HasPrefix(name, "zh_tw"), strings.HasPrefix(name, "zh_hk"), strings.HasPrefix(name, "zh_mo"), strings.HasPrefix(name, "zh_hant"):
		return "ZhHant", true
	case strings.HasPrefix(name, "ja"):
		return "Ja", true
	case strings.HasPrefix(name, "ru"):
		return "Ru", true
	case strings.HasPrefix(name, "zh"):
		return "Zh", true
	default:
		return "En", true
	}
}

// FromTag resolves a browser or host language tag to a catalog code.
func FromTag(tag string) string {
	if code, ok := parseLocaleTag(tag); ok {
		return code
	}
	return "En"
}

// Tag returns the BCP 47 language tag for a catalog.
func Tag(code string) string { return languageDirs[Resolve(code)] }

func parseAppleLanguages(output string) string {
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || line == "(" || line == ")" {
			continue
		}
		line = strings.TrimRight(line, ",")
		line = strings.Trim(line, `"`)
		if line != "" {
			return line
		}
	}
	return ""
}

func systemLanguage() string {
	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if code, ok := parseLocaleTag(os.Getenv(key)); ok {
			return code
		}
	}
	if code, ok := parseLocaleTag(platformLocale()); ok {
		return code
	}
	return "Zh"
}

var hostLanguage = systemLanguage()

func Resolve(code string) string {
	if code == "System" || code == "" {
		return hostLanguage
	}
	if _, ok := languageDirs[code]; ok {
		return code
	}
	return "Zh"
}

func Text(language, key string) string {
	if messages, ok := catalogs[language]; ok {
		if value, ok := messages[key]; ok {
			return value
		}
	}
	if value, ok := catalogs["Zh"][key]; ok {
		return value
	}
	return key
}

func Date(language string, t time.Time) string {
	switch language {
	case "En":
		return t.Format("Mon, Jan 02")
	case "Ja":
		return t.Format("01月02日") + "（" + string([]rune("日月火水木金土")[t.Weekday()]) + "）"
	case "Ru":
		return []string{"Вс", "Пн", "Вт", "Ср", "Чт", "Пт", "Сб"}[t.Weekday()] + t.Format(", 02.01")
	}
	return t.Format("01 月 02 日   ") + "周" + string([]rune("日一二三四五六")[t.Weekday()])
}

func Day(language string, t time.Time) string {
	switch language {
	case "En":
		return t.Format("Jan 2, 2006")
	case "Ru":
		return t.Format("02.01.2006")
	default:
		return fmt.Sprintf("%d年%d月%d日", t.Year(), t.Month(), t.Day())
	}
}

func Month(language string, m time.Month) string {
	switch language {
	case "En":
		return [...]string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}[m-1]
	case "Ru":
		return [...]string{"Янв", "Фев", "Мар", "Апр", "Май", "Июн", "Июл", "Авг", "Сен", "Окт", "Ноя", "Дек"}[m-1]
	case "Ja":
		return fmt.Sprintf("%d月", m)
	default:
		return [...]string{"一月", "二月", "三月", "四月", "五月", "六月", "七月", "八月", "九月", "十月", "十一月", "十二月"}[m-1]
	}
}
