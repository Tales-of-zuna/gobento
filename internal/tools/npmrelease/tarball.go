package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"time"
)

// maxFile bounds every file read from an archive or the network; a gobento
// binary is about 10 MB.
const maxFile = 100 << 20

// file is a file in an npm tarball or release archive.
type file struct {
	data []byte
	mode int64
}

// modTime is the fixed time `npm pack` gives every file, so that the same
// input always makes the same tarball.
var modTime = time.Date(1985, time.October, 26, 8, 15, 0, 0, time.UTC)

// writeTarball returns the files as an npm package tarball, in which every
// path starts with "package/". Writing it here instead of with `npm pack`
// sets the executable bit on every operating system.
func writeTarball(files map[string]file) ([]byte, error) {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, name := range slices.Sorted(maps.Keys(files)) {
		f := files[name]
		if err := tw.WriteHeader(&tar.Header{
			Typeflag: tar.TypeReg,
			Name:     "package/" + name,
			Size:     int64(len(f.data)),
			Mode:     f.mode,
			ModTime:  modTime,
		}); err != nil {
			return nil, err
		}
		if _, err := tw.Write(f.data); err != nil {
			return nil, err
		}
	}
	if err := errors.Join(tw.Close(), gz.Close()); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// readTarball returns the regular files of a .tar.gz archive by path.
func readTarball(data []byte) (map[string]file, error) {
	gz, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	files := make(map[string]file)
	tr := tar.NewReader(gz)
	for {
		header, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return files, nil
		}
		if err != nil {
			return nil, err
		}
		if header.Typeflag != tar.TypeReg {
			continue
		}
		if header.Size > maxFile {
			return nil, fmt.Errorf("%s is larger than %d bytes", header.Name, maxFile)
		}
		content, err := io.ReadAll(tr)
		if err != nil {
			return nil, err
		}
		files[header.Name] = file{content, header.Mode & 0o777}
	}
}

// sameFiles reports whether two tarballs hold the same files. Their bytes may
// differ: the compression depends on the Go version that packed them.
func sameFiles(a, b []byte) (bool, error) {
	if bytes.Equal(a, b) {
		return true, nil
	}
	filesA, err := readTarball(a)
	if err != nil {
		return false, err
	}
	filesB, err := readTarball(b)
	if err != nil {
		return false, err
	}
	return maps.EqualFunc(filesA, filesB, func(x, y file) bool {
		return x.mode == y.mode && bytes.Equal(x.data, y.data)
	}), nil
}
