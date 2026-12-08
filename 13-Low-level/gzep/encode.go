//go:build !solution

package gzep

import (
	"compress/gzip"
	"io"
)

func Encode(data []byte, w io.Writer) error {
	ww := gzip.NewWriter(w)

	if _, err := ww.Write(data); err != nil {
		return err
	}

	return ww.Close()
}
