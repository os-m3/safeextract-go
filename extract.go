package main

import (
	"archive/tar"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// ErrUnsafePath marks an archive entry that could escape the destination.
var ErrUnsafePath = errors.New("unsafe archive path")

// Extract reads a tar archive and writes regular files and directories below
// destination. Links, devices, and entries with parent segments are rejected.
func Extract(archivePath, destination string) ([]string, error) {
	archive, err := os.Open(archivePath)
	if err != nil {
		return nil, err
	}
	defer archive.Close()

	if err := os.MkdirAll(destination, 0o755); err != nil {
		return nil, err
	}
	root, err := filepath.Abs(destination)
	if err != nil {
		return nil, err
	}

	reader := tar.NewReader(archive)
	var written []string
	for {
		header, err := reader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return written, err
		}

		target, clean, err := safeTarget(root, header.Name)
		if err != nil {
			return written, fmt.Errorf("%s: %w", header.Name, err)
		}

		switch header.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0o755); err != nil {
				return written, err
			}
		case tar.TypeReg, tar.TypeRegA:
			if err := writeRegular(reader, target); err != nil {
				return written, err
			}
			written = append(written, clean)
		case tar.TypeSymlink, tar.TypeLink:
			return written, fmt.Errorf("%s: links are not allowed", header.Name)
		default:
			return written, fmt.Errorf("%s: unsupported entry type %d", header.Name, header.Typeflag)
		}
	}
	return written, nil
}

func writeRegular(reader io.Reader, target string) error {
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	file, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(file, reader)
	closeErr := file.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}

// safeTarget validates a tar entry name and returns an absolute target path
// plus the cleaned archive-relative name.
func safeTarget(root, name string) (string, string, error) {
	if name == "" {
		return "", "", ErrUnsafePath
	}
	if strings.Contains(name, "\\") {
		return "", "", ErrUnsafePath
	}
	if path.IsAbs(name) {
		return "", "", ErrUnsafePath
	}

	for _, part := range strings.Split(name, "/") {
		if part == ".." {
			return "", "", ErrUnsafePath
		}
	}

	clean := path.Clean(name)
	if clean == "." || clean == ".." {
		return "", "", ErrUnsafePath
	}
	target := filepath.Join(root, filepath.FromSlash(clean))
	rel, err := filepath.Rel(root, target)
	if err != nil {
		return "", "", err
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", "", ErrUnsafePath
	}
	return target, clean, nil
}
