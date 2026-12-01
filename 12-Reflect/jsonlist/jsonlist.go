//go:build !solution

package jsonlist

import "io"

func Marshal(w io.Writer, slice interface{}) error {
	_, _ = w, slice

	panic("implement me")
}

func Unmarshal(r io.Reader, slice interface{}) error {
	_, _ = r, slice

	panic("implement me")
}
