// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package yamlutils provides utilities to work with YAML documents.
//
// Use [BytesToJSON] to convert a YAML document to JSON, or [WriteToJSON] to convert it from a reader to a writer.
//
// To read and write YAML objects with the order of keys maintained,
// use [github.com/go-openapi/go-yaml/codec.MapSlice]: it replaces [YAMLMapSlice], which is deprecated.
package yamlutils
