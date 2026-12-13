// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package conv

import (
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func TestConvertToNumber(t *testing.T) {
	type myString string
	type myBytes []byte

	t.Run("with native types", func(t *testing.T) {
		for _, tc := range []struct {
			input    string
			expected any
		}{
			{"0", uint64(0)},
			{"-0", uint64(0)},
			{"12", uint64(12)},
			{"+12", uint64(12)},
			{"007", uint64(7)},
			{"-12", int64(-12)},
			{"9223372036854775807", uint64(math.MaxInt64)},
			{"9223372036854775808", uint64(math.MaxInt64 + 1)},
			{"18446744073709551615", uint64(math.MaxUint64)},
			{"+18446744073709551615", uint64(math.MaxUint64)},
			{"-9223372036854775808", int64(math.MinInt64)},
			{"1.0", float64(1)},
			{"-1.5", -1.5},
			{".5", 0.5},
			{"5.", float64(5)},
			{"1e3", float64(1000)},
			{"1E+3", float64(1000)},
			{"0.0", float64(0)},
			{"0e999999999999", float64(0)},
			{"12345678901.25", 12345678901.25},
			{"9007199254740993.0", float64(9007199254740992)},
			{"1.7976931348623157e308", math.MaxFloat64},
			{"5e-324", math.SmallestNonzeroFloat64},
		} {
			t.Run(tc.input, func(t *testing.T) {
				n, err := ConvertToNumber(tc.input)
				require.NoError(t, err)
				assert.Equal(t, tc.expected, n)

				n, err = ConvertToNumber([]byte(tc.input))
				require.NoError(t, err)
				assert.Equal(t, tc.expected, n)

				n, err = ConvertToNumber(myString(tc.input))
				require.NoError(t, err)
				assert.Equal(t, tc.expected, n)

				n, err = ConvertToNumber(myBytes(tc.input))
				require.NoError(t, err)
				assert.Equal(t, tc.expected, n)
			})
		}
	})

	t.Run("should keep the sign of a float zero", func(t *testing.T) {
		n, err := ConvertToNumber("-0.0")
		require.NoError(t, err)
		f, ok := n.(float64)
		require.TrueT(t, ok)
		assert.TrueT(t, f == 0 && math.Signbit(f))
	})

	t.Run("with big integers", func(t *testing.T) {
		for _, input := range []string{
			"18446744073709551616",
			"-9223372036854775809",
			"-18446744073709551615",
			"1" + strings.Repeat("0", 2000),
		} {
			n, err := ConvertToNumber(input)
			require.NoError(t, err)
			b, ok := n.(*big.Int)
			require.TrueT(t, ok, "got %T for %s", n, input)
			assert.EqualT(t, input, b.String())
		}
	})

	t.Run("with big floats", func(t *testing.T) {
		for _, input := range []string{
			"1e+309", "-1e+309", "1.25e+400", "1e+1000", "1e-400", "-1.5e-1000",
			"1.2345678901234567890123456789012345678901234567890123456789e+500",
		} {
			n, err := ConvertToNumber(input)
			require.NoError(t, err)
			b, ok := n.(*big.Float)
			require.TrueT(t, ok, "got %T for %s", n, input)

			_, after, _ := strings.Cut(strings.TrimPrefix(input, "-"), ".")
			digits, _, _ := strings.Cut(after, "e")
			assert.EqualT(t, input, b.Text('e', len(digits)))
		}
	})

	t.Run("should keep all the digits of big floats", func(t *testing.T) {
		input := strings.Repeat("9", 1000) + ".5"
		n, err := ConvertToNumber(input)
		require.NoError(t, err)
		b, ok := n.(*big.Float)
		require.TrueT(t, ok)
		assert.EqualT(t, input, b.Text('f', 1))
	})

	t.Run("should not limit the exponent of big floats", func(t *testing.T) {
		for _, input := range []string{"1e10000000", "-1e-10000000", "1e646456992"} {
			n, err := ConvertToNumber(input)
			require.NoError(t, err)
			_, ok := n.(*big.Float)
			require.TrueT(t, ok)
		}
	})

	t.Run("with errors", func(t *testing.T) {
		for expected, inputs := range map[error][]string{
			strconv.ErrSyntax: {
				"", " ", "+", "-", ".", "e", "e5", "1e", "1e+", "--1", "1-2", "1.2.3", "1e2.5", "1e2e3",
				" 1", "1 ", "1_000", "1,5", "0x10", "0x1p4", "0b1", "NaN", "nan", "Inf", "-inf", "infinity", "abc", "١",
			},
			strconv.ErrRange: {
				"1e1000000000", "-1e1000000000", "1e-1000000000",
				"1e99999999999999999999", "-1e-99999999999999999999",
			},
		} {
			for _, input := range inputs {
				t.Run(fmt.Sprintf("%v/%q", expected, input), func(t *testing.T) {
					n, err := ConvertToNumber(input)
					require.ErrorIs(t, err, expected)
					assert.Nil(t, n)

					var numError *strconv.NumError
					require.ErrorAs(t, err, &numError)
					assert.EqualT(t, input, numError.Num)
				})
			}
		}
	})
}

func FuzzConvertToNumber(f *testing.F) {
	for _, seed := range []string{
		"", "0", "-0", "+1", "1.5", "1e3", "18446744073709551616", "1e309", "1e-400", "1e-9999999999", "0e10000000000000000000", "0x1p4", "NaN", "--1",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input string) {
		n, err := ConvertToNumber(input)
		if err != nil {
			require.Nil(t, n)

			return
		}

		const precision = 1024
		exact, ok := new(big.Float).SetPrec(precision).SetString(input)
		if !ok {
			// big.Float rejects an exponent beyond int64, even for zero
			require.Zero(t, n)

			return
		}

		switch v := n.(type) {
		case uint64:
			require.EqualT(t, 0, exact.Cmp(new(big.Float).SetUint64(v)))
		case int64:
			require.TrueT(t, v < 0)
			require.EqualT(t, 0, exact.Cmp(new(big.Float).SetInt64(v)))
		case *big.Int:
			require.FalseT(t, v.IsInt64() || v.IsUint64())
		case float64:
			require.FalseT(t, math.IsInf(v, 0) || math.IsNaN(v))
			require.EqualT(t, exact.Sign(), new(big.Float).SetFloat64(v).Sign())
		case *big.Float:
			rounded, _ := v.Float64()
			require.TrueT(t, rounded == 0 || math.IsInf(rounded, 0))
		default:
			t.Fatalf("unexpected type %T", n)
		}
	})
}
