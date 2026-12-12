package main

import (
	"archive/tar"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type tarEntry struct {
	name     string
	body     string
	link     string
	mode     int64
	typeflag byte
}

func writeTar(t *testing.T, entries []tarEntry) string {
	t.Helper()
	archive := filepath.Join(t.TempDir(), "bundle.tar")
	file, err := os.Create(archive)
	if err != nil {
		t.Fatal(err)
	}
	writer := tar.NewWriter(file)
	for _, entry := range entries {
		flag := entry.typeflag
		if flag == 0 {
			flag = tar.TypeReg
		}
		mode := entry.mode
		if mode == 0 {
			if flag == tar.TypeDir {
				mode = 0o755
			} else {
				mode = 0o644
			}
		}
		size := int64(len(entry.body))
		if flag == tar.TypeDir || flag == tar.TypeSymlink {
			size = 0
		}
		header := &tar.Header{
			Name:     entry.name,
			Mode:     mode,
			Size:     size,
			Typeflag: flag,
			Linkname: entry.link,
		}
		if err := writer.WriteHeader(header); err != nil {
			t.Fatal(err)
		}
		if size > 0 {
			if _, err := writer.Write([]byte(entry.body)); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	return archive
}

func TestSafeTargetAcceptsNested(t *testing.T) {
	root := t.TempDir()
	target, clean, err := safeTarget(root, "bundle/env/audit.json")
	if err != nil {
		t.Fatalf("safeTarget: %v", err)
	}
	if clean != "bundle/env/audit.json" {
		t.Fatalf("clean = %q", clean)
	}
	if !strings.HasPrefix(target, root) {
		t.Fatalf("target %q outside %q", target, root)
	}
}

func TestSafeTargetRejectsUnsafe(t *testing.T) {
	root := t.TempDir()
	cases := []string{"", "../escape", "/etc/passwd", "a/../b", "a/../../b", `..\escape`, "."}
	for _, name := range cases {
		if _, _, err := safeTarget(root, name); err == nil {
			t.Errorf("safeTarget(%q) accepted", name)
		}
	}
}

func TestExtractWritesRegularFiles(t *testing.T) {
	archive := writeTar(t, []tarEntry{
		{name: "bundle/", typeflag: tar.TypeDir},
		{name: "bundle/env.json", body: `{"ok":true}`},
		{name: "bundle/logs/audit.log", body: "line\n"},
	})
	destination := t.TempDir()
	files, err := Extract(archive, destination)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 2 {
		t.Fatalf("files = %v", files)
	}
	got, err := os.ReadFile(filepath.Join(destination, "bundle", "env.json"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != `{"ok":true}` {
		t.Fatalf("env.json = %q", got)
	}
	if _, err := os.Stat(filepath.Join(destination, "bundle", "logs", "audit.log")); err != nil {
		t.Fatal(err)
	}
}

func TestExtractRejectsParentPath(t *testing.T) {
	archive := writeTar(t, []tarEntry{{name: "../escape.txt", body: "no"}})
	destination := t.TempDir()
	if _, err := Extract(archive, destination); err == nil {
		t.Fatal("expected error")
	}
	if _, err := os.Stat(filepath.Join(destination, "..", "escape.txt")); err == nil {
		t.Fatal("escape file created")
	}
}

func TestExtractRejectsAbsolutePath(t *testing.T) {
	archive := writeTar(t, []tarEntry{{name: "/etc/passwd", body: "no"}})
	if _, err := Extract(archive, t.TempDir()); err == nil {
		t.Fatal("expected error")
	}
}

func TestExtractRejectsSymlink(t *testing.T) {
	archive := writeTar(t, []tarEntry{{name: "bundle/link", typeflag: tar.TypeSymlink, link: "env.json"}})
	if _, err := Extract(archive, t.TempDir()); err == nil {
		t.Fatal("expected error")
	}
}

func TestExtractRejectsParentSegment(t *testing.T) {
	archive := writeTar(t, []tarEntry{{name: "bundle/../escape.txt", body: "no"}})
	destination := t.TempDir()
	if _, err := Extract(archive, destination); err == nil {
		t.Fatal("expected error")
	}
	if _, err := os.Stat(filepath.Join(destination, "escape.txt")); err == nil {
		t.Fatal("parent segment escaped")
	}
}
