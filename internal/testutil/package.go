package testutil

import (
	"ator"
	"ator/internal/spec"
	"io/fs"
	"testing"
)

func Files(t testing.TB) map[string][]byte {
	t.Helper()
	files := map[string][]byte{}
	err := fs.WalkDir(ator.Templates, "agents/doc-analyzer", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		b, err := ator.Templates.ReadFile(p)
		if err != nil {
			return err
		}
		files[p[len("agents/doc-analyzer/"):]] = b
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}
func Package(t testing.TB) *spec.Package {
	t.Helper()
	p, err := spec.Parse(Files(t))
	if err != nil {
		t.Fatal(err)
	}
	return p
}
