// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package loading

import (
	"bytes"
	"compress/gzip"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"testing/iotest"

	"github.com/go-openapi/swag/yamlutils"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

// readFileOnly is a file system that supports ReadFile, but not Open.
type readFileOnly []byte

func (readFileOnly) Open(string) (fs.File, error)      { return nil, fs.ErrNotExist }
func (f readFileOnly) ReadFile(string) ([]byte, error) { return f, nil }

// plainFS hides the ReadFile method of a file system.
type plainFS struct{ fs.FS }

func readStream(open func(string, ...Option) (io.ReadCloser, error)) func(string, ...Option) ([]byte, error) {
	return func(pth string, opts ...Option) ([]byte, error) {
		rdr, err := open(pth, opts...)
		if err != nil {
			return nil, err
		}
		defer func() { _ = rdr.Close() }()

		return io.ReadAll(rdr)
	}
}

func writeBytes(pth string, opts ...Option) ([]byte, error) {
	var out bytes.Buffer
	err := WriteJSON(&out, pth, opts...)

	return out.Bytes(), err
}

func TestWithMaxBytes(t *testing.T) {
	const name = "doc.json"
	doc := []byte(`{"swagger":"2.0"}`)
	size := int64(len(doc))

	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, name), doc, 0o600))

	ts := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, _ *http.Request) {
		_, _ = rw.Write(doc)
	}))
	defer ts.Close()

	loaders := map[string]func(string, ...Option) ([]byte, error){
		"LoadFromFileOrHTTP":   LoadFromFileOrHTTP,
		"JSONDoc":              func(p string, o ...Option) ([]byte, error) { return JSONDoc(p, o...) },
		"YAMLDoc":              func(p string, o ...Option) ([]byte, error) { return YAMLDoc(p, o...) },
		"ReaderFromFileOrHTTP": readStream(ReaderFromFileOrHTTP),
		"JSONReader":           readStream(JSONReader),
		"WriteJSON":            writeBytes,
	}

	sources := map[string]struct {
		path      string
		opts      []Option
		wholeOnly bool // the source can't be streamed
	}{
		"remote":        {path: ts.URL + "/" + name},
		"local":         {path: filepath.Join(dir, name)},
		"WithRoot":      {path: name, opts: []Option{WithRoot(dir)}},
		"DirFS":         {path: name, opts: []Option{WithFS(os.DirFS(dir))}},
		"plain FS":      {path: name, opts: []Option{WithFS(plainFS{fstest.MapFS{name: {Data: doc}}})}},
		"ReadFile only": {path: name, opts: []Option{WithFS(readFileOnly(doc))}, wholeOnly: true},
	}

	for sourceName, source := range sources {
		for loaderName, load := range loaders {
			if source.wholeOnly && (strings.Contains(loaderName, "Reader") || loaderName == "WriteJSON") {
				continue
			}

			t.Run(loaderName+" from "+sourceName, func(t *testing.T) {
				with := func(n int64) []Option { return append([]Option{WithMaxBytes(n)}, source.opts...) }

				for _, limit := range []int64{size, size + 1, 0, -1} {
					data, err := load(source.path, with(limit)...)
					require.NoError(t, err)
					assert.JSONEq(t, string(doc), string(data))
				}

				_, err := load(source.path, with(size-1)...)
				require.ErrorIs(t, err, ErrTooLarge)
				require.ErrorIs(t, err, ErrLoader)
				assert.Contains(t, err.Error(), "WithMaxBytes")
			})
		}
	}

	t.Run("should limit an embedded file", func(t *testing.T) {
		_, err := LoadFromFileOrHTTP("testdata/petstore_fixture.json", WithFS(embeddedFixtures), WithMaxBytes(10))
		require.ErrorIs(t, err, ErrTooLarge)
	})

	t.Run("should limit a remote YAML document converted by JSONReader", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(serveYAMLPetStore))
		defer srv.Close()

		_, err := JSONReader(srv.URL+"/doc.yaml", WithMaxBytes(10))
		require.ErrorIs(t, err, ErrTooLarge)

		_, err = writeBytes(srv.URL+"/doc.yaml", WithMaxBytes(10))
		require.ErrorIs(t, err, ErrTooLarge)
		require.NotErrorIs(t, err, yamlutils.ErrYAML)
	})
}

func TestMaxBytesDefault(t *testing.T) {
	assert.Equal(t, int64(64<<20), optionsWithDefaults(nil).maxBytes)

	t.Run("should reject a larger file without reading it", func(t *testing.T) {
		// a sparse file: it takes no space on most file systems
		pth := filepath.Join(t.TempDir(), "large.json")
		file, err := os.Create(pth)
		require.NoError(t, err)
		require.NoError(t, file.Truncate(defaultMaxBytes+1))
		require.NoError(t, file.Close())

		_, err = LoadFromFileOrHTTP(pth)
		require.ErrorIs(t, err, ErrTooLarge)
	})
}

func TestMaxBytesGzip(t *testing.T) {
	const (
		decoded = 8 << 20
		limit   = 1 << 20
	)

	var body bytes.Buffer
	w := gzip.NewWriter(&body)
	_, err := w.Write(bytes.Repeat([]byte(" "), decoded))
	require.NoError(t, err)
	require.NoError(t, w.Close())
	require.Less(t, body.Len(), limit) // the compressed body is under the limit

	ts := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, _ *http.Request) {
		rw.Header().Set("Content-Encoding", "gzip")
		_, _ = rw.Write(body.Bytes())
	}))
	defer ts.Close()

	data, err := LoadFromFileOrHTTP(ts.URL, WithMaxBytes(limit))
	require.ErrorIs(t, err, ErrTooLarge)
	assert.LessOrEqual(t, len(data), limit)

	data, err = LoadFromFileOrHTTP(ts.URL)
	require.NoError(t, err)
	assert.Len(t, data, decoded)
}

func TestLimitedReader(t *testing.T) {
	newReader := func(r io.Reader, limit int64) io.Reader {
		return options{maxBytes: limit}.limitReader(io.NopCloser(r))
	}

	t.Run("should comply with io.Reader at the limit", func(t *testing.T) {
		require.NoError(t, iotest.TestReader(newReader(strings.NewReader("12345"), 5), []byte("12345")))
	})

	t.Run("should keep failing past the limit", func(t *testing.T) {
		rdr := newReader(iotest.OneByteReader(strings.NewReader("123456")), 5)
		data, err := io.ReadAll(rdr)
		require.ErrorIs(t, err, ErrTooLarge)
		assert.Equal(t, "12345", string(data))

		n, err := rdr.Read(make([]byte, 10))
		require.ErrorIs(t, err, ErrTooLarge)
		assert.Zero(t, n)
	})

	t.Run("should return the errors of the source", func(t *testing.T) {
		errSource := io.ErrUnexpectedEOF
		_, err := io.ReadAll(newReader(iotest.ErrReader(errSource), 5))
		require.ErrorIs(t, err, errSource)
	})
}
