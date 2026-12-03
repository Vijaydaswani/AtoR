// Package hub downloads pinned Hugging Face model files; it never executes them.
package hub

import (
	"context"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"ator/internal/spec"
)

type Client struct {
	BaseURL string
	Token   string
	HTTP    *http.Client
}

func New(token string) *Client {
	return &Client{BaseURL: "https://huggingface.co", Token: token, HTTP: &http.Client{Timeout: 30 * time.Minute, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) > 8 {
			return fmt.Errorf("too many download redirects")
		}
		if req.URL.Scheme != "https" {
			return fmt.Errorf("insecure download redirect")
		}
		if req.URL.Host != via[0].URL.Host {
			req.Header.Del("Authorization")
		}
		return nil
	}}}
}

type File struct {
	Name   string `json:"name"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}
type Record struct {
	Repository string `json:"repository"`
	Revision   string `json:"revision"`
	Files      []File `json:"files"`
	Path       string `json:"path"`
}
type sibling struct {
	Name string `json:"rfilename"`
	Size int64  `json:"size"`
	Blob string `json:"blobId"`
	LFS  *struct {
		SHA256 string `json:"sha256"`
		Size   int64  `json:"size"`
	} `json:"lfs"`
}

var repoRE = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]*/[A-Za-z0-9][A-Za-z0-9_.-]*$`)
var commitRE = regexp.MustCompile(`^[a-f0-9]{40}$`)
var shaRE = regexp.MustCompile(`^[a-f0-9]{64}$`)

