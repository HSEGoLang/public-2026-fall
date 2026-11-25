//go:build !change

package consistenthash

import "crypto/sha256"

type Node interface {
	ID() string
}

type mark[N Node] struct {
	position byte
	owner    *N
}

type ConsistentHash[N Node] struct {
	marks []mark[N]
}

func New[N Node]() *ConsistentHash[N] {
	return &ConsistentHash[N]{}
}

// keyPosition выбирает одну из 256 позиций учебного кольца.
func keyPosition(key string) byte {
	return sha256.Sum256([]byte(key))[0]
}

// nodeMarks вычисляет три отметки и связывает каждую с её владельцем.
func nodeMarks[N Node](n *N) [3]mark[N] {
	id := (*n).ID()

	return [3]mark[N]{
		{position: keyPosition("0:" + id), owner: n},
		{position: keyPosition("1:" + id), owner: n},
		{position: keyPosition("2:" + id), owner: n},
	}
}
