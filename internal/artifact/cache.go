package artifact

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/gofrs/flock"
	"oras.land/oras-go/v2/content/oci"
)

// WithCache serializes cache access across CLI and console processes.
func WithCache(home string, fn func(*oci.Store) error) error {
	if err := os.MkdirAll(home, 0700); err != nil {
		return err
	}
	l := flock.New(filepath.Join(home, "artifacts.lock"))
	ok := false
	var err error
	for attempt := 0; attempt < 50; attempt++ {
		ok, err = l.TryLock()
		if err != nil {
			return err
		}
		if ok {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !ok {
		return fmt.Errorf("artifact cache is busy; retry after the other operation finishes")
	}
	defer l.Unlock()
	s, err := Open(home)
	if err != nil {
		return err
	}
	return fn(s)
}
