// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package json

import (
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func TestMapSliceNumbers(t *testing.T) {
	for _, tc := range []struct {
		literal  string
		expected any
		output   string
	}{
		{"0", int64(0), "0"},
		{"-12", int64(-12), "-12"},
		{"1.0", int64(1), "1"},
		{"1e3", int64(1000), "1000"},
		{"0.1", 0.1, "0.1"},
		{"1e-10", 1e-10, "1e-10"},
		// large numbers with decimals
		{"250000001.25", 250000001.25, "250000001.25"},
		{"-250000001.25", -250000001.25, "-250000001.25"},
		{"12345678901.25", 12345678901.25, "12345678901.25"},
		{"12345678901.9999", 12345678901.9999, "12345678901.9999"},
		{"146704961490.90222", 146704961490.90222, "146704961490.90222"},
		// integers above 2^53
		{"9007199254740991", int64(9007199254740991), "9007199254740991"},
		{"9007199254740993", int64(9007199254740993), "9007199254740993"},
		{"9223372036854775807", int64(9223372036854775807), "9223372036854775807"},
		{"-9223372036854775808", int64(-9223372036854775808), "-9223372036854775808"},
		{"9007199254740994.0", float64(9007199254740994), "9007199254740994"},
		// above int64
		{"18446744073709551616", float64(18446744073709551616), "18446744073709552000"},
		{"1e300", 1e300, "1e+300"},
	} {
		t.Run(tc.literal, func(t *testing.T) {
			var m MapSlice
			require.NoError(t, m.UnmarshalJSON([]byte(`{"a":`+tc.literal+`,"b":[`+tc.literal+`]}`)))
			require.Len(t, m, 2)
			assert.Equal(t, tc.expected, m[0].Value)
			assert.Equal(t, []any{tc.expected}, m[1].Value)

			out, err := m.MarshalJSON()
			require.NoError(t, err)
			assert.EqualT(t, `{"a":`+tc.output+`,"b":[`+tc.output+`]}`, string(out))
		})
	}

	t.Run("should reject a number that overflows float64", func(t *testing.T) {
		var m MapSlice
		require.Error(t, m.UnmarshalJSON([]byte(`{"a":1e999}`)))
	})
}
