// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package yamlutils

import (
	"strings"
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

// These tests run the inputs of GHSA-p2c3-8rx7-9grg and GHSA-c493-jf4v-gxgj through BytesToJSON,
// which converts with go-openapi/go-yaml and not with the legacy walker.

func TestBytesToJSONErrorPath(t *testing.T) {
	const maxErrLen = 1024

	// go-yaml converts "!!binary AA==" to a string, so the leaf is .inf, which JSON cannot write.
	for _, depth := range []int{2000, 9990} {
		doc := []byte("a: " + strings.Repeat("[", depth) + ".inf" + strings.Repeat("]", depth) + "\n")

		_, err := BytesToJSON(doc)
		require.ErrorIs(t, err, ErrYAML)
		assert.Less(t, len(err.Error()), maxErrLen)
	}
}

func TestBytesToJSONAliasText(t *testing.T) {
	var b strings.Builder
	b.WriteString("big: &b \"")
	b.WriteString(strings.Repeat("x", 64<<10))
	b.WriteString("\"\nlist: [")
	for i := range 1000 {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString("*b")
	}
	b.WriteString("]\n")

	out, err := BytesToJSON([]byte(b.String()))
	require.ErrorIs(t, err, ErrYAML)
	assert.Empty(t, out)
}
