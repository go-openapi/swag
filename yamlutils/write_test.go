// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package yamlutils

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"

	yamlerrors "github.com/go-openapi/go-yaml/errors"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

var errBroken = errors.New("broken pipe")

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errBroken }

func TestWriteToJSON(t *testing.T) {
	for tc := range convertCases() {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			err := WriteToJSON(&out, strings.NewReader(tc.src), tc.opts...)

			if strings.Contains(tc.src, "\n---\n") {
				// BytesToJSON reads the second document, and accepts it when it is valid
				require.ErrorIs(t, err, ErrYAML)
				require.ErrorIs(t, err, yamlerrors.ErrMultipleDocuments)
				assert.Equal(t, `{"a":1}`, out.String())

				return
			}
			if tc.want == "" {
				require.ErrorIs(t, err, ErrYAML)

				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.want, out.String())
		})
	}

	t.Run("should not quote the document in an error", func(t *testing.T) {
		err := WriteToJSON(io.Discard, strings.NewReader("password: s3cr3t\nb: 1\nb: 2\n"))
		require.ErrorIs(t, err, yamlerrors.ErrDuplicateKey)
		assert.Contains(t, err.Error(), "[3:1]")
		assert.NotContains(t, err.Error(), "s3cr3t")
	})

	t.Run("should return the errors of the reader and the writer as they are", func(t *testing.T) {
		broken := io.MultiReader(strings.NewReader("a: 1\n"), iotest.ErrReader(errBroken))
		for _, err := range []error{
			WriteToJSON(io.Discard, broken),
			WriteToJSON(failingWriter{}, strings.NewReader("a: 1\n")),
		} {
			require.ErrorIs(t, err, errBroken)
			require.NotErrorIs(t, err, ErrYAML)
		}
	})
}
