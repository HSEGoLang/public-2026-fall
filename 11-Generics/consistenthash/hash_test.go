package consistenthash

import "testing"

type server string

func (s server) ID() string { return string(s) }

func TestEmptyAndSingleNode(t *testing.T) {
	ring := New[server]()
	if got := ring.GetNode("go"); got != nil {
		t.Fatalf("empty ring: got %v", got)
	}

	a := server("a")
	ring.AddNode(&a)

	if got := ring.GetNode("go"); got != &a {
		t.Fatalf("single node: got %v, want %v", got, &a)
	}

	ring.RemoveNode(&a)

	if got := ring.GetNode("go"); got != nil {
		t.Fatalf("after removal: got %v", got)
	}
}

func TestRingOwners(t *testing.T) {
	ring := New[server]()
	a, b, c := server("a"), server("b"), server("c")
	ring.AddNode(&b)
	ring.AddNode(&a)

	// Сначала отметки по кругу: 65a, 111b, 157a, 224b, 242a, 250b.
	// У добавленного узла c отметки 25, 184 и 190.
	cases := []struct {
		key          string
		before, with *server
	}{
		{"go", &b, &b},     // 76: ближайшая отметка 111
		{"book", &a, &a},   // 146: ближайшая отметка 157
		{"page-3", &a, &c}, // 254: переходим через конец кольца
		{"0:a", &a, &a},    // 157: точное совпадение
		{"1:a", &a, &a},    // 65
		{"2:a", &a, &a},    // 242
		{"0:b", &b, &b},    // 224
		{"1:b", &b, &b},    // 111
		{"2:b", &b, &b},    // 250
		{"0:c", &b, &c},    // 190
		{"1:c", &b, &c},    // 184
		{"2:c", &a, &c},    // 25
	}

	for _, tc := range cases {
		if got := ring.GetNode(tc.key); got != tc.before {
			t.Errorf("initial owner of %q = %v, want %v", tc.key, got, tc.before)
		}
	}

	ring.AddNode(&c)

	for _, tc := range cases {
		if got := ring.GetNode(tc.key); got != tc.with {
			t.Errorf("after add, owner of %q = %v, want %v", tc.key, got, tc.with)
		}
	}

	ring.RemoveNode(&c)

	for _, tc := range cases {
		if got := ring.GetNode(tc.key); got != tc.before {
			t.Errorf("after removal, owner of %q = %v, want %v", tc.key, got, tc.before)
		}
	}
}
