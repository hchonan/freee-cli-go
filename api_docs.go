package main

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

func listEndpoints(service apiType, filter string) string {
	schema, err := loadMinimalSchema(service)
	if err != nil {
		return err.Error()
	}
	type row struct {
		Path string
		Ops  []string
	}
	var rows []row
	for p, item := range schema.Paths {
		short := toShorthand(service, p)
		var ops []string
		for _, m := range []struct {
			name string
			op   *minimalOperation
		}{{"get", item.Get}, {"post", item.Post}, {"put", item.Put}, {"delete", item.Delete}, {"patch", item.Patch}} {
			if m.op == nil {
				continue
			}
			summary := strings.TrimSuffix(strings.ReplaceAll(m.op.Summary, "一覧の", ""), "の")
			ops = append(ops, fmt.Sprintf("%s(%s)", m.name, summary))
		}
		if filter == "" || strings.Contains(short, filter) || strings.Contains(strings.Join(ops, " "), filter) {
			rows = append(rows, row{Path: short, Ops: ops})
		}
	}
	if len(rows) == 0 {
		return fmt.Sprintf("No endpoints matching '%s'. Run: freee %s ls", filter, service)
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Path < rows[j].Path })
	maxLen := 8
	for _, r := range rows {
		if len(r.Path) > maxLen {
			maxLen = len(r.Path)
		}
	}
	lines := []string{fmt.Sprintf("%-*s  OPERATIONS", maxLen, "RESOURCE")}
	for _, r := range rows {
		lines = append(lines, fmt.Sprintf("%-*s  %s", maxLen, r.Path, strings.Join(r.Ops, " | ")))
	}
	return strings.Join(lines, "\n")
}

func toShorthand(service apiType, fullPath string) string {
	prefix := apiMeta[service].Prefix
	return strings.TrimPrefix(fullPath, prefix)
}

func generateMethodList(service apiType, concretePath string) string {
	schemaPath := resolveSchemaPath(service, concretePath)
	if schemaPath == "" {
		return fmt.Sprintf("パス '%s' は %s に見つかりません。", concretePath, apiMeta[service].Name)
	}
	schema, _ := loadMinimalSchema(service)
	item := schema.Paths[schemaPath]
	lines := []string{fmt.Sprintf("%s: %s", apiMeta[service].Name, schemaPath), ""}
	for _, m := range []struct {
		name string
		op   *minimalOperation
	}{{"get", item.Get}, {"post", item.Post}, {"put", item.Put}, {"delete", item.Delete}, {"patch", item.Patch}} {
		if m.op != nil {
			lines = append(lines, fmt.Sprintf("  %s  %s", strings.ToUpper(m.name), m.op.Summary), fmt.Sprintf("    freee %s %s %s --help", service, m.name, concretePath), "")
		}
	}
	return strings.Join(lines, "\n")
}

func generateDocs(service apiType, concretePath, method string, includeResponse bool) string {
	schemaPath := resolveSchemaPath(service, concretePath)
	if schemaPath == "" {
		return fmt.Sprintf("パス '%s' は %s に見つかりません。", concretePath, apiMeta[service].Name)
	}
	full, err := loadFullSchema(service)
	if err != nil {
		return err.Error()
	}
	paths := asMap(full["paths"])
	pathItem := asMap(paths[schemaPath])
	op := asMap(pathItem[strings.ToLower(method)])
	if op == nil {
		return fmt.Sprintf("%s %s は見つかりません。", strings.ToUpper(method), schemaPath)
	}
	lines := []string{fmt.Sprintf("%s %s", strings.ToUpper(method), schemaPath)}
	if s := asString(op["summary"]); s != "" {
		lines = append(lines, "", stripHTML(s))
	}
	if d := asString(op["description"]); d != "" {
		lines = append(lines, "", stripHTML(d))
	}
	if params, ok := op["parameters"].([]any); ok && len(params) > 0 {
		lines = append(lines, "", "Parameters:")
		for _, raw := range params {
			param := resolveParamRef(asMap(raw), full)
			name := asString(param["name"])
			desc := stripHTML(asString(param["description"]))
			required, _ := param["required"].(bool)
			req := ""
			if required {
				req = " (必須)"
			}
			lines = append(lines, fmt.Sprintf("  %-28s %s", name+req, desc))
		}
	}
	if rb := asMap(op["requestBody"]); rb != nil {
		lines = append(lines, "", "Request Body:")
		renderSchemaLines(&lines, firstContentSchema(rb), full, "  ", 0)
	}
	if includeResponse {
		if responses := asMap(op["responses"]); responses != nil {
			lines = append(lines, "", "Responses:")
			keys := sortedKeys(responses)
			for _, code := range keys {
				resp := asMap(responses[code])
				lines = append(lines, "  "+code+" "+stripHTML(asString(resp["description"])))
				renderSchemaLines(&lines, firstContentSchema(resp), full, "    ", 0)
			}
		}
	}
	lines = append(lines, "", "Examples:", fmt.Sprintf("  freee %s %s %s --help", service, strings.ToLower(method), concretePath))
	return strings.Join(lines, "\n")
}

