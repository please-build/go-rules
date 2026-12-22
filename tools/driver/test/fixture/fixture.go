// Package fixture is loaded through the package driver by graph_test.
package fixture

import (
	"encoding" // An import-free package in the stdlib

	"github.com/please-build/go-rules/tools/driver/test/fixture/leaf"
)

// Marshaler refers to types from both of our dependencies.
type Marshaler interface {
	encoding.TextMarshaler
	Answer() leaf.Answer
}
