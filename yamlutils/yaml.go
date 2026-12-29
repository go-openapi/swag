// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package yamlutils

import (
	"encoding/json"
	"fmt"

	"github.com/go-openapi/go-yaml/codec"
)

// BytesToJSON converts a YAML document to the JSON that holds the same values, in the same order.
//
// The root of the document must be an object. For a stream of several documents, BytesToJSON converts the first,
// and returns an error if another one is not valid YAML.
//
// By default, BytesToJSON reads YAML 1.2. It returns an error for a mapping that repeats a key:
// use [WithAllowDuplicateKeys] to keep the first value.
//
// It is as lenient as go.yaml.in/yaml/v3 on two other points:
//
//   - a "<<" key merges mappings: use [WithoutMergeKeys] to keep it as an ordinary key (strict YAML 1.2);
//   - a quoted string or a flow collection may continue on a line that is not indented:
//     use [WithStrictIndent] to reject it.
//
// Use [WithStrict] to reject both, and [WithYAML11] to read "yes" as true and "010" as 8.
//
// Numbers keep their digits, whatever their size. A key that is not a string is named by its value, so "1.10: a"
// converts to {"1.1":"a"}: quote such a key to keep its text.
//
// BytesToJSON returns an error for a value that JSON cannot write, such as .inf or a collection used as a key,
// and for a document whose aliases expand to far more than it holds. The source must be UTF-8.
//
// The errors wrap [ErrYAML]. Their message gives the line and the column, and quotes no line of the document.
func BytesToJSON(data []byte, opts ...Option) (json.RawMessage, error) {
	out, err := codec.ToJSON(data, parserOptions(opts)...)
	if err != nil {
		return nil, conversionError{err: err}
	}
	if len(out) == 0 || out[0] != '{' {
		return nil, fmt.Errorf("only YAML documents that are objects are supported: %w", ErrYAML)
	}

	return out, nil
}
