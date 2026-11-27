// Package redact removes API key material from text that might be logged
// or stored. Secrets shorter than 8 characters are left alone so a tiny
// test token cannot blank out unrelated words.
package redact

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
)

const marker = "[redacted]"

const minLen = 8

// Text replaces each long secret in s.
func Text(s string, secrets ...string) string {
	return string(Bytes([]byte(s), secrets...))
}

// Bytes replaces each long secret in b.
func Bytes(b []byte, secrets ...string) []byte {
	for _, sec := range secrets {
		if len(sec) < minLen {
			continue
		}
		b = bytes.ReplaceAll(b, []byte(sec), []byte(marker))
	}
	return b
}

// Dir rewrites files under root so none of the secrets remain on disk.
// Files larger than 8MiB are skipped. Unreadable files are ignored.
func Dir(root string, secrets ...string) error {
	if root == "" || !anyLong(secrets) {
		return nil
	}
	return filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil || info.Size() > 8<<20 || info.Mode()&os.ModeSymlink != 0 {
			return nil
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		out := Bytes(body, secrets...)
		if bytes.Equal(out, body) {
			return nil
		}
		return os.WriteFile(path, out, info.Mode().Perm())
	})
}

func anyLong(secrets []string) bool {
	for _, s := range secrets {
		if len(s) >= minLen {
			return true
		}
	}
	return false
}
