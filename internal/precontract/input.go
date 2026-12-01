package precontract

import (
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
)

// ReadInput reads only an explicit CLI path. Documents can name logical fixture
// IDs, never filenames. Use the same opened regular file for size and bytes.
func ReadInput(name string) ([]byte, error) {
	if runtime.GOOS == "windows" && strings.HasPrefix(strings.ReplaceAll(name, "/", "\\"), `\\`) {
		return nil, fmt.Errorf("UNC and Windows device paths are not supported")
	}
	before, err := os.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !before.Mode().IsRegular() {
		return nil, fmt.Errorf("input must be a regular file, not a symlink or device")
	}
	f, err := os.OpenFile(name, os.O_RDONLY|inputOpenFlags, 0)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || !os.SameFile(before, info) {
		return nil, fmt.Errorf("input file changed while opening")
	}
	if info.Size() > MaxInputBytes {
		return nil, fmt.Errorf("input exceeds %d bytes", MaxInputBytes)
	}
	raw, err := io.ReadAll(io.LimitReader(f, MaxInputBytes+1))
	if err != nil {
		return nil, err
	}
	if len(raw) > MaxInputBytes {
		return nil, fmt.Errorf("input exceeds %d bytes", MaxInputBytes)
	}
	return raw, nil
}
