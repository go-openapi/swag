// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package legacy

import (
	"strings"
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
	yaml "go.yaml.in/yaml/v3"
)

// failingLeaf is a scalar the walker cannot convert, so the error unwinds through every level.
const failingLeaf = "!!binary AA=="

// nestedSequences builds "a: [[[...leaf...]]]" with depth flow sequences.
func nestedSequences(depth int, leaf string) []byte {
	return []byte("a: " + strings.Repeat("[", depth) + leaf + strings.Repeat("]", depth) + "\n")
}

// nestedMappings builds "a: {a: {a: ...leaf...}}" with depth flow mappings.
func nestedMappings(depth int, leaf string) []byte {
	return []byte("a: " + strings.Repeat("{a: ", depth) + leaf + strings.Repeat("}", depth) + "\n")
}

// largeScalarAliases builds a scalar of size bytes, anchored once and named count times.
func largeScalarAliases(size, count int) []byte {
	var b strings.Builder
	b.WriteString("big: &b \"")
	b.WriteString(strings.Repeat("x", size))
	b.WriteString("\"\nlist: [")
	for i := range count {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString("*b")
	}
	b.WriteString("]\n")

	return []byte(b.String())
}

// toNode parses doc into a yaml.Node, as a caller of the deprecated YAMLToJSON does.
func toNode(t *testing.T, doc []byte) *yaml.Node {
	t.Helper()

	var node yaml.Node
	require.NoError(t, yaml.Unmarshal(doc, &node))

	return &node
}

// GHSA-p2c3-8rx7-9grg: each level re-wrapped the error, so its size grew with the depth
// and the walk allocated O(depth²) bytes.
func TestErrorPathAmplification(t *testing.T) {
	const (
		depth     = 2000
		maxErrLen = 1024
	)

	t.Run("YAMLToJSON on nested sequences should return a short error", func(t *testing.T) {
		_, err := YAMLToJSON(toNode(t, nestedSequences(depth, failingLeaf)))
		require.ErrorIs(t, err, ErrYAML)
		assert.Less(t, len(err.Error()), maxErrLen)
		assert.Contains(t, err.Error(), `YAML tag "tag:yaml.org,2002:binary" is not supported`)
	})

	t.Run("YAMLToJSON at the maximum depth should return a short error", func(t *testing.T) {
		_, err := YAMLToJSON(toNode(t, nestedSequences(defaultMaxNestingDepth-10, failingLeaf)))
		require.ErrorIs(t, err, ErrYAML)
		assert.Less(t, len(err.Error()), maxErrLen)
	})

	t.Run("YAMLToJSON on nested mappings should return a short error", func(t *testing.T) {
		_, err := YAMLToJSON(toNode(t, nestedMappings(depth, failingLeaf)))
		require.ErrorIs(t, err, ErrYAML)
		assert.Less(t, len(err.Error()), maxErrLen)
	})

	t.Run("YAMLMapSlice on nested sequences should return a short error", func(t *testing.T) {
		var m YAMLMapSlice
		err := yaml.Unmarshal(nestedSequences(depth, failingLeaf), &m)
		require.ErrorIs(t, err, ErrYAML)
		assert.Less(t, len(err.Error()), maxErrLen)
	})

	t.Run("YAMLMapSlice on nested mappings should return a short error", func(t *testing.T) {
		var m YAMLMapSlice
		err := yaml.Unmarshal(nestedMappings(depth, failingLeaf), &m)
		require.ErrorIs(t, err, ErrYAML)
		assert.Less(t, len(err.Error()), maxErrLen)
	})

	t.Run("the same depth with a valid leaf should convert", func(t *testing.T) {
		_, err := YAMLToJSON(toNode(t, nestedSequences(depth, `"x"`)))
		require.NoError(t, err)
	})
}

// GHSA-c493-jf4v-gxgj: the alias guard counted nodes, so 1,000 aliases to one 64 KB scalar
// passed it and wrote 64 MB of JSON from 66 KB of YAML.
func TestAliasTextAmplification(t *testing.T) {
	const (
		size  = 64 << 10
		count = 1000
	)
	doc := largeScalarAliases(size, count)

	t.Run("YAMLToJSON should reject aliases that write far more text than the document holds", func(t *testing.T) {
		out, err := YAMLToJSON(toNode(t, doc))
		require.ErrorIs(t, err, errExcessiveAliasText)
		require.ErrorIs(t, err, ErrYAML)
		assert.Empty(t, out)
	})

	t.Run("YAMLMapSlice should reject aliases that write far more text than the document holds", func(t *testing.T) {
		var m YAMLMapSlice
		err := yaml.Unmarshal(doc, &m)
		require.ErrorIs(t, err, errExcessiveAliasText)
		require.ErrorIs(t, err, ErrYAML)
	})

	t.Run("a few aliases to a large scalar should convert", func(t *testing.T) {
		_, err := YAMLToJSON(toNode(t, largeScalarAliases(size, 10)))
		require.NoError(t, err)
	})

	t.Run("many aliases to a small scalar should convert", func(t *testing.T) {
		_, err := YAMLToJSON(toNode(t, largeScalarAliases(16, count)))
		require.NoError(t, err)
	})
}
