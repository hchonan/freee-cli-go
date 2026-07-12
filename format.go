package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

func formatCompact(data any, max int) string {
	obj, ok := data.(map[string]any)
	if !ok {
		return fmt.Sprint(data)
	}
	key, items := findMainArray(obj)
	if key == "" || len(items) == 0 {
		if k, v := findSingleResource(obj); k != "" {
			return formatSingleResource(k, v)
		}
		return marshalIndent(data)
	}
	total := len(items)
	if meta, ok := obj["meta"].(map[string]any); ok {
		total = numberAsInt(meta["total_count"], total)
	}
	first, _ := items[0].(map[string]any)
	var cols []string
	for k, v := range first {
		if v == nil || !isObjectLike(v) {
			cols = append(cols, k)
		}
	}
	sort.Strings(cols)
	if len(cols) > 6 {
		cols = cols[:6]
	}
	display := items
	if len(display) > max {
		display = display[:max]
	}
	lines := []string{fmt.Sprintf("%s: %d of %d items", key, len(display), total), "", strings.Join(cols, "\t")}
	for _, item := range display {
		row, _ := item.(map[string]any)
		var cells []string
		for _, col := range cols {
			s := displayScalar(row[col])
			if row[col] == nil {
				s = ""
			}
			cells = append(cells, truncate(s, 50))
		}
		lines = append(lines, strings.Join(cells, "\t"))
	}
	if total > max {
		lines = append(lines, fmt.Sprintf("... and %d more (use --max=N or --json)", total-max))
	}
	return strings.Join(lines, "\n")
}

func findMainArray(obj map[string]any) (string, []any) {
	keys := sortedKeysAny(obj)
	for _, k := range keys {
		if k == "meta" {
			continue
		}
		if arr, ok := obj[k].([]any); ok {
			return k, arr
		}
	}
	return "", nil
}

func findSingleResource(obj map[string]any) (string, map[string]any) {
	for _, k := range sortedKeysAny(obj) {
		if v, ok := obj[k].(map[string]any); ok {
			return k, v
		}
	}
	return "", nil
}

func formatSingleResource(key string, resource map[string]any) string {
	lines := []string{key + ":", ""}
	for _, field := range sortedKeysAny(resource) {
		value := resource[field]
		switch v := value.(type) {
		case nil:
			lines = append(lines, "  "+field+"\t")
		case []any:
			for i, item := range v {
				if obj, ok := item.(map[string]any); ok {
					lines = append(lines, fmt.Sprintf("  %s[%d]\t%s", field, i, formatInline(obj)))
				} else {
					lines = append(lines, fmt.Sprintf("  %s[%d]\t%s", field, i, displayScalar(item)))
				}
			}
		case map[string]any:
			lines = append(lines, "  "+field+"\t"+formatInline(v))
		default:
			lines = append(lines, "  "+field+"\t"+truncate(displayScalar(v), 80))
		}
	}
	return strings.Join(lines, "\n")
}

func formatInline(obj map[string]any) string {
	var parts []string
	for _, k := range sortedKeysAny(obj) {
		v := obj[k]
		if v == nil || isObjectLike(v) {
			continue
		}
		parts = append(parts, k+"="+truncate(displayScalar(v), 40))
	}
	return strings.Join(parts, " ")
}

func decodeJSONUseNumber(data []byte) (any, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var parsed any
	if err := decoder.Decode(&parsed); err != nil {
		return nil, err
	}
	return parsed, nil
}

func displayScalar(v any) string {
	switch n := v.(type) {
	case json.Number:
		return n.String()
	case float64:
		if n == float64(int64(n)) {
			return strconv.FormatInt(int64(n), 10)
		}
		return strconv.FormatFloat(n, 'f', -1, 64)
	case float32:
		f := float64(n)
		if f == float64(int64(f)) {
			return strconv.FormatInt(int64(f), 10)
		}
		return strconv.FormatFloat(f, 'f', -1, 32)
	default:
		return fmt.Sprint(v)
	}
}

func numberAsInt(v any, fallback int) int {
	switch n := v.(type) {
	case json.Number:
		if i, err := n.Int64(); err == nil {
			return int(i)
		}
		if f, err := n.Float64(); err == nil {
			return int(f)
		}
	case float64:
		return int(n)
	case int:
		return n
	case int64:
		return int(n)
	}
	return fallback
}
