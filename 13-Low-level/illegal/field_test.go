package illegal_test

import (
	"bytes"
	"io"
	"testing"

	"github.com/stretchr/testify/assert"

	"hse-go/13-Low-level/illegal"
	"hse-go/13-Low-level/illegal/internal"
)

func TestIllegalField(t *testing.T) {
	var s internal.Struct

	illegal.SetPrivateField(&s, "a", 10)
	illegal.SetPrivateField(&s, "b", "foo")
	illegal.SetPrivateField(&s, "p", internal.NewPrivateType(42))

	assert.Equal(t, "10 foo 42", s.String())
}

func TestIllegalInterfaceField(t *testing.T) {
	var s struct{ reader io.Reader }

	buf := bytes.NewBufferString("hello")
	illegal.SetPrivateField(&s, "reader", buf)
	assert.Same(t, buf, s.reader)

	var empty *bytes.Buffer
	illegal.SetPrivateField(&s, "reader", empty)
	assert.Equal(t, empty, s.reader)
}

func TestIllegalWrongFieldType(t *testing.T) {
	var s internal.Struct

	assert.Panics(t, func() {
		illegal.SetPrivateField(&s, "a", "1234")
	})
}
