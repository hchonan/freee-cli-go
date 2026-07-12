package main

func parseCommand(argv []string) parsedCommand {
	if len(argv) == 0 {
		return parsedCommand{Group: "help", Command: "help"}
	}
	group := argv[0]
	rest := argv[1:]
	if isAPIService(group) {
		if len(rest) == 0 {
			return parsedCommand{Group: group, Command: "ls"}
		}
		first := rest[0]
		remaining := rest[1:]
		if first == "ls" {
			return parsedCommand{Group: group, Command: "ls", Args: remaining}
		}
		methods := map[string]string{"get": "GET", "post": "POST", "put": "PUT", "delete": "DELETE", "patch": "PATCH"}
		if method, ok := methods[first]; ok {
			return parsedCommand{Group: group, Command: "api", Method: method, Args: remaining}
		}
		return parsedCommand{Group: group, Command: "api", Args: rest}
	}
	if group == "configure" {
		return parsedCommand{Group: "configure", Command: "configure", Args: rest}
	}
	if len(rest) == 0 {
		return parsedCommand{Group: group, Command: group}
	}
	return parsedCommand{Group: group, Command: rest[0], Args: rest[1:]}
}

func isAPIService(s string) bool {
	_, ok := apiMeta[apiType(s)]
	return ok
}

func handleAPICommand(service apiType, method string, args []string) (string, error) {
	input, err := parseAPIInput(args, method)
	if err != nil {
		return "", err
	}
	if hasFlag(input.Flags, "--help") {
		if input.Method != "" {
			return generateDocs(service, input.Path, input.Method, hasFlag(input.Flags, "--response")), nil
		}
		return generateMethodList(service, input.Path), nil
	}
	if hasFlag(input.Flags, "--spec") {
		return generateSpec(service, input.Path), nil
	}
	return executeAPIRequest(service, input)
}
