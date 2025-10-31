package log

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

var (
	HELLO       = []byte("hello world")
	HELLO_WIDTH = uint64(len(HELLO)) + LEN_WIDTH
)

func TestStoreAppendRead(t *testing.T) {
	f, err := os.CreateTemp("", "store_append_read_test")
	require.NoError(t, err)
	defer os.Remove(f.Name())

	s, err := newStore(f)
	require.NoError(t, err)

	testAppend(t, s)
	testRead(t, s)
	testReadAt(t, s)

	s, err = newStore(f)
	require.NoError(t, err)
	testRead(t, s)
}

func testAppend(t *testing.T, s *store) {
	t.Helper()
	for i := uint64(1); i < 4; i++ {
		n, pos, err := s.Append(HELLO)
		require.NoError(t, err)
		require.Equal(t, pos+n, HELLO_WIDTH*i)
	}
}

func testRead(t *testing.T, s *store) {
	t.Helper()
	var pos uint64
	for i := uint64(1); i < 4; i++ {
		b, err := s.Read(pos)
		require.NoError(t, err)
		require.Equal(t, HELLO, b)
		pos += HELLO_WIDTH
	}
}

func testReadAt(t *testing.T, s *store) {
	t.Helper()
	for i, offset := uint64(1), int64(0); i < 4; i++ {
		b := make([]byte, LEN_WIDTH)
		n, err := s.ReadAt(b, offset)
		require.NoError(t, err)
		require.Equal(t, LEN_WIDTH, n)
		offset += int64(n)

		size := ENC.Uint64(b)
		b = make([]byte, size)
		n, err = s.ReadAt(b, offset)
		require.NoError(t, err)
		require.Equal(t, HELLO, b)
		require.Equal(t, int(size), n)
		offset += int64(n)
	}
}
