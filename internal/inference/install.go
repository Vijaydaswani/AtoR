// Package inference owns the lifecycle of AToR's local weight-execution backend.
package inference

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/gofrs/flock"
)

const BackendVersion = "b12927"

type release struct{ name, digest string }

var releases = map[string]release{
	"darwin/amd64": {"macos-x64", "9b0909fcc6bd82867dad2e351d76d5bf2a01e9c8a0161c5a5f312c8ce64931f9"},
	"darwin/arm64": {"macos-arm64", "6a1ddb4b73d89569138a81ac04e4646621cc12fb4484753f78f6b7069be965ab"},
	"linux/amd64":  {"ubuntu-x64", "fcd6eb9f13aec787d1e506a8e6425abd08c97f38096faec8c537fdcee06146a0"},
}

func backendDir(home string) string {
	return filepath.Join(home, "engines", "llama.cpp-"+BackendVersion+"-"+runtime.GOOS+"-"+runtime.GOARCH)
}
func Binary(home string) (string, error) {
	var found string
	err := filepath.WalkDir(backendDir(home), func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Name() == "llama-server" && d.Type().IsRegular() {
			found = p
		}
		return nil
	})
	if err != nil || found == "" {
		return "", fmt.Errorf("local inference backend is not installed; run ator engine install")
	}
	return filepath.Abs(found)
}

// Install pins both upstream release and archive SHA-256. No repository code or
// install scripts are executed. The upstream license stays with the binaries.
func Install(ctx context.Context, home string) (string, error) {
	r, ok := releases[runtime.GOOS+"/"+runtime.GOARCH]
	if !ok {
		return "", fmt.Errorf("automatic backend installation supports macOS Intel/Apple Silicon and Linux x64")
	}
	root := filepath.Join(home, "engines")
	if err := os.MkdirAll(root, 0700); err != nil {
		return "", err
	}
	lock := flock.New(filepath.Join(root, "install.lock"))
	ok, err := lock.TryLock()
	if err != nil {
		return "", err
	}
	if !ok {
		return "", fmt.Errorf("backend installation is already in progress")
	}
	defer lock.Unlock()
	if p, err := Binary(home); err == nil {
		return p, nil
	}
	tmp, err := os.MkdirTemp(root, ".install-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	u := "https://github.com/ggml-org/llama.cpp/releases/download/" + BackendVersion + "/llama-" + BackendVersion + "-bin-" + r.name + ".tar.gz"
	req, err := http.NewRequestWithContext(ctx, "GET", u, nil)
	if err != nil {
		return "", err
	}
	client := &http.Client{Timeout: 10 * time.Minute, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if req.URL.Scheme != "https" || len(via) > 8 {
			return fmt.Errorf("invalid backend download redirect")
		}
		return nil
	}}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("backend download returned HTTP %d", resp.StatusCode)
	}
	archive, err := os.CreateTemp(root, ".archive-")
	if err != nil {
		return "", err
	}
	defer os.Remove(archive.Name())
	defer archive.Close()
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(archive, h), io.LimitReader(resp.Body, (64<<20)+1))
	if err != nil {
		return "", err
	}
	if n > 64<<20 {
		return "", fmt.Errorf("backend archive exceeds 64 MiB")
	}
	if hex.EncodeToString(h.Sum(nil)) != r.digest {
		return "", fmt.Errorf("backend archive checksum mismatch")
	}
	if _, err = archive.Seek(0, 0); err != nil {
		return "", err
	}
	if err = extract(archive, tmp); err != nil {
		return "", err
	}
	if err = ctx.Err(); err != nil {
		return "", err
	}
	if err = os.Rename(tmp, backendDir(home)); err != nil {
		return "", err
	}
	return Binary(home)
}

func extract(src io.Reader, dst string) error {
	gz, err := gzip.NewReader(src)
	if err != nil {
		return err
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	var total int64
	seen := map[string]bool{}
	links := map[string]string{}
	for {
		h, err := tr.Next()
		if err == io.EOF {
			// Create aliases only after regular files, so archive entries can never
			// use an earlier symlink as an extraction directory.
			for path, target := range links {
				if err = os.Symlink(target, path); err != nil {
					return err
				}
			}
			return nil
		}
		if err != nil {
			return err
		}
		name := filepath.Clean(h.Name)
		if !filepath.IsLocal(name) || strings.Contains(name, "\\") || name == "." {
			return fmt.Errorf("unsafe backend archive path")
		}
		if seen[name] {
			return fmt.Errorf("duplicate backend archive path")
		}
		seen[name] = true
		path := filepath.Join(dst, name)
		if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			return err
		}
		switch h.Typeflag {
		case tar.TypeDir:
			if err = os.MkdirAll(path, 0700); err != nil {
				return err
			}
		case tar.TypeReg:
			total += h.Size
			if h.Size < 0 || total > 512<<20 {
				return fmt.Errorf("backend archive exceeds extraction budget")
			}
			mode := os.FileMode(0600)
			if h.Mode&0111 != 0 {
				mode = 0700
			}
			f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
			if err != nil {
				return err
			}
			_, err = io.CopyN(f, tr, h.Size)
			closeErr := f.Close()
			if err != nil {
				return err
			}
			if closeErr != nil {
				return closeErr
			}
		case tar.TypeSymlink:
			// Release library aliases refer only to siblings; never follow them while extracting.
			if !filepath.IsLocal(h.Linkname) || filepath.Base(h.Linkname) != h.Linkname {
				return fmt.Errorf("unsafe backend library link")
			}
			links[path] = h.Linkname
		default:
			return fmt.Errorf("unsupported backend archive entry")
		}
	}
}
