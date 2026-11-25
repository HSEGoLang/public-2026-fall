//go:build !solution

package consistenthash

func (h *ConsistentHash[N]) AddNode(n *N) {
	_, _, _ = h.marks, nodeMarks[N], n

	panic("not implemented")
}

func (h *ConsistentHash[N]) RemoveNode(n *N) {
	_ = n

	panic("not implemented")
}

func (h *ConsistentHash[N]) GetNode(key string) *N {
	_ = key

	panic("not implemented")
}
