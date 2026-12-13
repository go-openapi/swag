// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package yamlutils

import "github.com/go-openapi/swag/yamlutils/internal/legacy"

// YAMLMapSlice represents a YAML object, with the order of keys maintained.
//
// It is similar to [github.com/go-openapi/swag/jsonutils.JSONMapSlice],
// and also knows how to marshal and unmarshal YAML with go.yaml.in/yaml/v3.
//
// It behaves like an ordered map, but keys can't be accessed in constant time.
type YAMLMapSlice = legacy.YAMLMapSlice

// YAMLMapItem represents the value of a key in a YAML object held by [YAMLMapSlice].
//
// It is the same type as [github.com/go-openapi/swag/jsonutils.JSONMapItem], with the same limitation:
// do not marshal or unmarshal this type outside of a [YAMLMapSlice].
type YAMLMapItem = legacy.YAMLMapItem
