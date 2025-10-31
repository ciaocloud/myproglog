package log

import (
	api "example.com/xingw/proglog/api/v1"
	"github.com/stretchr/testify/require"
	"io"
	"os"
	"testing"
)

func TestSegment(t *testing.T) {
	dir, _ := os.MkdirTemp("", "segment-test")
	defer os.RemoveAll(dir)

	rec := &api.Record{
		Value:  []byte("hello world"),
		Offset: 0,
	}
	cfg := Config{}
	cfg.Segment.MaxIndexBytes = ENT_WIDTH * 3
	cfg.Segment.MaxStoreBytes = 1024

	baseOffset := uint64(16)
	s, err := newSegment(dir, baseOffset, cfg)
	require.NoError(t, err)
	require.Equal(t, baseOffset, s.nextOffset)
	require.False(t, s.IsMax())

	for i := 0; i < 3; i++ {
		offset, err := s.Append(rec)
		require.NoError(t, err)
		require.Equal(t, baseOffset+uint64(i), offset)

		got, err := s.Read(offset)
		require.NoError(t, err)
		require.Equal(t, rec.Value, got.Value)
	}

	require.True(t, s.IsMax())
	_, err = s.Append(rec)
	require.Equal(t, io.EOF, err)

	cfg.Segment.MaxStoreBytes = uint64(len(rec.Value) * 3)
	cfg.Segment.MaxIndexBytes = 1024

	s, err = newSegment(dir, baseOffset, cfg)
	require.NoError(t, err)
	require.True(t, s.IsMax())

	err = s.Remove()
	require.NoError(t, err)
	s, err = newSegment(dir, baseOffset, cfg)
	require.NoError(t, err)
	require.False(t, s.IsMax())
}
