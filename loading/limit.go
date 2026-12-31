// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package loading

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
)

// defaultMaxBytes is the largest document loaded when [WithMaxBytes] is not used: 64 MiB.
const defaultMaxBytes int64 = 64 << 20

func errTooLarge(limit int64) error {
	return fmt.Errorf("%w: more than %d bytes, use loading.WithMaxBytes to change this limit: %w", ErrTooLarge, limit, ErrLoader)
}

// exceeds tells if size is over the limit set with [WithMaxBytes].
func (o options) exceeds(size int64) bool {
	return o.maxBytes > 0 && size > o.maxBytes
}

// limitReader makes rdr fail with [ErrTooLarge] past the limit set with [WithMaxBytes].
func (o options) limitReader(rdr io.ReadCloser) io.ReadCloser {
	if o.maxBytes <= 0 {
		return rdr
	}

	return &limitedReader{ReadCloser: rdr, limit: o.maxBytes, left: o.maxBytes}
}

// readLocal reads a whole local file. name must already be normalized by [loadStrategy.localPath].
func (o options) readLocal(name string) ([]byte, error) {
	if o.root == "" && o.fs != nil {
		return o.readFS(name)
	}

	file, err := o.openLocal(name)
	if err != nil {
		return nil, err
	}
	defer closeBody(file)

	// The size only serves to fail early and to allocate once.
	// Special files such as /dev/zero have a size of 0, so the reader has to count bytes too.
	var size int64
	if info, ers := file.Stat(); ers == nil && info.Mode().IsRegular() {
		size = info.Size()
	}
	if o.exceeds(size) {
		return nil, errTooLarge(o.maxBytes)
	}

	buf := bytes.NewBuffer(make([]byte, 0, size+bytes.MinRead))
	if _, err = buf.ReadFrom(o.limitReader(file)); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

// readFS reads a whole file from the file system set with [WithFS].
//
// It always calls ReadFile, because a [fs.ReadFileFS] may implement ReadFile and leave Open unsupported.
// The github.com/go-openapi/loads package does so.
func (o options) readFS(name string) ([]byte, error) {
	if o.maxBytes > 0 {
		if info, err := fs.Stat(o.fs, name); err == nil && o.exceeds(info.Size()) {
			return nil, errTooLarge(o.maxBytes)
		}
	}

	data, err := o.fs.ReadFile(name)
	if err != nil {
		return nil, err
	}

	if o.exceeds(int64(len(data))) {
		return nil, errTooLarge(o.maxBytes)
	}

	return data, nil
}

// limitedReader returns at most limit bytes, then [ErrTooLarge] if there are more.
//
// Unlike [io.LimitedReader], it does not truncate a large document silently.
type limitedReader struct {
	io.ReadCloser

	limit    int64
	left     int64
	exceeded bool
}

func (r *limitedReader) Read(p []byte) (int, error) {
	if r.exceeded {
		return 0, errTooLarge(r.limit)
	}

	// Ask for one byte more than allowed, to tell a document of exactly limit bytes from a larger one.
	if int64(len(p))-1 > r.left {
		p = p[:r.left+1]
	}

	n, err := r.ReadCloser.Read(p)
	if int64(n) <= r.left {
		r.left -= int64(n)

		return n, err
	}

	n = int(r.left)
	r.left = 0
	r.exceeded = true

	return n, errTooLarge(r.limit)
}
