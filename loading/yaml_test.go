// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package loading

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/go-openapi/swag/yamlutils"
	_ "github.com/go-openapi/testify/enable/go-yaml/v2" // enable YAMLEq in testify
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func TestYAMLMatcher(t *testing.T) {
	t.Run("should recognize a yaml file", func(t *testing.T) {
		assert.TrueT(t, YAMLMatcher("local.yml"))
		assert.TrueT(t, YAMLMatcher("local.yaml"))
		assert.FalseT(t, YAMLMatcher("local.json"))
	})
}

func TestYAMLDoc(t *testing.T) {
	t.Run("should retrieve pet store API as YAML", func(t *testing.T) {
		serv := httptest.NewServer(http.HandlerFunc(serveYAMLPetStore))
		defer serv.Close()

		s, err := YAMLDoc(serv.URL)
		require.NoError(t, err)
		require.NotNil(t, s)
	})

	t.Run("should pass YAML options", func(t *testing.T) {
		filesystem := WithFS(fstest.MapFS{"spec.yaml": {Data: []byte("a: yes\na: no\n")}})
		lenient := WithYAMLOptions(yamlutils.WithAllowDuplicateKeys())

		doc, err := YAMLDoc("spec.yaml", filesystem, lenient)
		require.NoError(t, err)
		assert.JSONEq(t, `{"a":"yes"}`, string(doc))

		// the options of two calls add up
		doc, err = YAMLDoc("spec.yaml", filesystem, lenient, WithYAMLOptions(yamlutils.WithYAML11()))
		require.NoError(t, err)
		assert.JSONEq(t, `{"a":true}`, string(doc))

		for _, load := range []func(string, ...Option) error{
			func(path string, opts ...Option) error { _, err := YAMLDoc(path, opts...); return err },
			func(path string, opts ...Option) error { _, err := YAMLData(path, opts...); return err },
		} {
			require.NoError(t, load("spec.yaml", filesystem, lenient))
			require.ErrorIs(t, load("spec.yaml", filesystem), yamlutils.ErrYAML)
		}
	})

	t.Run("should load a document for YAMLToJSON", func(t *testing.T) {
		data, err := YAMLData("spec.yaml", WithFS(fstest.MapFS{"spec.yaml": {Data: []byte("a: 1\n")}}))
		require.NoError(t, err)

		doc, err := yamlutils.YAMLToJSON(data) //nolint:staticcheck // checks that the two deprecated functions still work together
		require.NoError(t, err)
		assert.JSONEq(t, `{"a":1}`, string(doc))
	})

	t.Run("should not retrieve any doc", func(t *testing.T) {
		ts := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, _ *http.Request) {
			rw.WriteHeader(http.StatusNotFound)
			_, _ = rw.Write([]byte("\n"))
		}))
		defer ts.Close()

		_, err := YAMLDoc(ts.URL)
		require.Error(t, err)
	})
}
