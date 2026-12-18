// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package loading

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
	"time"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func readAllAndClose(t *testing.T, rdr io.ReadCloser) []byte {
	t.Helper()

	data, err := io.ReadAll(rdr)
	require.NoError(t, err)
	require.NoError(t, rdr.Close())

	return data
}

func TestReaderFromFileOrHTTP(t *testing.T) {
	t.Run("should stream a local file", func(t *testing.T) {
		rdr, err := ReaderFromFileOrHTTP(filepath.Join("testdata", "petstore_fixture.json"))
		require.NoError(t, err)

		assert.Equal(t, jsonPetStore, readAllAndClose(t, rdr))
	})

	t.Run("should stream a file URI", func(t *testing.T) {
		abs, err := filepath.Abs(filepath.Join("testdata", "petstore_fixture.json"))
		require.NoError(t, err)

		rdr, err := ReaderFromFileOrHTTP("file://" + filepath.ToSlash(abs))
		require.NoError(t, err)

		assert.Equal(t, jsonPetStore, readAllAndClose(t, rdr))
	})

	t.Run("should decode a stream", func(t *testing.T) {
		rdr, err := ReaderFromFileOrHTTP(filepath.Join("testdata", "petstore_fixture.json"))
		require.NoError(t, err)
		defer func() { _ = rdr.Close() }()

		var doc map[string]any
		require.NoError(t, json.NewDecoder(rdr).Decode(&doc))
		assert.Equal(t, "2.0", doc["swagger"])
	})

	t.Run("should stream from an embedded file system", func(t *testing.T) {
		rdr, err := ReaderFromFileOrHTTP("./testdata/petstore_fixture.yaml", WithFS(embeddedFixtures))
		require.NoError(t, err)

		assert.Equal(t, yamlPetStore, readAllAndClose(t, rdr))
	})

	t.Run("should stream from a file system", func(t *testing.T) {
		fsys := fstest.MapFS{"spec.json": &fstest.MapFile{Data: []byte(`{}`)}}
		rdr, err := ReaderFromFileOrHTTP("spec.json", WithFS(fsys))
		require.NoError(t, err)

		assert.Equal(t, []byte(`{}`), readAllAndClose(t, rdr))
	})

	t.Run("should fail at once on a missing file", func(t *testing.T) {
		rdr, err := ReaderFromFileOrHTTP(filepath.Join(t.TempDir(), "nowhere.json"))
		require.ErrorIs(t, err, os.ErrNotExist)
		assert.Nil(t, rdr)
	})

	t.Run("with WithRoot", func(t *testing.T) {
		root := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(root, "in.json"), []byte(`{"in":true}`), 0o600))
		require.NoError(t, os.WriteFile(filepath.Join(filepath.Dir(root), "out.json"), []byte(`{}`), 0o600))

		t.Run("should stream a file in the root, after the root is closed", func(t *testing.T) {
			rdr, err := ReaderFromFileOrHTTP("in.json", WithRoot(root))
			require.NoError(t, err)

			assert.JSONEq(t, `{"in":true}`, string(readAllAndClose(t, rdr)))
		})

		t.Run("should stream an absolute path in the root", func(t *testing.T) {
			rdr, err := ReaderFromFileOrHTTP(filepath.Join(root, "in.json"), WithRoot(root))
			require.NoError(t, err)

			assert.JSONEq(t, `{"in":true}`, string(readAllAndClose(t, rdr)))
		})

		t.Run("should reject a path escaping the root", func(t *testing.T) {
			_, err := ReaderFromFileOrHTTP("../out.json", WithRoot(root))
			require.Error(t, err)
		})
	})

	t.Run("should stream a remote document", func(t *testing.T) {
		ts := httptest.NewServer(http.HandlerFunc(serveJSONPetStore))
		defer ts.Close()

		rdr, err := ReaderFromFileOrHTTP(ts.URL)
		require.NoError(t, err)

		assert.Equal(t, jsonPetStore, readAllAndClose(t, rdr))
	})

	t.Run("should fail at once on a remote error status", func(t *testing.T) {
		ts := httptest.NewServer(http.HandlerFunc(serveKO))
		defer ts.Close()

		_, err := ReaderFromFileOrHTTP(ts.URL)
		require.ErrorIs(t, err, ErrLoader)
	})

	t.Run("should read the body after the response headers, within the timeout", func(t *testing.T) {
		// the body comes later than the headers: the timeout context must stay alive
		// until the reader is closed
		ts := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, _ *http.Request) {
			rw.WriteHeader(http.StatusOK)
			rw.(http.Flusher).Flush()
			time.Sleep(50 * time.Millisecond)
			_, _ = rw.Write(jsonPetStore)
		}))
		defer ts.Close()

		rdr, err := ReaderFromFileOrHTTP(ts.URL, WithTimeout(5*time.Second))
		require.NoError(t, err)

		assert.Equal(t, jsonPetStore, readAllAndClose(t, rdr))
	})

	t.Run("the timeout should cover reading the body", func(t *testing.T) {
		release := make(chan struct{})
		ts := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, _ *http.Request) {
			rw.WriteHeader(http.StatusOK)
			rw.(http.Flusher).Flush()
			<-release
		}))
		defer ts.Close()
		defer close(release)

		rdr, err := ReaderFromFileOrHTTP(ts.URL, WithTimeout(50*time.Millisecond))
		require.NoError(t, err)
		defer func() { _ = rdr.Close() }()

		_, err = io.ReadAll(rdr)
		require.Error(t, err)
	})
}

func TestJSONReader(t *testing.T) {
	t.Run("should stream a JSON document", func(t *testing.T) {
		rdr, err := JSONReader(filepath.Join("testdata", "petstore_fixture.json"))
		require.NoError(t, err)

		assert.Equal(t, jsonPetStore, readAllAndClose(t, rdr))
	})

	t.Run("should convert a YAML document to JSON", func(t *testing.T) {
		rdr, err := JSONReader(filepath.Join("testdata", "petstore_fixture.yaml"))
		require.NoError(t, err)

		var doc map[string]any
		require.NoError(t, json.Unmarshal(readAllAndClose(t, rdr), &doc))
		assert.Equal(t, "2.0", doc["swagger"])
	})

	t.Run("should convert a remote YAML document, detected from its Content-Type", func(t *testing.T) {
		ts := httptest.NewServer(http.HandlerFunc(serveWithContentType("application/yaml", yamlPetStore)))
		defer ts.Close()

		rdr, err := JSONReader(ts.URL+"/spec", WithContentNegotiation())
		require.NoError(t, err)

		var doc map[string]any
		require.NoError(t, json.Unmarshal(readAllAndClose(t, rdr), &doc))
		assert.Equal(t, "2.0", doc["swagger"])
	})

	t.Run("should fail on a missing document", func(t *testing.T) {
		_, err := JSONReader(filepath.Join(t.TempDir(), "nowhere.yaml"))
		require.ErrorIs(t, err, ErrLoader)
	})

	t.Run("should fail on an invalid YAML document", func(t *testing.T) {
		pth := filepath.Join(t.TempDir(), "bad.yaml")
		require.NoError(t, os.WriteFile(pth, []byte("a: [\n"), 0o600))

		_, err := JSONReader(pth)
		require.Error(t, err)
	})
}
