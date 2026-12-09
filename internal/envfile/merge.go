package envfile

import (
	"os"
	"path/filepath"
	"strings"
)

// Entry represents a single environment key/value pair to merge into a dotenv file.
type Entry struct {
	Name  string
	Value string
}

// Stats summarizes changes made by a merge operation.
type Stats struct {
	Added     int
	Updated   int
	Preserved int
}

// Merge merges updates into existingContent while preserving comments, blank lines,
// line ordering, and unmanaged local variables.
func Merge(existingContent string, updates []Entry) (string, Stats) {
	var stats Stats

	updateOrder := make([]string, 0, len(updates))
	updateMap := make(map[string]string, len(updates))
	for _, u := range updates {
		key := SanitizeKey(u.Name)
		if _, exists := updateMap[key]; !exists {
			updateOrder = append(updateOrder, key)
		}
		updateMap[key] = u.Value
	}

	seen := make(map[string]bool, len(updateMap))
	normalized := strings.ReplaceAll(existingContent, "\r\n", "\n")

	var outLines []string
	if existingContent != "" {
		rawLines := strings.Split(normalized, "\n")
		// Drop trailing empty split element caused by final newline
		if len(rawLines) > 0 && rawLines[len(rawLines)-1] == "" {
			rawLines = rawLines[:len(rawLines)-1]
		}

		for _, line := range rawLines {
			trimmed := strings.TrimSpace(line)
			if trimmed == "" || strings.HasPrefix(trimmed, "#") {
				outLines = append(outLines, line)
				continue
			}

			exportPrefix := ""
			candidate := trimmed
			if strings.HasPrefix(candidate, "export ") {
				exportPrefix = "export "
				candidate = strings.TrimSpace(strings.TrimPrefix(candidate, "export "))
			}

			keyPart, _, hasEq := strings.Cut(candidate, "=")
			if !hasEq {
				outLines = append(outLines, line)
				continue
			}

			key := strings.TrimSpace(keyPart)
			if newVal, ok := updateMap[key]; ok {
				if !seen[key] {
					seen[key] = true
					stats.Updated++
					outLines = append(outLines, exportPrefix+key+"="+FormatValue(newVal))
				}
				continue
			}

			stats.Preserved++
			outLines = append(outLines, line)
		}
	}

	for _, key := range updateOrder {
		if seen[key] {
			continue
		}
		seen[key] = true
		stats.Added++
		outLines = append(outLines, key+"="+FormatValue(updateMap[key]))
	}

	if len(outLines) == 0 {
		return "", stats
	}
	return strings.Join(outLines, "\n") + "\n", stats
}

// MergeFile reads path (if it exists), merges updates, and atomically writes the
// result with 0600 permissions.
func MergeFile(path string, updates []Entry) (Stats, error) {
	var existing string
	raw, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return Stats{}, err
	}
	if err == nil {
		existing = string(raw)
	}

	merged, stats := Merge(existing, updates)

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return Stats{}, err
	}

	tmp, err := os.CreateTemp(dir, ".env.tmp-*")
	if err != nil {
		return Stats{}, err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	if err := tmp.Chmod(0600); err != nil {
		_ = tmp.Close()
		return Stats{}, err
	}
	if _, err := tmp.WriteString(merged); err != nil {
		_ = tmp.Close()
		return Stats{}, err
	}
	if err := tmp.Close(); err != nil {
		return Stats{}, err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return Stats{}, err
	}
	cleanup = false
	return stats, nil
}

// SanitizeKey converts an arbitrary key name into a valid env identifier.
func SanitizeKey(name string) string {
	var b strings.Builder
	for i, r := range strings.TrimSpace(name) {
		isAlpha := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || r == '_'
		isDigit := r >= '0' && r <= '9'
		if i == 0 && isDigit {
			b.WriteByte('_')
		}
		if isAlpha || (i > 0 && isDigit) {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	if b.Len() == 0 {
		return "KEY"
	}
	return b.String()
}

// FormatValue quotes and escapes values containing whitespace, special symbols, or newlines.
func FormatValue(val string) string {
	needsQuotes := val == "" || strings.ContainsAny(val, " \t\n\r#\"'\\$")
	if !needsQuotes {
		return val
	}
	replacer := strings.NewReplacer(
		`\`, `\\`,
		`"`, `\"`,
		"\n", `\n`,
		"\r", `\r`,
	)
	return `"` + replacer.Replace(val) + `"`
}
