// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package yamlutils

import (
	"encoding/json"
	"errors"
	"io"

	"github.com/go-openapi/go-yaml/codec"
)

// BytesToJSON converts a YAML document to the JSON that holds the same values, in the same order.
//
// Any document converts, whatever its root: most plain text is a YAML string, and an empty document gives null.
// For a stream of several documents, BytesToJSON converts the first, and returns an error if another one is not valid YAML.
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

	return out, nil
}

// WriteToJSON converts the first YAML document read from r to JSON, and writes it to w.
//
// It reads YAML and writes JSON as [BytesToJSON] does, with the same options. It does not hold the JSON in memory,
// but holds the YAML document whole while it reads it.
//
// When r holds another document, WriteToJSON writes the first one whole, then returns an error that wraps
// [github.com/go-openapi/go-yaml/errors.ErrMultipleDocuments]. It does not check that the other document is valid.
//
// An error of r or w is returned as it is. The other errors wrap [ErrYAML], and quote no line of the document.
// After an error other than ErrMultipleDocuments, w may hold a part of the JSON.
func WriteToJSON(w io.Writer, r io.Reader, opts ...Option) error {
	src, dst := &reader{Reader: r}, &writer{Writer: w}
	err := codec.WriteToJSON(dst, src, parserOptions(opts)...)
	switch {
	case err == nil:
		return nil
	case src.err != nil:
		return src.err
	case dst.err != nil:
		return dst.err
	default:
		return conversionError{err: err}
	}
}

// reader keeps the error that stopped the reader, to tell it from a fault of the document.
type reader struct {
	io.Reader

	err error
}

func (r *reader) Read(p []byte) (int, error) {
	n, err := r.Reader.Read(p)
	if err != nil && !errors.Is(err, io.EOF) {
		r.err = err
	}

	return n, err
}

// writer keeps the error that stopped the writer, to tell it from a fault of the document.
type writer struct {
	io.Writer

	err error
}

func (w *writer) Write(p []byte) (int, error) {
	n, err := w.Writer.Write(p)
	if err != nil {
		w.err = err
	}

	return n, err
}
