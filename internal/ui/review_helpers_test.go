package ui

import (
	"os"
	"path/filepath"

	"github.com/lonsty/diffwalk/internal/git"
)

type gitRef = git.Ref

func writeTempFile(root, rel, body string) error {
	return os.WriteFile(filepath.Join(root, rel), []byte(body), 0o644)
}
