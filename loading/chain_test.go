// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package loading

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/go-openapi/swag/yamlutils"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

// errBoom is a static error used by loader tests to assert error propagation.
var errBoom = errors.New("boom")

func okLoader(tag string, sink *string) DocLoader {
	return func(_ string, _ ...Option) (json.RawMessage, error) {
		if sink != nil {
			*sink = tag
		}

		return json.RawMessage(`{"loaded":"` + tag + `"}`), nil
	}
}

func TestLoaderChain(t *testing.T) {
	t.Run("empty or all-nil chain should yield ErrNoLoader (never nil)", func(t *testing.T) {
		for name, chain := range map[string]DocLoader{
			"no loaders":          LoaderChain(),
			"nil Fn entry":        LoaderChain(DocLoaderWithMatch{Fn: nil}),
			"NewDocLoader nil Fn": LoaderChain(NewDocLoaderWithMatch(nil, nil)),
			"only non-matching":   LoaderChain(NewDocLoaderWithMatch(okLoader("x", nil), func(string) bool { return false })),
		} {
			t.Run(name, func(t *testing.T) {
				require.NotNil(t, chain)
				require.NotPanics(t, func() {
					_, err := chain("whatever.json")
					require.ErrorIs(t, err, ErrNoLoader)
				})
			})
		}
	})

	t.Run("should dispatch to the first matching loader, preserving order", func(t *testing.T) {
		var got string
		chain := LoaderChain(
			NewDocLoaderWithMatch(okLoader("yaml", &got), YAMLMatcher),
			NewDocLoaderWithMatch(okLoader("json", &got), nil), // catch-all fallback
		)

		_, err := chain("spec.yaml")
		require.NoError(t, err)
		assert.Equal(t, "yaml", got)

		_, err = chain("spec.json")
		require.NoError(t, err)
		assert.Equal(t, "json", got)
	})

	t.Run("should not be altered when the input slice changes", func(t *testing.T) {
		var got string
		ldrs := []DocLoaderWithMatch{NewDocLoaderWithMatch(okLoader("first", &got), nil)}
		chain := LoaderChain(ldrs...)
		ldrs[0] = NewDocLoaderWithMatch(okLoader("second", &got), nil)

		_, err := chain("x.json")
		require.NoError(t, err)
		assert.Equal(t, "first", got)
	})

	t.Run("should forward call-time options to the matched loader", func(t *testing.T) {
		var count int
		chain := LoaderChain(NewDocLoaderWithMatch(func(_ string, opts ...Option) (json.RawMessage, error) {
			count = len(opts)

			return json.RawMessage(`{}`), nil
		}, nil))

		_, err := chain("x.json", WithTimeout(time.Second), WithRoot(t.TempDir()))
		require.NoError(t, err)
		assert.Equal(t, 2, count)
	})

	t.Run("should fall through on error", func(t *testing.T) {
		var got string
		chain := LoaderChain(
			NewDocLoaderWithMatch(func(string, ...Option) (json.RawMessage, error) {
				return nil, errBoom
			}, nil),
			NewDocLoaderWithMatch(okLoader("fallback", &got), nil),
		)

		_, err := chain("x.json")
		require.NoError(t, err)
		assert.Equal(t, "fallback", got)
	})

	t.Run("should return the last error", func(t *testing.T) {
		chain := LoaderChain(NewDocLoaderWithMatch(func(string, ...Option) (json.RawMessage, error) {
			return nil, errBoom
		}, nil))

		_, err := chain("x.json")
		require.ErrorIs(t, err, errBoom)
	})

	t.Run("should reject an invalid URL", func(t *testing.T) {
		_, err := LoaderChain(NewDocLoaderWithMatch(okLoader("x", nil), nil))(`d\::invalid uri\`)
		require.ErrorIs(t, err, ErrLoader)
	})

	t.Run("should keep the YAML error when the JSON fallback returns invalid JSON", func(t *testing.T) {
		root := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(root, "bad.yaml"), []byte("a: [\n"), 0o600))

		chain := LoaderChain(
			NewDocLoaderWithMatch(YAMLDoc, YAMLMatcher),
			NewDocLoaderWithMatch(JSONDoc, nil),
		)

		_, err := chain("bad.yaml", WithRoot(root))
		require.ErrorIs(t, err, yamlutils.ErrYAML)
	})
}

func TestLoaderWithOptions(t *testing.T) {
	t.Run("should append fixed options after call-time options", func(t *testing.T) {
		var received int
		wrapped := LoaderWithOptions(func(_ string, opts ...Option) (json.RawMessage, error) {
			received = len(opts)

			return json.RawMessage(`{}`), nil
		}, WithRoot("/a"), WithTimeout(time.Second))

		_, err := wrapped("x.json", WithHTTPClient(nil))
		require.NoError(t, err)
		assert.Equal(t, 3, received) // 1 call-time + 2 fixed
	})

	t.Run("fixed options should take precedence over call-time options", func(t *testing.T) {
		root := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(root, "in.json"), []byte(`{"ok":true}`), 0o600))
		elsewhere := t.TempDir()

		confined := LoaderWithOptions(JSONDoc, WithRoot(root))

		// call-time asks for a different root: the fixed root wins, so the in-root file loads
		b, err := confined("in.json", WithRoot(elsewhere))
		require.NoError(t, err)
		assert.JSONEq(t, `{"ok":true}`, string(b))
	})
}

// TestLoaderChain_Confined mirrors the go-openapi/loads consumer pattern used by go-swagger:
// a LoaderChain of option-wrapped YAML/JSON loaders confines every load, even though the chain
// itself forwards no options.
func TestLoaderChain_Confined(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(root, "api.json"), []byte(`{"swagger":"2.0"}`), 0o600))
	parent := filepath.Dir(root)
	require.NoError(t, os.WriteFile(filepath.Join(parent, "secret.json"), []byte(`{"secret":true}`), 0o600))

	chain := LoaderChain(
		NewDocLoaderWithMatch(LoaderWithOptions(YAMLDoc, WithRoot(root)), YAMLMatcher),
		NewDocLoaderWithMatch(LoaderWithOptions(JSONDoc, WithRoot(root)), nil),
	)

	b, err := chain("api.json")
	require.NoError(t, err)
	assert.JSONEq(t, `{"swagger":"2.0"}`, string(b))

	_, err = chain("../secret.json")
	require.Error(t, err)
}
