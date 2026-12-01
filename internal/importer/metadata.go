package importer

import (
	"mime"
	"strings"
)

// Only fixed labels are returned. Credential values and custom schemes are not exported.
func authIndicator(name, value string) string {
	switch strings.ToLower(name) {
	case "authorization":
		parts := strings.Fields(value)
		if len(parts) == 0 {
			return "authorization-header-present"
		}
		switch strings.ToLower(parts[0]) {
		case "basic":
			return "basic-header-present"
		case "bearer":
			return "bearer-header-present"
		case "digest":
			return "digest-header-present"
		default:
			return "authorization-header-present"
		}
	case "cookie":
		return "cookie-header-present"
	default:
		return ""
	}
}

func safeMediaType(value string) string {
	mediaType, _, err := mime.ParseMediaType(value)
	if err != nil {
		return ""
	}
	return mediaType
}
