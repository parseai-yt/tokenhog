package engine

import (
	"os"
	"path/filepath"
	"strings"
)

// Branch reads the current git branch from .git/HEAD without running git,
// which keeps the status line fast. "" when dir is not in a repository.
func Branch(dir string) string {
	for d := dir; d != ""; d = filepath.Dir(d) {
		g := filepath.Join(d, ".git")
		info, err := os.Stat(g)
		if err == nil {
			if !info.IsDir() { // a worktree or submodule: .git is a file naming the real directory
				b, err := os.ReadFile(g)
				if err != nil {
					return ""
				}
				g = strings.TrimSpace(strings.TrimPrefix(string(b), "gitdir:"))
				if !filepath.IsAbs(g) {
					g = filepath.Join(d, g)
				}
			}
			head, err := os.ReadFile(filepath.Join(g, "HEAD"))
			if err != nil {
				return ""
			}
			h := strings.TrimSpace(string(head))
			if ref, ok := strings.CutPrefix(h, "ref: refs/heads/"); ok {
				return ref
			}
			if len(h) >= 7 {
				return h[:7]
			}
			return h
		}
		if filepath.Dir(d) == d {
			return ""
		}
	}
	return ""
}
