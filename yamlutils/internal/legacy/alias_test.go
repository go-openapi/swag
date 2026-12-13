// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package legacy

import (
	"fmt"
	"strings"
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
	yaml "go.yaml.in/yaml/v3"
)

// aliasBomb builds a "billion laughs" YAML document: each anchor references the previous
// one `fan` times, so the expanded size grows like fan^levels while the text stays tiny.
func aliasBomb(levels, fan int) []byte {
	var b strings.Builder
	b.WriteString("a0: &a0 \"lol\"\n")
	for i := 1; i <= levels; i++ {
		fmt.Fprintf(&b, "a%d: &a%d [", i, i)
		for j := range fan {
			if j > 0 {
				b.WriteByte(',')
			}
			fmt.Fprintf(&b, "*a%d", i-1)
		}
		b.WriteString("]\n")
	}
	return []byte(b.String())
}

func TestAliasExpansion(t *testing.T) {
	t.Run("YAMLMapSlice should reject an alias bomb and a cycle", func(t *testing.T) {
		var bomb, cycle YAMLMapSlice

		err := yaml.Unmarshal(aliasBomb(20, 2), &bomb)
		require.ErrorIs(t, err, errExcessiveAliasing)

		err = yaml.Unmarshal([]byte("a: &a\n  b: *a\n"), &cycle)
		require.ErrorIs(t, err, ErrYAML)
		assert.Contains(t, err.Error(), "contains itself")
	})
}
