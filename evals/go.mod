module github.com/teoeter/baukasten-factory/evals

go 1.26.0

require github.com/teoeter/baukasten-factory/core v0.0.0

require (
	github.com/bmatcuk/doublestar/v4 v4.10.7 // indirect
	github.com/santhosh-tekuri/jsonschema/v6 v6.0.3 // indirect
	github.com/teoeter/baukasten-factory/fgc v0.0.0 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	golang.org/x/text v0.14.0 // indirect
)

replace (
	github.com/teoeter/baukasten-factory/core => ../core
	github.com/teoeter/baukasten-factory/fgc => ../fgc
)
