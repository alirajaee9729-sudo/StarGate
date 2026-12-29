package shadowstate

import (
	"errors"
	"os"
	"ovl-rebuilt-api/internal/nodeagent"
	"path/filepath"
	"strings"
)

// Require an operator-created private directory per daemon or journal.
// Never chmod an arbitrary caller-supplied path.
func Check(dir string) error {
	resolved, err := filepath.EvalSymlinks(dir)
	info, statErr := os.Lstat(dir)
	if err != nil || statErr != nil || !filepath.IsAbs(dir) || dir != filepath.Clean(dir) || resolved != dir || strings.ContainsAny(dir, "?#%") || !info.IsDir() || info.Mode().Perm() != 0700 {
		return errors.New("expected a private absolute state directory (0700)")
	}
	return nil
}

func Spool(dir string) (*nodeagent.UnifiedSpool, error) {
	if err := Check(dir); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, "spool")
	if err := os.Mkdir(path, 0700); err != nil && !os.IsExist(err) {
		return nil, err
	}
	if err := Check(path); err != nil {
		return nil, err
	}
	return nodeagent.NewUnifiedSpool(path)
}
