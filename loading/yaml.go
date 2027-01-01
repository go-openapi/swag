// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package loading

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path/filepath"

	yamlerrors "github.com/go-openapi/go-yaml/errors"

	"github.com/go-openapi/swag/yamlutils"
)

// YAMLMatcher matches yaml for a file loader.
func YAMLMatcher(path string) bool {
	ext := filepath.Ext(path)
	return ext == ".yaml" || ext == ".yml"
}

// YAMLDoc loads a yaml document from either http or a file and converts it to json.
//
// Use [WithYAMLOptions] to change how the document is read. See [yamlutils.BytesToJSON] for the defaults.
//
// The root of the document must be an object or an array. Most plain text, an HTML page included, reads as a YAML string,
// so YAMLDoc returns an error that wraps [yamlutils.ErrYAML] for any other root, or for an empty document.
//
// With [WithContentNegotiation], a document detected as JSON is returned as it is stored, without conversion.
func YAMLDoc(path string, opts ...Option) (json.RawMessage, error) {
	o := optionsWithDefaults(opts)
	data, contentType, err := o.load(path)
	if err != nil {
		return nil, err
	}

	if o.negotiate && o.detectFormat(path, contentType, FormatYAML) == FormatJSON {
		return json.RawMessage(data), nil
	}

	return o.yamlToJSON(data)
}

// yamlToJSON converts a YAML document whose root is an object or an array.
func (o options) yamlToJSON(data []byte) (json.RawMessage, error) {
	doc, err := yamlutils.BytesToJSON(data, o.yamlOptions...)
	if err != nil {
		return nil, err
	}
	if !isCollection(doc) {
		return nil, errYAMLRoot()
	}

	return doc, nil
}

// writeYAMLToJSON converts a YAML document as yamlToJSON does, from a reader to a writer.
//
// Like yamlToJSON, it accepts a stream of several documents and converts the first.
func (o options) writeYAMLToJSON(w io.Writer, r io.Reader) error {
	err := yamlutils.WriteToJSON(&collectionWriter{w: w}, r, o.yamlOptions...)
	if errors.Is(err, yamlerrors.ErrMultipleDocuments) {
		return nil
	}

	return err
}

// collectionWriter writes JSON to w, and fails before the first byte when the root is neither an object nor an array.
type collectionWriter struct {
	w       io.Writer
	started bool
}

func (c *collectionWriter) Write(p []byte) (int, error) {
	if !c.started && len(p) > 0 {
		if !isCollection(p) {
			return 0, errYAMLRoot()
		}
		c.started = true
	}

	return c.w.Write(p)
}

// isCollection tells if doc, or the start of it, is a JSON object or array with no leading space.
func isCollection(doc []byte) bool {
	return len(doc) > 0 && (doc[0] == '{' || doc[0] == '[')
}

func errYAMLRoot() error {
	return fmt.Errorf("the root of the YAML document must be an object or an array: %w", yamlutils.ErrYAML)
}

// YAMLData used to load a yaml document from either http or a file.
//
// Deprecated: use [YAMLDoc] instead.
//
//go:fix inline
func YAMLData(path string, opts ...Option) (any, error) {
	return YAMLDoc(path, opts...)
}
