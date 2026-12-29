// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package swag

import (
	"github.com/go-openapi/jsonpointer/jsonname"
)

// DefaultJSONNameProvider is the default cache for types
//
// Deprecated: use [github.com/go-openapi/jsonpointer/jsonname.DefaultJSONNameProvider] instead.
//
//go:fix inline
var DefaultJSONNameProvider = jsonname.DefaultJSONNameProvider

// NameProvider represents an object capable of translating from go property names
// to json property names.
//
// Deprecated: use [github.com/go-openapi/jsonpointer/jsonname.NameProvider] instead.
//
//go:fix inline
type NameProvider = jsonname.NameProvider

// NewNameProvider creates a new name provider
//
// Deprecated: use [github.com/go-openapi/jsonpointer/jsonname.NewNameProvider] instead.
//
//go:fix inline
func NewNameProvider() *jsonname.NameProvider { return jsonname.NewNameProvider() }
