package main

import (
	"os"

	"github.com/klauspost/compress/zstd"
)

// readCloud reads a save file in a local test cloud's current/ folder (path
// as the file is named): cloud saves are stored compressed, as "<path>.zst".
func readCloud(path string) ([]byte, error) {
	b, err := os.ReadFile(path + ".zst")
	if err != nil {
		return nil, err
	}
	dec, err := zstd.NewReader(nil)
	if err != nil {
		return nil, err
	}
	defer dec.Close()
	return dec.DecodeAll(b, nil)
}
