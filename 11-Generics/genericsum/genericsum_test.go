package genericsum_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"hse-go/11-Generics/genericsum"
)

func TestMin(t *testing.T) {
	assert.Equal(t, 10, genericsum.Min(10, 20))
	assert.Equal(t, -10, genericsum.Min(20, -10))

	assert.Equal(t, 1.0, genericsum.Min(1.0, 2.0))
	assert.Equal(t, int64(10), genericsum.Min(int64(10), 20))

	assert.Equal(t, "abc", genericsum.Min("def", "abc"))

	type myString string

	assert.Equal(t, myString("abc"), genericsum.Min(myString("def"), myString("abc")))
}

func TestSortSlice(t *testing.T) {
	genericsum.SortSlice([]int(nil))
	genericsum.SortSlice([]int{})

	t.Run("ints", func(t *testing.T) {
		inputs := []int{3, 6, 2, 4, 2, 1}
		genericsum.SortSlice(inputs)
		assert.Equal(t, []int{1, 2, 2, 3, 4, 6}, inputs)
	})
	t.Run("ints64", func(t *testing.T) {
		inputs := []int64{3, 6, 2, 4, 5, 1}
		genericsum.SortSlice(inputs)
		assert.Equal(t, []int64{1, 2, 3, 4, 5, 6}, inputs)
	})
	t.Run("strings", func(t *testing.T) {
		inputs := []string{"d", "b", "ab", "a"}
		genericsum.SortSlice(inputs)
		assert.Equal(t, []string{"a", "ab", "b", "d"}, inputs)
	})
	t.Run("strings custom type", func(t *testing.T) {
		type names []string

		inputs := names{"d", "b", "ab", "a"}
		genericsum.SortSlice(inputs)
		assert.Equal(t, names{"a", "ab", "b", "d"}, inputs)
	})
}

func TestMapsEqual(t *testing.T) {
	assert.True(
		t,
		genericsum.MapsEqual(
			map[string]string{"1": "3", "2": "4"},
			map[string]string{"2": "4", "1": "3"},
		),
	)

	var i int

	assert.False(
		t,
		genericsum.MapsEqual(map[string]*int{"1": &i, "2": nil}, map[string]*int{"1": &i}),
	)
	assert.False(
		t,
		genericsum.MapsEqual(map[string]*int{"1": &i}, map[string]*int{"1": &i, "2": nil}),
	)

	assert.False(
		t,
		genericsum.MapsEqual(map[string]*int{"1": new(int)}, map[string]*int{"1": new(int)}),
		"different pointers",
	)

	type k struct {
		i int
		s string
	}

	assert.True(
		t,
		genericsum.MapsEqual(map[k]k{{10, "abc"}: {20, "def"}}, map[k]k{{10, "abc"}: {20, "def"}}),
	)

	assert.False(t, genericsum.MapsEqual(map[string]int{"a": 0}, map[string]int{"b": 0}))
	assert.True(t, genericsum.MapsEqual(map[int]int(nil), map[int]int{}))

	type myMap map[int]int

	assert.True(t, genericsum.MapsEqual(myMap(nil), myMap(nil)), "именованный тип карты")
}

func TestSliceContains(t *testing.T) {
	assert.False(t, genericsum.SliceContains([]int(nil), 0))
	assert.False(t, genericsum.SliceContains([]int{}, 0))
	assert.True(t, genericsum.SliceContains([]int{5, 9, 12}, 5))
	assert.False(t, genericsum.SliceContains([]int{5, 9, 12}, 7))

	type k struct{ i, j int }

	assert.True(t, genericsum.SliceContains([]k{{1, 2}, {5, 7}, {9, 12}}, k{5, 7}))

	type mySlice []k

	assert.True(t, genericsum.SliceContains(mySlice{{1, 2}, {5, 7}, {9, 12}}, k{5, 7}))
}
