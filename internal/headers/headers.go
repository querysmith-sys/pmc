package headers

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Parse accepts either a JSON object or comma separated key:value pairs.
func Parse(raw string) (map[string]string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return map[string]string{}, nil
	}

	if strings.HasPrefix(raw, "{") {
		return parseJSON(raw)
	}

	result := make(map[string]string)
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		key, value, ok := strings.Cut(part, ":")
		if !ok || strings.TrimSpace(key) == "" {
			return nil, fmt.Errorf("invalid header %q (expected key:value)", part)
		}
		result[strings.TrimSpace(key)] = strings.TrimSpace(value)
	}
	return result, nil
}

// ParseLines parses headers written one per line as "Key: Value".
// A JSON object is accepted as well.
func ParseLines(raw string) (map[string]string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return map[string]string{}, nil
	}

	if strings.HasPrefix(raw, "{") {
		return parseJSON(raw)
	}

	lines := strings.Split(raw, "\n")
	result := make(map[string]string, len(lines))
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		key, value, ok := strings.Cut(line, ":")
		if !ok || strings.TrimSpace(key) == "" {
			return nil, fmt.Errorf("invalid header on line %d: %q (expected Key: Value)", i+1, line)
		}
		result[strings.TrimSpace(key)] = strings.TrimSpace(value)
	}
	return result, nil
}

func parseJSON(raw string) (map[string]string, error) {
	result := make(map[string]string)
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		return nil, fmt.Errorf("invalid header JSON: %w", err)
	}
	return result, nil
}
