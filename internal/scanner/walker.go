package scanner

import (
	"os"
	"path/filepath"
	"strings"
)

// Walker walks directories respecting include/exclude patterns
type Walker struct {
	includePaths    []string
	excludePatterns []string
}

// NewWalker creates a new directory walker
func NewWalker(includePaths, excludePatterns []string) *Walker {
	return &Walker{
		includePaths:    includePaths,
		excludePatterns: excludePatterns,
	}
}

// WalkFunc is called for each file found
type WalkFunc func(path string, info os.FileInfo) error

// Walk walks all included paths, calling fn for each file
func (w *Walker) Walk(fn WalkFunc) error {
	for _, root := range w.includePaths {
		// Expand ~ to home directory
		if strings.HasPrefix(root, "~/") {
			home, err := os.UserHomeDir()
			if err != nil {
				return err
			}
			root = filepath.Join(home, root[2:])
		}

		err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				// Skip inaccessible files/directories
				return nil
			}

			// Check if path should be excluded
			if w.shouldExclude(path, info.IsDir()) {
				if info.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}

			// Skip directories themselves, only process files
			if info.IsDir() {
				return nil
			}

			// Skip symlinks
			if info.Mode()&os.ModeSymlink != 0 {
				return nil
			}

			return fn(path, info)
		})

		if err != nil {
			return err
		}
	}

	return nil
}

// shouldExclude checks if a path matches any exclude pattern
func (w *Walker) shouldExclude(path string, isDir bool) bool {
	for _, pattern := range w.excludePatterns {
		if matchPattern(path, pattern, isDir) {
			return true
		}
	}
	return false
}

// matchPattern checks if a path matches a glob-like pattern
func matchPattern(path, pattern string, isDir bool) bool {
	// Handle ** patterns (match any number of directories)
	if strings.HasPrefix(pattern, "**/") {
		suffix := pattern[3:]
		// Check if any path component matches
		parts := strings.Split(path, string(os.PathSeparator))
		for i := range parts {
			subpath := filepath.Join(parts[i:]...)
			if matched, _ := filepath.Match(suffix, subpath); matched {
				return true
			}
			// Also check just the last component
			if matched, _ := filepath.Match(suffix, parts[len(parts)-1]); matched {
				return true
			}
		}
		// Also check direct match with the base name
		base := filepath.Base(path)
		if matched, _ := filepath.Match(suffix, base); matched {
			return true
		}
		return false
	}

	// Handle patterns ending with /
	if strings.HasSuffix(pattern, "/") {
		if !isDir {
			return false
		}
		pattern = pattern[:len(pattern)-1]
	}

	// Direct match
	if matched, _ := filepath.Match(pattern, filepath.Base(path)); matched {
		return true
	}

	// Full path match
	if matched, _ := filepath.Match(pattern, path); matched {
		return true
	}

	return false
}

// CountFiles counts the total number of files that would be walked
func (w *Walker) CountFiles() (int64, error) {
	var count int64
	err := w.Walk(func(path string, info os.FileInfo) error {
		count++
		return nil
	})
	return count, err
}
