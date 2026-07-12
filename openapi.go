package main

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
)

var loadedSchemas = map[apiType]*minimalSchema{}

var fullSchemas = map[apiType]map[string]any{}

var regexCache = map[string]*regexp.Regexp{}

func loadMinimalSchema(service apiType) (*minimalSchema, error) {
	if s := loadedSchemas[service]; s != nil {
		return s, nil
	}
	meta := apiMeta[service]
	data, err := embeddedFiles.ReadFile("openapi/minimal/" + meta.SchemaFile)
	if err != nil {
		return nil, err
	}
	var schema minimalSchema
	if err := json.Unmarshal(data, &schema); err != nil {
		return nil, err
	}
	loadedSchemas[service] = &schema
	return &schema, nil
}

func loadFullSchema(service apiType) (map[string]any, error) {
	if s := fullSchemas[service]; s != nil {
		return s, nil
	}
	data, err := embeddedFiles.ReadFile("openapi/" + apiMeta[service].FullFile)
	if err != nil {
		return nil, err
	}
	var schema map[string]any
	if err := json.Unmarshal(data, &schema); err != nil {
		return nil, err
	}
	fullSchemas[service] = schema
	return schema, nil
}

func expandPath(service apiType, input string) string {
	if strings.HasPrefix(input, "/") {
		return input
	}
	return apiMeta[service].Prefix + input
}

func schemaPathRegex(schemaPath string) *regexp.Regexp {
	if r := regexCache[schemaPath]; r != nil {
		return r
	}
	var pattern strings.Builder
	pattern.WriteString("^")
	for i := 0; i < len(schemaPath); {
		if schemaPath[i] == '{' {
			if end := strings.IndexByte(schemaPath[i:], '}'); end >= 0 {
				pattern.WriteString("[^/]+")
				i += end + 1
				continue
			}
		}
		pattern.WriteString(regexp.QuoteMeta(schemaPath[i : i+1]))
		i++
	}
	pattern.WriteString("$")
	r := regexp.MustCompile(pattern.String())
	regexCache[schemaPath] = r
	return r
}

func resolveSchemaPath(service apiType, concretePath string) string {
	full := expandPath(service, concretePath)
	schema, err := loadMinimalSchema(service)
	if err != nil {
		return ""
	}
	if _, ok := schema.Paths[full]; ok {
		return full
	}
	for p := range schema.Paths {
		if schemaPathRegex(p).MatchString(full) {
			return p
		}
	}
	return ""
}

func validatePath(service apiType, method, path string) validationResult {
	schema, err := loadMinimalSchema(service)
	if err != nil {
		return validationResult{Message: err.Error()}
	}
	upper := strings.ToUpper(method)
	full := expandPath(service, path)
	if item, ok := schema.Paths[full]; ok {
		if op := operationForMethod(item, upper); op != nil {
			return validationResult{Valid: true, Message: "Valid path and method", Operation: op, ActualPath: full, Service: service, BaseURL: baseURL(service)}
		}
	}
	for p, item := range schema.Paths {
		if schemaPathRegex(p).MatchString(full) {
			if op := operationForMethod(item, upper); op != nil {
				return validationResult{Valid: true, Message: "Valid path and method", Operation: op, ActualPath: full, Service: service, BaseURL: baseURL(service)}
			}
		}
	}
	return validationResult{Message: fmt.Sprintf("Invalid path or method: %s %s for %s", upper, full, service)}
}

func operationForMethod(item minimalPathItem, method string) *minimalOperation {
	switch method {
	case "GET":
		return item.Get
	case "POST":
		return item.Post
	case "PUT":
		return item.Put
	case "DELETE":
		return item.Delete
	case "PATCH":
		return item.Patch
	default:
		return nil
	}
}

func baseURL(service apiType) string {
	env := os.Getenv("FREEE_API_BASE_URL_" + strings.ToUpper(string(service)))
	if env != "" {
		return strings.TrimRight(env, "/")
	}
	return apiMeta[service].BaseURL
}
