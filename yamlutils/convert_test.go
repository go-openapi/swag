// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package yamlutils

import (
	"encoding/json"
	"iter"
	"slices"
	"testing"

	yamlerrors "github.com/go-openapi/go-yaml/errors"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

// convertCase holds a document and the JSON it converts to. An empty want stands for an error.
type convertCase struct {
	name string
	src  string
	opts []Option
	want string
}

func convertCases() iter.Seq[convertCase] {
	const (
		merge   = "b: &b {x: 1, y: 2}\nm: {<<: *b, x: 3}\n"
		merged  = `{"b":{"x":1,"y":2},"m":{"x":3,"y":2}}`
		repeat  = "a: 1\nb: 2\na: 3\n"
		lax     = "a: \"one\ntwo\"\nb: {\n  c: 1\n}\n"
		scalars = "a: yes\nb: 010\nc: 0x1F\nd: 1:30\n"
	)
	strict := []Option{WithStrict()}

	return slices.Values([]convertCase{
		{name: "order of keys", src: "z: 1\na: {y: 2, b: [3]}\n", want: `{"z":1,"a":{"y":2,"b":[3]}}`},
		{name: "JSON", src: `{"a": [1, "b", null, true]}`, want: `{"a":[1,"b",null,true]}`},

		// repeated keys
		{name: "repeated key", src: repeat},
		{name: "repeated key in a nested mapping", src: "a:\n  b: 1\n  b: 1\n"},
		{name: "repeated key, allowed", src: repeat, opts: []Option{WithAllowDuplicateKeys()}, want: `{"a":1,"b":2}`},
		{
			name: "repeated section, allowed", src: "a: {x: 1}\na: {y: 2}\n", opts: []Option{WithAllowDuplicateKeys()},
			want: `{"a":{"x":1}}`,
		},
		{name: "repeated key, allowed then strict", src: repeat, opts: []Option{WithAllowDuplicateKeys(), WithStrict()}},
		{
			name: "key that overrides a merged one is no repeat", src: "b: &b {x: 1}\nm: {<<: *b, x: 2}\n",
			want: `{"b":{"x":1},"m":{"x":2}}`,
		},

		// lenient by default
		{name: "merge key", src: merge, want: merged},
		{
			name: "merge key read as an ordinary key", src: merge, opts: []Option{WithoutMergeKeys()},
			want: `{"b":{"x":1,"y":2},"m":{"<<":{"x":1,"y":2},"x":3}}`,
		},
		{name: "merge key, strict", src: "b: &b {x: 1}\nm: {<<: *b}\n", opts: strict, want: `{"b":{"x":1},"m":{"<<":{"x":1}}}`},
		{name: "tagged merge key, strict", src: "b: &b {x: 1}\nm: {!!merge <<: *b}\n", opts: strict, want: `{"b":{"x":1},"m":{"x":1}}`},
		{name: "lax indentation", src: lax, want: `{"a":"one two","b":{"c":1}}`},
		{name: "lax indentation, rejected", src: lax, opts: []Option{WithStrictIndent()}},
		{name: "lax indentation, strict", src: lax, opts: strict},

		// scalars
		{name: "YAML 1.2 scalars", src: scalars, want: `{"a":"yes","b":10,"c":31,"d":"1:30"}`},
		{name: "YAML 1.1 scalars", src: scalars, opts: []Option{WithYAML11()}, want: `{"a":true,"b":8,"c":31,"d":90}`},
		{
			name: "YAML 1.1 always merges", src: merge, opts: []Option{WithYAML11(), WithoutMergeKeys()},
			want: `{"b":{"x":1,"true":2},"m":{"x":3,"true":2}}`,
		},
		{
			name: "numbers keep their digits", src: "a: 18446744073709551615\nb: 123456789012345678901234567890\nc: 1.50\n",
			want: `{"a":18446744073709551615,"b":123456789012345678901234567890,"c":1.50}`,
		},
		{name: "timestamp is a string", src: "a: 2001-12-14\n", want: `{"a":"2001-12-14"}`},
		{name: "null", src: "a:\nb: ~\n", want: `{"a":null,"b":null}`},
		{name: "keys that are not strings", src: "200: a\ntrue: b\n1.10: c\n", want: `{"200":"a","true":"b","1.1":"c"}`},
		{name: "text tagged as an integer", src: "a: !!int abc\n"},
		{name: "infinity", src: "a: .inf\n"},
		{name: "collection as a key", src: "? [a]\n: 1\n"},

		// documents
		{name: "first of several documents", src: "a: 1\n---\nb: 2\n", want: `{"a":1}`},
		{name: "invalid second document", src: "a: 1\n---\nb: [\n"},
		{name: "empty", src: ""},
		{name: "null document", src: "null\n"},
		{name: "array document", src: "- a\n"},
		{name: "scalar document", src: "a\n"},
		{name: "not YAML", src: "name:\tgreetings: hello\n"},
	})
}

func TestBytesToJSON(t *testing.T) {
	for tc := range convertCases() {
		t.Run(tc.name, func(t *testing.T) {
			got, err := BytesToJSON([]byte(tc.src), tc.opts...)
			if tc.want == "" {
				require.ErrorIs(t, err, ErrYAML)
				assert.Nil(t, got)

				return
			}
			require.NoError(t, err)
			// compare text: the order of keys and the digits of numbers matter
			assert.Equal(t, tc.want, string(got))
		})
	}
}

func TestConversionError(t *testing.T) {
	_, err := BytesToJSON([]byte("password: s3cr3t\nb: 1\nb: 2\n"))

	require.ErrorIs(t, err, ErrYAML)
	require.ErrorIs(t, err, yamlerrors.ErrDuplicateKey)
	assert.Contains(t, err.Error(), "[3:1]", "the error should give the position")
	assert.NotContains(t, err.Error(), "s3cr3t", "the error should not quote the lines of the document")
	assert.NotContains(t, err.Error(), "\n")
}

func TestYAMLDocConvertsLikeBytesToJSON(t *testing.T) {
	want, err := BytesToJSON(fixture2224)
	require.NoError(t, err)

	doc, err := BytesToYAMLDoc(fixture2224)
	require.NoError(t, err)
	got, err := YAMLToJSON(doc)
	require.NoError(t, err)

	assert.Equal(t, string(want), string(got))
}

func FuzzBytesToJSON(f *testing.F) {
	for tc := range convertCases() {
		f.Add([]byte(tc.src))
	}
	for _, fixture := range [][]byte{fixtureSpecTags, fixture2224, fixtureWithQuotedYKey, fixtureWithYKey} {
		f.Add(fixture)
	}

	f.Fuzz(func(t *testing.T, data []byte) {
		for _, opts := range [][]Option{nil, {WithAllowDuplicateKeys()}, {WithStrict()}, {WithYAML11()}} {
			out, err := BytesToJSON(data, opts...)
			if err != nil {
				require.ErrorIs(t, err, ErrYAML)

				continue
			}
			require.True(t, json.Valid(out), "invalid JSON: %q", out)
			require.Equal(t, byte('{'), out[0])
		}
	})
}
