module tools/schemafields

go 1.26.0

require (
	github.com/google/go-cmp v0.7.0
	github.com/google/go-github/v94/tools/retry v0.0.0
)

replace github.com/google/go-github/v94/tools/retry => ../retry
