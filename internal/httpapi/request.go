package httpapi

import (
	"encoding/json"
	"net/http"
)

func decodeJSON(request *http.Request, target any) error {
	decoder := json.NewDecoder(request.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(target)
}
func pathParts(path string) []string {
	parts := make([]string, 0)
	segment := ""
	for _, r := range path {
		if r == '/' {
			if segment != "" {
				parts = append(parts, segment)
				segment = ""
			}
			continue
		}
		segment += string(r)
	}
	if segment != "" {
		parts = append(parts, segment)
	}
	return parts
}
func methodAllowed(method string, allowed ...string) bool {
	for _, candidate := range allowed {
		if method == candidate {
			return true
		}
	}
	return false
}
