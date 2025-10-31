package log

import (
	"io"
	"os"

	"github.com/tysonmote/gommap"
)

var (
	OFF_WIDTH uint64 = 4                     // 4 bytes
	POS_WIDTH uint64 = 8                     // 8 bytes
	ENT_WIDTH        = OFF_WIDTH + POS_WIDTH // 12 bytes for the whole entry
)

type Config struct {
	Segment struct {
		MaxStoreBytes uint64
		MaxIndexBytes uint64
		InitialOffset uint64
	}
}

type index struct {
	file *os.File
	mmap gommap.MMap
	size uint64
}

func newIndex(f *os.File, cfg Config) (*index, error) {
	idx := &index{
		file: f,
	}
	finfo, err := os.Stat(f.Name())
	if err != nil {
		return nil, err
	}
	idx.size = uint64(finfo.Size())
	if err := os.Truncate(f.Name(), int64(cfg.Segment.MaxIndexBytes)); err != nil {
		return nil, err
	}
	if idx.mmap, err = gommap.Map(
		idx.file.Fd(),
		gommap.PROT_READ|gommap.PROT_WRITE,
		gommap.MAP_SHARED,
	); err != nil {
		return nil, err
	}
	return idx, nil
}
func (idx *index) Close() error {
	if err := idx.mmap.Sync(gommap.MS_SYNC); err != nil {
		return err
	}
	if err := idx.file.Sync(); err != nil {
		return err
	}
	if err := idx.file.Truncate(int64(idx.size)); err != nil {
		return err
	}
	return idx.file.Close()
}

func (idx *index) Read(in int64) (out uint32, pos uint64, err error) {
	// takes in a (relative) offset and returns the associated record's position in the store.
	if idx.size == 0 {
		return 0, 0, io.EOF
	}
	if in == -1 {
		out = uint32((idx.size / ENT_WIDTH) - 1)
	} else {
		out = uint32(in)
	}
	pos = uint64(out) * ENT_WIDTH
	if idx.size < pos+ENT_WIDTH {
		return 0, 0, io.EOF
	}
	out = ENC.Uint32(idx.mmap[pos : pos+OFF_WIDTH])
	pos = ENC.Uint64(idx.mmap[pos+OFF_WIDTH : pos+ENT_WIDTH])
	return out, pos, nil
}

func (idx *index) Write(offset uint32, pos uint64) error {
	if uint64(len(idx.mmap)) < idx.size+ENT_WIDTH {
		return io.EOF
	}
	ENC.PutUint32(idx.mmap[idx.size:idx.size+OFF_WIDTH], offset)
	ENC.PutUint64(idx.mmap[idx.size+OFF_WIDTH:idx.size+ENT_WIDTH], pos)
	idx.size += uint64(ENT_WIDTH)
	return nil
}

func (idx *index) Name() string {
	return idx.file.Name()
}
