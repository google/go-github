module tools

go 1.26.0

require (
	github.com/alecthomas/kong v1.17.0
	github.com/getkin/kin-openapi v0.154.0
	github.com/google/go-cmp v0.7.0
	github.com/google/go-github/v94 v94.0.0
	github.com/google/go-github/v94/tools/retry v0.0.0
	go.yaml.in/yaml/v3 v3.0.6
	golang.org/x/sync v0.25.0
)

require (
	github.com/go-openapi/jsonpointer v0.22.5 // indirect
	github.com/go-openapi/swag/jsonname v0.25.5 // indirect
	github.com/google/go-querystring v1.2.0 // indirect
	github.com/santhosh-tekuri/jsonschema/v6 v6.0.3 // indirect
	go.yaml.in/yaml/v4 v4.0.0 // indirect
	golang.org/x/oauth2 v0.38.0 // indirect
	golang.org/x/text v0.39.0 // indirect
)

// Use version at HEAD, not the latest published.
replace github.com/google/go-github/v94 => ../

replace github.com/google/go-github/v94/tools/retry => ./retry
