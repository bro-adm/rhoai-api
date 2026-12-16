package parsers

import "strings"

func StripAnchoredGroup(value string) string {
	if strings.HasPrefix(value, "^(") && strings.HasSuffix(value, ")$") {
		return value[2 : len(value)-2]
	}
	return value
}

func DedupeValues(values []string) []string {
	if len(values) < 2 {
		return values
	}
	seen := make(map[string]struct{}, len(values))
	result := make([]string, 0, len(values))
	for _, v := range values {
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		result = append(result, v)
	}
	return result
}
