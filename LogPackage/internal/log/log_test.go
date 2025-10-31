package log

import (
	"io"
	"os"
	"testing"

	api "example.com/xingw/proglog/api/v1"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
)

func TestLog(t *testing.T) {
	for scenario, fn := range map[string]func(t *testing.T, l *Log){
		"append & read":               testLogAppendRead,
		"offset out of range":         testOutOfRangeErr,
		"init with existing segments": testInitExisting,
		"truncate":                    testLog_Truncate,
		"reader":                      testLog_Reader,
	} {
		t.Run(scenario, func(t *testing.T) {
			dir, err := os.MkdirTemp("", "log-test")
			require.NoError(t, err)
			defer os.RemoveAll(dir)

			cfg := Config{}
			cfg.Segment.MaxStoreBytes = 32
			l, err := NewLog(dir, cfg)
			require.NoError(t, err)

			fn(t, l)
		})
	}
}

func testLogAppendRead(t *testing.T, l *Log) {
	rec := &api.Record{Value: HELLO}
	offset, err := l.Append(rec)
	require.NoError(t, err)
	require.Equal(t, uint64(0), offset)

	r, err := l.Read(offset)
	require.NoError(t, err)
	require.Equal(t, rec.Value, r.Value)
}

func testOutOfRangeErr(t *testing.T, l *Log) {
	r, err := l.Read(1)
	require.Nil(t, r)
	require.Error(t, err)
	apiErr := err.(api.ErrOffsetOutOfRange)
	require.Equal(t, uint64(1), apiErr.Offset)
}

func testInitExisting(t *testing.T, l *Log) {
	rec := &api.Record{Value: HELLO}
	for i := 0; i < 3; i++ {
		_, err := l.Append(rec)
		require.NoError(t, err)
	}
	require.NoError(t, l.Close())

	offset := l.LowestOffset()
	require.Equal(t, uint64(0), offset)
	offset = l.HighestOffset()
	require.Equal(t, uint64(2), offset)
}

func testLog_Truncate(t *testing.T, l *Log) {
	rec := &api.Record{Value: HELLO}
	for i := 0; i < 3; i++ {
		_, err := l.Append(rec)
		require.NoError(t, err)
	}
	err := l.Truncate(1)
	require.NoError(t, err)

	_, err = l.Read(0)
	require.Error(t, err)
}

func testLog_Reader(t *testing.T, l *Log) {
	rec := &api.Record{Value: HELLO}
	offset, err := l.Append(rec)
	require.NoError(t, err)
	require.Equal(t, uint64(0), offset)

	reader := l.Reader()
	b, err := io.ReadAll(reader)
	require.NoError(t, err)

	r := &api.Record{}
	err = proto.Unmarshal(b[LEN_WIDTH:], r)
	require.NoError(t, err)
	require.Equal(t, rec.Value, r.Value)
}
