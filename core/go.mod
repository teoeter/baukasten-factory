module github.com/teoeter/baukasten-factory/core

go 1.26.0

require (
	github.com/bmatcuk/doublestar/v4 v4.10.7
	github.com/teoeter/baukasten-factory/fgc v0.0.0
	go.yaml.in/yaml/v3 v3.0.6
)

require (
	github.com/santhosh-tekuri/jsonschema/v6 v6.0.3 // indirect
	golang.org/x/text v0.14.0 // indirect
)

replace github.com/teoeter/baukasten-factory/fgc => ../fgc
