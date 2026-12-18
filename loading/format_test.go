// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package loading

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func serveWithContentType(contentType string, body []byte) func(http.ResponseWriter, *http.Request) {
	return func(rw http.ResponseWriter, _ *http.Request) {
		if contentType != "" {
			rw.Header().Set("Content-Type", contentType)
		}
		rw.WriteHeader(http.StatusOK)
		_, _ = rw.Write(body)
	}
}

func TestFormat(t *testing.T) {
	assert.Equal(t, "json", FormatJSON.String())
	assert.Equal(t, "yaml", FormatYAML.String())
	assert.Equal(t, "unknown", FormatUnknown.String())
}

func TestFormatFromContentType(t *testing.T) {
	for contentType, want := range map[string]Format{
		"":                                 FormatUnknown,
		"application/json":                 FormatJSON,
		"application/json; charset=utf-8":  FormatJSON,
		"Application/JSON":                 FormatJSON,
		"text/json":                        FormatJSON,
		"application/openapi+json":         FormatJSON,
		"application/vnd.oai.openapi+json": FormatJSON,
		"application/vnd.oai.openapi+json;version=3.0": FormatJSON,
		"application/yaml":            FormatYAML,
		"application/x-yaml":          FormatYAML,
		"text/yaml; charset=utf-8":    FormatYAML,
		"text/x-yaml":                 FormatYAML,
		"application/vnd.oai.openapi": FormatYAML,
		"application/openapi+yaml":    FormatYAML,
		"text/plain; charset=utf-8":   FormatUnknown,
		"application/octet-stream":    FormatUnknown,
		"not a ; media type":          FormatUnknown,
	} {
		t.Run(contentType, func(t *testing.T) {
			assert.Equal(t, want, FormatFromContentType(contentType))
		})
	}
}

func TestFormatFromPath(t *testing.T) {
	for pth, want := range map[string]Format{
		"spec.json":                             FormatJSON,
		"dir/spec.yml":                          FormatYAML,
		"spec.yaml":                             FormatYAML,
		"spec":                                  FormatUnknown,
		"spec.txt":                              FormatUnknown,
		"https://example.com/spec.yaml":         FormatYAML,
		"https://example.com/spec.yaml?raw=1":   FormatYAML,
		"http://example.com/spec.json#/info":    FormatJSON,
		"https://example.com/spec?format=.yaml": FormatUnknown,
	} {
		t.Run(pth, func(t *testing.T) {
			assert.Equal(t, want, FormatFromPath(pth))
		})
	}
}

func TestContentNegotiation(t *testing.T) {
	t.Run("should send the Accept header", func(t *testing.T) {
		var accept string
		ts := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			accept = r.Header.Get("Accept")
			rw.WriteHeader(http.StatusOK)
			_, _ = rw.Write([]byte(`{}`))
		}))
		defer ts.Close()

		_, err := JSONDoc(ts.URL)
		require.NoError(t, err)
		assert.Empty(t, accept, "no Accept header without negotiation")

		_, err = JSONDoc(ts.URL, WithContentNegotiation())
		require.NoError(t, err)
		assert.Equal(t, AcceptHeader, accept)

		_, err = JSONDoc(ts.URL, WithContentNegotiation(), WithCustomHeaders(map[string]string{"Accept": "application/json"}))
		require.NoError(t, err)
		assert.Equal(t, "application/json", accept, "a custom Accept header takes precedence")
	})

	type testCase struct {
		title       string
		contentType string
		path        string
		body        []byte
		negotiate   bool
		wantYAML    bool // the returned document is the YAML text, unconverted
	}

	for _, tc := range []testCase{
		{title: "YAML by Content-Type, no extension", contentType: "application/yaml", path: "/spec", body: yamlPetStore, negotiate: true},
		{title: "YAML by Content-Type wins over a .json extension", contentType: "text/yaml", path: "/spec.json", body: yamlPetStore, negotiate: true},
		{title: "JSON by Content-Type wins over a .yaml extension", contentType: "application/json", path: "/spec.yaml", body: jsonPetStore, negotiate: true},
		{title: "YAML by extension, generic Content-Type", contentType: "text/plain", path: "/spec.yaml", body: yamlPetStore, negotiate: true},
		{title: "YAML by extension with a query, no Content-Type", path: "/spec.yml?raw=true", body: yamlPetStore, negotiate: true},
		{title: "JSON when unknown", contentType: "text/plain", path: "/spec", body: jsonPetStore, negotiate: true},
		{title: "no negotiation: returned as stored", contentType: "application/yaml", path: "/spec", body: yamlPetStore, wantYAML: true},
	} {
		t.Run("JSONDoc: "+tc.title, func(t *testing.T) {
			ts := httptest.NewServer(http.HandlerFunc(serveWithContentType(tc.contentType, tc.body)))
			defer ts.Close()

			var opts []Option
			if tc.negotiate {
				opts = append(opts, WithContentNegotiation())
			}

			doc, err := JSONDoc(ts.URL+tc.path, opts...)
			require.NoError(t, err)

			if tc.wantYAML {
				assert.Equal(t, tc.body, []byte(doc))

				return
			}

			var spec map[string]any
			require.NoError(t, json.Unmarshal(doc, &spec))
			assert.Equal(t, "2.0", spec["swagger"])
		})
	}

	t.Run("YAMLDoc should not convert a JSON document", func(t *testing.T) {
		ts := httptest.NewServer(http.HandlerFunc(serveWithContentType("application/json", jsonPetStore)))
		defer ts.Close()

		doc, err := YAMLDoc(ts.URL+"/spec.yaml", WithContentNegotiation())
		require.NoError(t, err)
		assert.Equal(t, jsonPetStore, []byte(doc))
	})

	t.Run("YAMLDoc should convert a document of unknown format", func(t *testing.T) {
		ts := httptest.NewServer(http.HandlerFunc(serveWithContentType("text/plain", yamlPetStore)))
		defer ts.Close()

		doc, err := YAMLDoc(ts.URL+"/spec", WithContentNegotiation())
		require.NoError(t, err)

		var spec map[string]any
		require.NoError(t, json.Unmarshal(doc, &spec))
		assert.Equal(t, "2.0", spec["swagger"])
	})

	t.Run("a YAML/JSON chain should load YAML served without extension", func(t *testing.T) {
		ts := httptest.NewServer(http.HandlerFunc(serveWithContentType("application/yaml", yamlPetStore)))
		defer ts.Close()

		chain := LoaderChain(
			NewDocLoaderWithMatch(YAMLDoc, YAMLMatcher),
			NewDocLoaderWithMatch(JSONDoc, nil),
		)

		doc, err := chain(ts.URL+"/spec", WithContentNegotiation())
		require.NoError(t, err)
		require.True(t, json.Valid(doc))
	})
}
