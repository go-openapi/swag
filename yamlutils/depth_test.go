// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package yamlutils

import (
	"strings"
	"testing"

	"github.com/go-openapi/testify/v2/require"
)

func TestMaxNestingDepth(t *testing.T) {
	t.Run("BytesToYAMLDoc on deeply nested YAML should error, not crash", func(t *testing.T) {
		const depth = 10005 // the parser accepts 10000 levels
		data := []byte("a: " + strings.Repeat("[", depth) + strings.Repeat("]", depth))

		_, err := BytesToYAMLDoc(data)
		require.Error(t, err)
	})

	t.Run("moderately nested document should round-trip cleanly", func(t *testing.T) {
		const depth = 200
		data := []byte("a: " + strings.Repeat("[", depth) + strings.Repeat("]", depth))

		doc, err := BytesToYAMLDoc(data)
		require.NoError(t, err)

		_, err = YAMLToJSON(doc)
		require.NoError(t, err)
	})
}
