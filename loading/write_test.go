// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package loading

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/go-openapi/swag/yamlutils"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

var errFullDisk = errors.New("disk full")

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errFullDisk }

func TestWriteJSON(t *testing.T) {
	t.Run("should copy a JSON document", func(t *testing.T) {
		out, err := writeBytes(filepath.Join("testdata", "petstore_fixture.json"))
		require.NoError(t, err)
		assert.Equal(t, jsonPetStore, out)
	})

	t.Run("should write what YAMLDoc returns", func(t *testing.T) {
		pth := filepath.Join("testdata", "petstore_fixture.yaml")
		want, err := YAMLDoc(pth)
		require.NoError(t, err)

		out, err := writeBytes(pth)
		require.NoError(t, err)
		assert.Equal(t, string(want), string(out))
	})

	t.Run("should convert a remote YAML document, detected from its Content-Type", func(t *testing.T) {
		ts := httptest.NewServer(http.HandlerFunc(serveWithContentType("application/yaml", yamlPetStore)))
		defer ts.Close()

		want, err := YAMLDoc(ts.URL + "/spec")
		require.NoError(t, err)

		out, err := writeBytes(ts.URL+"/spec", WithContentNegotiation())
		require.NoError(t, err)
		assert.Equal(t, string(want), string(out))
	})

	t.Run("should apply the YAML options", func(t *testing.T) {
		repeated := WithFS(fstest.MapFS{"a.yaml": {Data: []byte("a: 1\na: 2\n")}})

		_, err := writeBytes("a.yaml", repeated)
		require.ErrorIs(t, err, yamlutils.ErrYAML)

		out, err := writeBytes("a.yaml", repeated, WithYAMLOptions(yamlutils.WithAllowDuplicateKeys()))
		require.NoError(t, err)
		assert.JSONEq(t, `{"a":1}`, string(out))
	})

	t.Run("should fail on a missing document", func(t *testing.T) {
		_, err := writeBytes(filepath.Join(t.TempDir(), "nowhere.yaml"))
		require.ErrorIs(t, err, ErrLoader)
	})

	t.Run("should return the error of the writer", func(t *testing.T) {
		for _, name := range []string{"petstore_fixture.json", "petstore_fixture.yaml"} {
			err := WriteJSON(failingWriter{}, filepath.Join("testdata", name))
			require.ErrorIs(t, err, errFullDisk)
			require.NotErrorIs(t, err, yamlutils.ErrYAML)
		}
	})
}

// TestYAMLRoot checks that every loader that converts YAML accepts the same documents.
func TestYAMLRoot(t *testing.T) {
	loaders := map[string]func(string, ...Option) ([]byte, error){
		"YAMLDoc":    func(p string, o ...Option) ([]byte, error) { return YAMLDoc(p, o...) },
		"JSONReader": readStream(JSONReader),
		"WriteJSON":  writeBytes,
	}

	for _, tc := range []struct {
		name, src, want string
	}{
		{name: "object", src: "a: 1\n", want: `{"a":1}`},
		{name: "array", src: "- a\n", want: `["a"]`},
		{name: "first of several documents", src: "a: 1\n---\nb: 2\n", want: `{"a":1}`},
		{name: "empty", src: ""},
		{name: "comments", src: "# nothing\n"},
		{name: "null", src: "null\n"},
		{name: "number", src: "42\n"},
		{name: "plain text", src: "404 page not found\n"},
		{name: "HTML", src: "<!DOCTYPE html>\n<html>\n<body>Log in</body>\n</html>\n"},
	} {
		for loaderName, load := range loaders {
			t.Run(loaderName+" with "+tc.name, func(t *testing.T) {
				got, err := load("doc.yaml", WithFS(fstest.MapFS{"doc.yaml": {Data: []byte(tc.src)}}))
				assert.Equal(t, tc.want, string(got))
				if tc.want == "" {
					require.ErrorIs(t, err, yamlutils.ErrYAML)

					return
				}
				require.NoError(t, err)
			})
		}
	}
}
