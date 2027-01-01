// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package loading

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"path/filepath"
)

// JSONMatcher matches json for a file loader.
func JSONMatcher(path string) bool {
	ext := filepath.Ext(path)
	return ext == ".json" || ext == ".jsn" || ext == ".jso"
}

// JSONDoc loads a json document from either a file or a remote url.
//
// With [WithContentNegotiation], a document detected as YAML is converted to JSON, like [YAMLDoc] does.
// Without it, the document is returned as it is stored.
func JSONDoc(path string, opts ...Option) (json.RawMessage, error) {
	o := optionsWithDefaults(opts)
	data, contentType, err := o.load(path)
	if err != nil {
		return nil, errors.Join(err, ErrLoader)
	}

	if o.negotiate && o.detectFormat(path, contentType, FormatJSON) == FormatYAML {
		return o.yamlToJSON(data)
	}

	return json.RawMessage(data), nil
}

// JSONReader opens a document from either a file or a remote url and returns a reader of its JSON content.
//
// A JSON document is streamed as it is read, as with [ReaderFromFileOrHTTP].
// A YAML document is read in memory and converted to JSON first, so that its errors are returned at once.
// Use [WriteJSON] to convert it without holding the JSON in memory. [WithYAMLOptions] tells how to read YAML.
//
// The format comes from the file extension (see [FormatFromPath]), and defaults to JSON.
// With [WithContentNegotiation], the Content-Type of a remote document comes first.
//
// The caller must close the reader.
func JSONReader(path string, opts ...Option) (io.ReadCloser, error) {
	o := optionsWithDefaults(opts)
	res, err := o.open(path)
	if err != nil {
		return nil, errors.Join(err, ErrLoader)
	}

	if o.detectFormat(path, res.contentType, FormatJSON) != FormatYAML {
		return res.ReadCloser, nil
	}

	defer closeBody(res)

	data, err := io.ReadAll(res)
	if err != nil {
		return nil, errors.Join(err, ErrLoader)
	}

	doc, err := o.yamlToJSON(data)
	if err != nil {
		return nil, err
	}

	return io.NopCloser(bytes.NewReader(doc)), nil
}

// WriteJSON loads a document from either a file or a remote url and writes its JSON content to w.
//
// A JSON document is copied as it is stored, without checking it. A YAML document is converted to JSON,
// with the same checks as [YAMLDoc]. WriteJSON holds the YAML in memory, but not the JSON.
// For a YAML stream of several documents, it converts the first and does not read the others.
//
// The format is detected as in [JSONReader]. [WithYAMLOptions] tells how to read YAML.
//
// After an error, w may hold a part of the document. An error of w is returned as it is.
func WriteJSON(w io.Writer, path string, opts ...Option) error {
	o := optionsWithDefaults(opts)
	res, err := o.open(path)
	if err != nil {
		return errors.Join(err, ErrLoader)
	}
	defer closeBody(res)

	if o.detectFormat(path, res.contentType, FormatJSON) == FormatYAML {
		return o.writeYAMLToJSON(w, res)
	}

	_, err = io.Copy(w, res)

	return err
}
