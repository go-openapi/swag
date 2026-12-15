// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package fixtures

import (
	"testing"

	"github.com/go-openapi/testify/v2/require"
)

func TestHarness(t *testing.T) {
	h := NewHarness(t)

	h.Init()

	f1, ok := h.Get("with JSON object")
	require.TrueT(t, ok)
	require.NotNil(t, f1)

	f2 := h.ShouldGet("with JSON object inside")
	require.NotNil(t, f2)

	count := 0
	for name, test := range h.AllTests() {
		count++
		require.NotEmpty(t, name)
		require.NotEmptyf(t, test.JSONPayload, "JSON payload empty for %s", name)
		require.NotEmptyf(t, test.YAMLPayload, "YAML payload empty for %s", name)
		require.NotEmptyf(t, test.JSONBytes(), "JSON bytes payload empty for %s", name)
		require.EqualT(t, test.Error, test.ExpectError())
		if !test.ExpectError() {
			require.NotEmptyf(t, test.YAMLBytes(), "YAML bytes payload empty for %s", name)
		}
	}
	require.NotZero(t, count)

	countWithoutError := 0
	for name, test := range h.AllTests(WithoutError(true)) {
		require.FalseTf(t, test.ExpectError(), "test %s did not expect an error", name)
		countWithoutError++
	}
	require.NotZero(t, countWithoutError)

	countWithError := 0
	for name, test := range h.AllTests(WithError(true)) {
		require.TrueTf(t, test.ExpectError(), "test %s expected an error", name)
		countWithError++
	}
	require.NotZero(t, countWithError)
	require.EqualT(t, count, countWithoutError+countWithError)
}

func TestLoadFixture(t *testing.T) {
	require.NotPanics(t, func() {
		MustLoadFixture(EmbeddedFixtures, "ordered_fixtures.yaml")
	})
}
