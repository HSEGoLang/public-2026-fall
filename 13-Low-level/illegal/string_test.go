package illegal_test

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/assert"

	"hse-go/13-Low-level/illegal"
)

func TestStringFromBytes(t *testing.T) {
	b := []byte{'a', 'b', 'c'}
	s := illegal.StringFromBytes(b)

	assert.Equal(t, "abc", s)
	assert.Same(t, unsafe.SliceData(b), unsafe.StringData(s))
}

func TestStringFromEmptyBytes(t *testing.T) {
	assert.Empty(t, illegal.StringFromBytes(nil))
	assert.Empty(t, illegal.StringFromBytes(make([]byte, 0, 4)))
}
