package main

type parsedCommand struct {
	Group   string
	Command string
	Method  string
	Args    []string
}

type apiInput struct {
	Path      string
	Method    string
	Query     map[string]string
	Body      map[string]any
	Flags     []string
	FilePaths []string
}
