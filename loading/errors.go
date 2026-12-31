// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package loading

type loadingError string

const (
	// ErrLoader is an error raised by the file loader utility
	ErrLoader loadingError = "loader error"

	// ErrNoLoader is returned by a [LoaderChain] when no loader matches the path.
	ErrNoLoader loadingError = "no loader matched"

	// ErrTooLarge is returned when a document exceeds the limit set with [WithMaxBytes], 64 MiB by default.
	ErrTooLarge loadingError = "document too large"
)

func (e loadingError) Error() string {
	return string(e)
}
