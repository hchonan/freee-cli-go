package main

import (
	"encoding/json"
	"errors"
	"os"
	"strconv"
	"strings"
)

func parseAPIInput(args []string, methodOverride string) (apiInput, error) {
	out := apiInput{Method: methodOverride, Query: map[string]string{}, Flags: []string{}, FilePaths: []string{}}
	if len(args) == 0 {
		return out, nil
	}
	out.Path = args[0]
	var explicitMethod bool
	for i := 1; i < len(args); {
		arg := args[i]
		switch {
		case arg == "-X" && i+1 < len(args):
			out.Method = strings.ToUpper(args[i+1])
			explicitMethod = true
			i += 2
		case arg == "-d" && i+1 < len(args):
			body, err := readBodyData(args[i+1])
			if err != nil {
				return out, err
			}
			if out.Body == nil {
				out.Body = map[string]any{}
			}
			for k, v := range body {
				out.Body[k] = v
			}
			i += 2
		case strings.HasPrefix(arg, "--"):
			out.Flags = append(out.Flags, arg)
			i++
		case strings.Contains(arg, "=="):
			parts := strings.SplitN(arg, "==", 2)
			out.Query[parts[0]] = parts[1]
			i++
		case strings.Contains(arg, ":="):
			parts := strings.SplitN(arg, ":=", 2)
			var value any
			if err := json.Unmarshal([]byte(parts[1]), &value); err != nil {
				return out, err
			}
			if out.Body == nil {
				out.Body = map[string]any{}
			}
			out.Body[parts[0]] = value
			i++
		case strings.Contains(arg, "="):
			parts := strings.SplitN(arg, "=", 2)
			if out.Body == nil {
				out.Body = map[string]any{}
			}
			setBodyValue(out.Body, parts[0], parts[1])
			i++
		default:
			out.FilePaths = append(out.FilePaths, arg)
			i++
		}
	}
	if !explicitMethod && methodOverride != "" {
		out.Method = methodOverride
	}
	return out, nil
}

func readBodyData(source string) (map[string]any, error) {
	var data []byte
	var err error
	switch {
	case source == "-":
		data, err = readStdin()
	case strings.HasPrefix(source, "@"):
		filePath := strings.TrimPrefix(source, "@")
		if filePath == "" {
			return nil, errors.New("-d @ requires a file path")
		}
		data, err = os.ReadFile(filePath)
	default:
		data = []byte(source)
	}
	if err != nil {
		return nil, err
	}
	var body map[string]any
	if err := json.Unmarshal(data, &body); err != nil {
		return nil, err
	}
	return body, nil
}

func setBodyValue(body map[string]any, rawKey string, value string) {
	if !strings.Contains(rawKey, "[") {
		body[rawKey] = value
		return
	}
	keys := parseBracketKeys(rawKey)
	if len(keys) == 0 {
		return
	}
	body[keys[0]] = setNestedValue(body[keys[0]], keys[1:], value)
}

func parseBracketKeys(raw string) []string {
	parts := strings.Split(raw, "[")
	keys := []string{parts[0]}
	for _, part := range parts[1:] {
		keys = append(keys, strings.TrimSuffix(part, "]"))
	}
	return keys
}

func setNestedValue(current any, keys []string, value any) any {
	if len(keys) == 0 {
		return value
	}
	key := keys[0]
	if idx, err := strconv.Atoi(key); err == nil {
		var arr []any
		if existing, ok := current.([]any); ok {
			arr = existing
		}
		for len(arr) <= idx {
			arr = append(arr, nil)
		}
		arr[idx] = setNestedValue(arr[idx], keys[1:], value)
		return arr
	}
	obj, ok := current.(map[string]any)
	if !ok {
		obj = map[string]any{}
	}
	obj[key] = setNestedValue(obj[key], keys[1:], value)
	return obj
}
