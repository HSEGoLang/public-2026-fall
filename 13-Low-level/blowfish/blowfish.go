//go:build !solution

package blowfish

// #cgo pkg-config: libcrypto
// #cgo CFLAGS: -Wno-deprecated-declarations
// #include <openssl/blowfish.h>
import "C"

type Blowfish struct{}

func New(key []byte) *Blowfish {
	_ = key

	panic("TODO: implement New")
}

func (b *Blowfish) BlockSize() int {
	panic("TODO: implement BlockSize")
}

func (b *Blowfish) Encrypt(dst, src []byte) {
	_, _ = dst, src

	panic("TODO: implement Encrypt")
}

func (b *Blowfish) Decrypt(dst, src []byte) {
	_, _ = dst, src

	panic("TODO: implement Decrypt")
}
