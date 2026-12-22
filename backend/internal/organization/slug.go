package organization

import (
	"strings"
	"unicode"

	"github.com/google/uuid"
)

func Slug(name string) string {
	var slug strings.Builder
	lastHyphen := false
	for _, char := range strings.ToLower(strings.TrimSpace(name)) {
		if unicode.IsLetter(char) && char <= unicode.MaxASCII || char >= '0' && char <= '9' {
			slug.WriteRune(char)
			lastHyphen = false
		} else if slug.Len() > 0 && !lastHyphen {
			slug.WriteByte('-')
			lastHyphen = true
		}
		if slug.Len() >= 70 {
			break
		}
	}
	base := strings.Trim(slug.String(), "-")
	if base == "" {
		base = "organization"
	}
	return base + "-" + uuid.NewString()[:8]
}
