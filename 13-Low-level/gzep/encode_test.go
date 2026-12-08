package gzep_test

import (
	"bytes"
	"compress/gzip"
	"io"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"

	"hse-go/13-Low-level/gzep"
	"hse-go/tools/testtool"
)

func BenchmarkEncode(b *testing.B) {
	data := []byte("The compressor can keep its buffers and reuse them across calls. " +
		"Each call writes a complete gzip stream with the original bytes.")

	b.ReportAllocs()

	for b.Loop() {
		if err := gzep.Encode(data, io.Discard); err != nil {
			b.Fatal(err)
		}
	}
}

func TestEncode_RoundTrip(t *testing.T) {
	testCases := []struct {
		name string
		in   string
	}{
		{name: "empty", in: ""},
		{name: "simple", in: "A long time ago in a galaxy far, far away..."},
		{name: "random", in: testtool.RandomName()},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			checkRoundTrip(t, tc.in)
		})
	}
}

func TestEncode_Stress(t *testing.T) {
	for i := range 32 {
		input := "stream " + strconv.Itoa(i)
		t.Run(input, func(t *testing.T) {
			t.Parallel()
			checkRoundTrip(t, input)
		})
	}
}

func checkRoundTrip(t *testing.T, input string) {
	t.Helper()

	buf := new(bytes.Buffer)
	err := gzep.Encode([]byte(input), buf)
	require.NoError(t, err)

	out, err := decode(buf)
	require.NoError(t, err)
	require.Equal(t, input, string(out))
}

func TestEncode_Compression(t *testing.T) {
	buf := new(bytes.Buffer)
	err := gzep.Encode(bytes.Repeat([]byte{0x1f}, 1000), buf)
	require.NoError(t, err)
	require.Less(t, buf.Len(), 1000)
}

func TestEncode_WriteErrors(t *testing.T) {
	data := []byte("small input")

	var complete bytes.Buffer
	require.NoError(t, gzep.Encode(data, &complete))
	require.Positive(t, complete.Len())

	// Fail on the first write or on the last byte of the gzip footer.
	for _, limit := range []int{0, complete.Len() - 1} {
		w := &limitedWriter{remaining: limit}
		require.ErrorIs(t, gzep.Encode(data, w), io.ErrClosedPipe)
		checkRoundTrip(t, "next stream")
	}
}

type limitedWriter struct {
	remaining int
}

func (w *limitedWriter) Write(p []byte) (int, error) {
	n := min(w.remaining, len(p))

	w.remaining -= n
	if n < len(p) {
		return n, io.ErrClosedPipe
	}

	return n, nil
}

func decode(r io.Reader) ([]byte, error) {
	rr, err := gzip.NewReader(r)
	if err != nil {
		return nil, err
	}

	defer func() { _ = rr.Close() }()

	buf := new(bytes.Buffer)
	if _, err := io.Copy(buf, rr); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}
