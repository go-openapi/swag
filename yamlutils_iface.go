// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package swag

import (
	"encoding/json"
)

// YAMLToJSON used to convert YAML unmarshaled data into json compatible data.
//
// It is no longer supported and is a no-op.
//
// Deprecated: use [yamlutils.BytesToJSON] instead.
func YAMLToJSON(data any) (json.RawMessage, error) {
	_ = data

	return json.RawMessage{}, nil
}

// BytesToYAMLDoc converts a byte slice into a YAML document
//
// It is no longer supported and is a no-op.
//
// Deprecated: use [yamlutils.BytesToJSON] instead.
func BytesToYAMLDoc(data []byte) (any, error) {
	_ = data

	return json.RawMessage{}, nil
}
