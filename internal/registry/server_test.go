package registry_test

import (
	"ator/internal/artifact"
	"ator/internal/registry"
	"ator/internal/testutil"
	"context"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRegistryRoundTripAndRestart(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	server := httptest.NewServer(registry.New(dir))
	defer server.Close()
	ref := strings.TrimPrefix(server.URL, "http://") + "/team/doc-analyzer:0.1.0"
	s, err := artifact.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	built, err := artifact.Build(ctx, s, testutil.Package(t), ref)
	if err != nil {
		t.Fatal(err)
	}
	pushed, err := artifact.Push(ctx, s, ref, true, "")
	if err != nil {
		t.Fatal(err)
	}
	if pushed.Digest != built.Digest {
		t.Fatal("push changed digest")
	}
	target, err := artifact.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	pulled, err := artifact.Pull(ctx, target, ref, true, "")
	if err != nil {
		t.Fatal(err)
	}
	if pulled.Digest != built.Digest {
		t.Fatal("pull changed digest")
	}
	if _, err = artifact.Read(ctx, target, pulled); err != nil {
		t.Fatal(err)
	}
	server.Close()
	server = httptest.NewServer(registry.New(dir))
	defer server.Close()
	ref = strings.TrimPrefix(server.URL, "http://") + "/team/doc-analyzer:0.1.0"
	if _, err = artifact.Pull(ctx, target, ref, true, ""); err != nil {
		t.Fatal("restart lost artifact:", err)
	}
}
