package jsonlist

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"
)

type S struct {
	A string
	B int
	C interface{}
}

func TestJsonList(t *testing.T) {
	for _, test := range []struct {
		js    string
		value interface{}
	}{
		{
			js:    `1 2 3`,
			value: []int{1, 2, 3},
		},
		{
			js:    `"A" "B" "C"`,
			value: []string{"A", "B", "C"},
		},
		{
			js:    `{"A": "A"} {"B": 2} {"C": 0.5}`,
			value: []S{{A: "A"}, {B: 2}, {C: 0.5}},
		},
		{
			js:    `"A" 2`,
			value: []interface{}{"A", 2.0},
		},
	} {
		t.Run(test.js, func(t *testing.T) {
			emptySlice := reflect.New(reflect.TypeOf(test.value))

			require.NoError(t, Unmarshal(bytes.NewBufferString(test.js), emptySlice.Interface()))
			require.Equal(t, test.value, emptySlice.Elem().Interface())

			var buf bytes.Buffer

			require.NoError(t, Marshal(&buf, test.value))

			emptySlice = reflect.New(reflect.TypeOf(test.value))

			require.NoError(t, Unmarshal(&buf, emptySlice.Interface()))
			require.Equal(t, test.value, emptySlice.Elem().Interface())
		})
	}
}

func TestErrors(t *testing.T) {
	var (
		buf         bytes.Buffer
		unsupported *json.UnsupportedTypeError
	)

	require.ErrorAs(t, Unmarshal(&buf, []int{}), &unsupported)
	require.Equal(t, reflect.TypeOf([]int{}), unsupported.Type)
	require.ErrorAs(t, Marshal(&buf, 1), &unsupported)
	require.Equal(t, reflect.TypeOf(1), unsupported.Type)

	var nilSlicePointer *[]int

	require.Error(t, Marshal(&buf, nil))
	require.Error(t, Unmarshal(&buf, nil))
	require.Error(t, Unmarshal(&buf, nilSlicePointer))
}

func TestUnmarshalKeepsDecodedPrefix(t *testing.T) {
	dst := []int{1}
	err := Unmarshal(bytes.NewBufferString(`2 "wrong type" 3`), &dst)
	require.Error(t, err)
	require.Equal(t, []int{1, 2}, dst)
}
