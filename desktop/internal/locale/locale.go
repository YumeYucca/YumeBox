// SPDX-License-Identifier: AGPL-3.0-only

package locale

import (
	"os"
	"strings"
	"time"
)

func systemLanguage() string {
	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		name := strings.ToLower(strings.ReplaceAll(os.Getenv(key), "-", "_"))
		if name == "" {
			continue
		}
		switch {
		case strings.HasPrefix(name, "zh_tw"), strings.HasPrefix(name, "zh_hk"), strings.HasPrefix(name, "zh_hant"):
			return "ZhHant"
		case strings.HasPrefix(name, "ja"):
			return "Ja"
		case strings.HasPrefix(name, "ru"):
			return "Ru"
		case strings.HasPrefix(name, "zh"):
			return "Zh"
		default:
			return "En"
		}
	}
	return "Zh"
}

var hostLanguage = systemLanguage()

func Resolve(code string) string {
	if code == "System" || code == "" {
		return hostLanguage
	}
	return code
}

func Text(language, key string) string {
	row, ok := translations[key]
	if !ok {
		return key
	}
	switch language {
	case "ZhHant":
		return row[0]
	case "En":
		return row[1]
	case "Ja":
		return row[2]
	case "Ru":
		return row[3]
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
