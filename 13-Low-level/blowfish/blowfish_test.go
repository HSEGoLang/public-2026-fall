//go:build cgo

package blowfish_test

import (
	"crypto/cipher"
	"encoding/binary"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"hse-go/13-Low-level/blowfish"
)

var _ cipher.Block = (*blowfish.Blowfish)(nil)

func TestBlowfish(t *testing.T) {
	b := blowfish.New([]byte("kek"))

	for i, testCase := range []struct {
		in  uint64
		enc uint64
		dec uint64
	}{
		{
			in:  0x0,
			enc: 0x03e009b8123919ea,
			dec: 0xc5b3bba65042b0bf,
		},
		{
			in:  0x0123456789abcdef,
			enc: 0x1c7879d650892fe0,
			dec: 0xf714799fdf68637c,
		},
	} {
		var in, out, expected [8]byte

		t.Run(fmt.Sprint(i), func(t *testing.T) {
			binary.BigEndian.PutUint64(in[:], testCase.in)

			b.Encrypt(out[:], in[:])
			binary.BigEndian.PutUint64(expected[:], testCase.enc)
			require.Equal(t, expected, out)

			b.Decrypt(out[:], in[:])
			binary.BigEndian.PutUint64(expected[:], testCase.dec)
			require.Equal(t, expected, out)
		})
	}
}

func TestBlowfishFirstBlock(t *testing.T) {
	b := blowfish.New([]byte("kek"))
	require.Equal(t, 8, b.BlockSize())

	src := []byte("firstblk more input")
	dst := []byte("........ keep this")
	b.Encrypt(dst, src)
	require.Equal(t, " keep this", string(dst[8:]))

	b.Decrypt(dst, dst)
	require.Equal(t, src[:8], dst[:8])
	require.Equal(t, " keep this", string(dst[8:]))
}

func TestBlowfishInvalidInput(t *testing.T) {
	require.Panics(t, func() { blowfish.New(nil) })
	require.Panics(t, func() { blowfish.New(make([]byte, 57)) })

	b := blowfish.New([]byte("kek"))

	var data [9]byte

	require.Panics(t, func() { b.Encrypt(data[:], data[:7]) })
	require.Panics(t, func() { b.Decrypt(data[:7], data[:]) })
	require.Panics(t, func() { b.Encrypt(data[1:], data[:8]) })
	require.Panics(t, func() { b.Decrypt(data[:8], data[1:]) })
}

func TestBlowfishAdjacentBlocks(t *testing.T) {
	b := blowfish.New([]byte("kek"))
	buf := []byte("firstblk........")

	// The slices share an array, but their first blocks are disjoint.
	b.Encrypt(buf[8:], buf)
	require.Equal(t, "firstblk", string(buf[:8]))

	b.Encrypt(buf, buf)
	require.Equal(t, buf[8:], buf[:8])

	b.Decrypt(buf, buf[8:])
	require.Equal(t, "firstblk", string(buf[:8]))
}

func TestBlowfishBlockAllocations(t *testing.T) {
	b := blowfish.New([]byte("kek"))

	var src, dst [8]byte

	allocations := testing.AllocsPerRun(100, func() {
		b.Encrypt(dst[:], src[:])
		b.Decrypt(src[:], dst[:])
	})
	require.Zero(t, allocations)
}
