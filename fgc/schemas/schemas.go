// Package schemas embeds the Federated Gate Contracts specifications.
package schemas

import _ "embed"

// Contract is the specification of a package's contract.yaml.
//
//go:embed contract.schema.yaml
var Contract []byte

// Factory is the specification of factory.yaml.
//
//go:embed factory.schema.yaml
var Factory []byte

// Tasks is the specification of a task file: the tasks of a plan that one
// step of a factory works through, one after another.
//
//go:embed tasks.schema.yaml
var Tasks []byte
