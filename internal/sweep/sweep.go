package sweep

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/mschulkind-oss/swarf/internal/console"
	"github.com/mschulkind-oss/swarf/internal/exclude"
	"github.com/mschulkind-oss/swarf/internal/gitexec"
	"github.com/mschulkind-oss/swarf/internal/link"
	"github.com/mschulkind-oss/swarf/internal/paths"
)

var (
	ErrNoProject = errors.New("not inside a swarf project — run 'swarf init' first")
	ErrNoLinks   = errors.New("swarf links/ does not exist — run 'swarf init' first")
)

func Run(filePaths []string, hostRoot string) error {
	if hostRoot == "" {
		hostRoot = paths.FindHostRoot("")
	}
	if hostRoot == "" {
		return ErrNoProject
	}
	ld := paths.LinksDir(hostRoot)
	if !paths.IsDir(ld) {
		return ErrNoLinks
	}

	var swept []string
	for _, p := range filePaths {
		if rel, ok := sweepOne(p, hostRoot, ld); ok {
			swept = append(swept, rel)
		}
	}

	if len(swept) > 0 {
		exclude.AddLinkedExcludes(hostRoot, swept)
	}
	return nil
}

func sweepOne(pathStr, hostRoot, linksDir string) (string, bool) {
	source := pathStr
	if !filepath.IsAbs(source) {
		cwd, _ := os.Getwd()
		source = filepath.Join(cwd, source)
	}

	// Check symlink before resolving
	if fi, err := os.Lstat(source); err == nil && fi.Mode()&os.ModeSymlink != 0 {
		rel, _ := filepath.Rel(hostRoot, source)
		console.Warn(fmt.Sprintf("%s is already a symlink, skipping.", rel))
		return "", false
	}

	// Check if inside swarf dir BEFORE resolving
	if rel, err := filepath.Rel(hostRoot, source); err == nil {
		for _, part := range strings.Split(rel, string(filepath.Separator)) {
			if part == paths.SwarfDirName {
				console.Error(fmt.Sprintf("%s is already inside %s/.", pathStr, paths.SwarfDirName))
				return "", false
			}
		}
	}

	resolved, err := filepath.EvalSymlinks(source)
	if err == nil {
		source = resolved
	}

	resolvedRoot := hostRoot
	if rr, err := filepath.EvalSymlinks(hostRoot); err == nil {
		resolvedRoot = rr
	}
	rel, err := filepath.Rel(resolvedRoot, source)
	if err != nil || strings.HasPrefix(rel, "..") {
		console.Error(fmt.Sprintf("%s is not inside the project root.", pathStr))
		return "", false
	}

	if _, err := os.Stat(source); os.IsNotExist(err) {
		console.Error(fmt.Sprintf("%s does not exist.", pathStr))
		return "", false
	}

	// Refuse to sweep a file that git is tracking — the symlink replacement
	// would be gitignored, silently removing the file from the repo.
	if gitexec.IsTracked(hostRoot, rel) {
		console.Error(fmt.Sprintf("%s is tracked by git. Run 'git rm --cached %s' first, then re-run sweep.", rel, rel))
		return "", false
	}

	dest := filepath.Join(linksDir, rel)
	if _, err := os.Stat(dest); err == nil {
		// .links/ entry exists. If the host path is a regular file (clobbered
		// symlink), heal it instead of skipping.
		if fi, lErr := os.Lstat(source); lErr == nil && fi.Mode()&os.ModeSymlink == 0 {
			result, _ := link.RunWithFix(hostRoot, false, true)
			if len(result.Healed) > 0 {
				return rel, true
			}
		}
		console.Warn(fmt.Sprintf("%s already exists in %s/.links/, skipping.", rel, paths.SwarfDirName))
		return "", false
	}

	os.MkdirAll(filepath.Dir(dest), 0o755)
	if err := os.Rename(source, dest); err != nil {
		console.Error(fmt.Sprintf("Failed to move %s: %v", rel, err))
		return "", false
	}
	relTarget, err := filepath.Rel(filepath.Dir(source), dest)
	if err != nil {
		relTarget = dest // fallback to absolute
	}
	if err := os.Symlink(relTarget, source); err != nil {
		console.Error(fmt.Sprintf("Failed to create symlink for %s: %v", rel, err))
		return "", false
	}
	console.Infof("  swept %s", rel)
	return rel, true
}
