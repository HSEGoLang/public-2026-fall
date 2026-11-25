//go:build !solution

package treeiter

// Ограничьте T так, чтобы у узла можно было запросить обоих потомков.
func DoInOrder[T any](node *T, visit func(*T)) {
	_, _ = node, visit

	panic("not implemented")
}