func generateSpec(service apiType, concretePath string) string {
	schemaPath := resolveSchemaPath(service, concretePath)
	if schemaPath == "" {
		return fmt.Sprintf("パス '%s' は %s に見つかりません。", concretePath, apiMeta[service].Name)
	}
	full, err := loadFullSchema(service)
	if err != nil {
		return err.Error()
	}
	paths := asMap(full["paths"])
	data, _ := json.MarshalIndent(paths[schemaPath], "", "  ")
	return string(data)
}

func firstContentSchema(obj map[string]any) map[string]any {
	content := asMap(obj["content"])
	if content == nil {
		return nil
	}
	for _, media := range sortedKeys(content) {
		if schema := asMap(asMap(content[media])["schema"]); schema != nil {
			return schema
		}
	}
	return nil
}

func renderSchemaLines(lines *[]string, schema map[string]any, root map[string]any, indent string, depth int) {
	if schema == nil || depth > 2 {
		return
	}
	resolved := resolveSchemaRef(schema, root)
	if props := asMap(resolved["properties"]); props != nil {
		required := map[string]bool{}
		for _, r := range asSlice(resolved["required"]) {
			required[asString(r)] = true
		}
		for _, name := range sortedKeys(props) {
			prop := resolveSchemaRef(asMap(props[name]), root)
			req := ""
			if required[name] {
				req = " (必須)"
			}
			desc := stripHTML(asString(prop["description"]))
			*lines = append(*lines, fmt.Sprintf("%s%-28s %s", indent, name+req, desc))
			renderSchemaLines(lines, prop, root, indent+"  ", depth+1)
		}
		return
	}
	if items := asMap(resolved["items"]); items != nil {
		renderSchemaLines(lines, items, root, indent, depth+1)
	}
}

func resolveParamRef(param map[string]any, root map[string]any) map[string]any {
	ref := asString(param["$ref"])
	if ref == "" {
		return param
	}
	prefix := "#/components/parameters/"
	if strings.HasPrefix(ref, prefix) {
		params := asMap(asMap(root["components"])["parameters"])
		if resolved := asMap(params[strings.TrimPrefix(ref, prefix)]); resolved != nil {
			return resolved
		}
	}
	return param
}

func resolveSchemaRef(schema map[string]any, root map[string]any) map[string]any {
	if schema == nil {
		return nil
	}
	if ref := asString(schema["$ref"]); strings.HasPrefix(ref, "#/components/schemas/") {
		schemas := asMap(asMap(root["components"])["schemas"])
		if resolved := asMap(schemas[strings.TrimPrefix(ref, "#/components/schemas/")]); resolved != nil {
			return resolveSchemaRef(resolved, root)
		}
	}
	for _, key := range []string{"allOf", "oneOf", "anyOf"} {
		if arr := asSlice(schema[key]); len(arr) > 0 {
			return resolveSchemaRef(asMap(arr[0]), root)
		}
	}
	return schema
}

func stripHTML(s string) string {
	re := regexp.MustCompile(`<[^>]*>`)
	replaced := re.ReplaceAllString(s, "")
	replacer := strings.NewReplacer("&lt;", "<", "&gt;", ">", "&amp;", "&", "&quot;", `"`, "&#39;", "'")
	return strings.TrimSpace(replacer.Replace(replaced))
}