func (c *Client) get(ctx context.Context, p string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", strings.TrimRight(c.BaseURL, "/")+p, nil)
	if err != nil {
		return nil, err
	}
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != 200 {
		resp.Body.Close()
		if resp.StatusCode == 401 || resp.StatusCode == 403 {
			return nil, fmt.Errorf("Hugging Face access denied: set HF_TOKEN and ensure repository/gated-model access")
		}
		return nil, fmt.Errorf("Hugging Face returned HTTP %d", resp.StatusCode)
	}
	return resp, nil
}
func (c *Client) Pull(ctx context.Context, home, ref, revision string, names []string, maxBytes int64) (record Record, err error) {
	if !strings.HasPrefix(ref, "hf://") {
		return record, fmt.Errorf("expected hf://owner/repository")
	}
	repo := strings.TrimPrefix(ref, "hf://")
	if !repoRE.MatchString(repo) || strings.Contains(repo, "..") {
		return record, fmt.Errorf("invalid Hugging Face repository")
	}
	if revision == "" {
		revision = "main"
	}
	if len(names) == 0 || len(names) > 128 || maxBytes < 1 {
		return record, fmt.Errorf("select 1–128 files using --file and a positive --max-bytes")
	}
	resp, err := c.get(ctx, "/api/models/"+repo+"/revision/"+url.PathEscape(revision)+"?blobs=true")
	if err != nil {
		return record, err
	}
	metadata, err := io.ReadAll(io.LimitReader(resp.Body, (4<<20)+1))
	resp.Body.Close()
	if err != nil {
		return record, err
	}
	if len(metadata) > 4<<20 {
		return record, fmt.Errorf("repository metadata too large")
	}
	var info struct {
		SHA      string    `json:"sha"`
		Siblings []sibling `json:"siblings"`
	}
	if err = json.Unmarshal(metadata, &info); err != nil {
		return record, err
	}
	if !commitRE.MatchString(info.SHA) {
		return record, fmt.Errorf("invalid resolved repository commit")
	}
	available := map[string]sibling{}
	for _, s := range info.Siblings {
		available[s.Name] = s
	}
	var total int64
	seen := map[string]bool{}
	for _, n := range names {
		if !spec.SafePath(n) || spec.Forbidden(n) || seen[n] {
			return record, fmt.Errorf("invalid or duplicate requested file %q", n)
		}
		seen[n] = true
		s, ok := available[n]
		if !ok {
			return record, fmt.Errorf("file %q is not present at resolved commit", n)
		}
		if s.Size < 0 || s.Size > maxBytes-total {
			return record, fmt.Errorf("download exceeds --max-bytes")
		}
		total += s.Size
		if s.LFS != nil {
			if !shaRE.MatchString(s.LFS.SHA256) || s.LFS.Size != s.Size {
				return record, fmt.Errorf("invalid LFS integrity metadata")
			}
		} else if !commitRE.MatchString(s.Blob) {
			return record, fmt.Errorf("missing file integrity metadata for %s", n)
		}
	}
	absHome, err := filepath.Abs(home)
	if err != nil {
		return record, err
	}
	dir := filepath.Join(absHome, "models", filepath.FromSlash(repo), info.SHA)
	if err = os.MkdirAll(dir, 0700); err != nil {
		return record, err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return record, err
	}
	defer root.Close()
	record = Record{Repository: repo, Revision: info.SHA, Path: dir, Files: []File{}}
	for _, name := range names {
		s := available[name]
		escaped := strings.Split(name, "/")
		for i := range escaped {
			escaped[i] = url.PathEscape(escaped[i])
		}
		resp, e := c.get(ctx, "/"+repo+"/resolve/"+info.SHA+"/"+strings.Join(escaped, "/"))
		if e != nil {
			return record, e
		}
		h := sha256.New()
		gitHash := sha1.New()
		_, _ = fmt.Fprintf(gitHash, "blob %d\x00", s.Size)
		if e = root.MkdirAll(filepath.Dir(name), 0700); e != nil {
			resp.Body.Close()
			return record, e
		}
		tmp, e := os.CreateTemp(dir, ".download-")
		if e != nil {
			resp.Body.Close()
			return record, e
		}
		tmpName := filepath.Base(tmp.Name())
		n, e := io.Copy(io.MultiWriter(tmp, h, gitHash), io.LimitReader(resp.Body, s.Size+1))
		resp.Body.Close()
		closeErr := tmp.Close()
		if e == nil {
			e = closeErr
		}
		sum := hex.EncodeToString(h.Sum(nil))
		valid := n == s.Size
		if s.LFS != nil {
			valid = valid && sum == s.LFS.SHA256
		} else {
			valid = valid && hex.EncodeToString(gitHash.Sum(nil)) == s.Blob
		}
		if e != nil || !valid {
			_ = root.Remove(tmpName)
			if e != nil {
				return record, e
			}
			return record, fmt.Errorf("download integrity check failed for %s", name)
		}
		if e = root.Rename(tmpName, name); e != nil {
			_ = root.Remove(tmpName)
			return record, e
		}
		record.Files = append(record.Files, File{Name: name, Size: n, SHA256: sum})
	}
	// Each pull has its own receipt, so downloading another selection preserves prior records.
	b, _ := json.MarshalIndent(record, "", "  ")
	key := sha256.Sum256(b)
	receipt := "receipt-" + hex.EncodeToString(key[:8]) + ".json"
	// Keep trusted receipts outside the namespace of downloaded repository files.
	receiptDir := filepath.Join(absHome, "model-receipts")
	if err = os.MkdirAll(receiptDir, 0700); err != nil {
		return record, err
	}
	if err = os.WriteFile(filepath.Join(receiptDir, receipt), b, 0600); err != nil {
		return record, err
	}
	return record, nil
}
func List(home string) ([]Record, error) {
	files, err := filepath.Glob(filepath.Join(home, "model-receipts", "receipt-*.json"))
	if err != nil {
		return nil, err
	}
	out := []Record{}
	for _, p := range files {
		b, e := os.ReadFile(p)
		if e != nil {
			return nil, e
		}
		var r Record
		if e = json.Unmarshal(b, &r); e != nil {
			return nil, e
		}
		out = append(out, r)
	}
	return out, nil
}
