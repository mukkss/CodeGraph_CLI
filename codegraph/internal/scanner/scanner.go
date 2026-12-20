package scanner

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/config"
	"github.com/mukkss/CodeGraph_CLI/codegraph/internal/models"
)

func Scan(root string) ([]models.FileRecord, error) {
	var files []models.FileRecord

	// Load runtime config
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}

	// Build ignore lookup map
	ignored := map[string]bool{}
	for _, item := range cfg.Ignore {
		ignored[item] = true
	}

	// Restrict to configured languages when the list is set
	var allowedLangs map[string]bool
	if len(cfg.Languages) > 0 {
		allowedLangs = map[string]bool{}
		for _, lang := range cfg.Languages {
			allowedLangs[lang] = true
		}
	}

	err = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}

		name := info.Name()

		// Skip ignored directories below the root. The root itself is the
		// directory the user asked to scan, so its name is never ignored.
		if info.IsDir() && path != root && ignored[name] {
			return filepath.SkipDir
		}

		if info.IsDir() {
			return nil
		}

		lang := detectLanguage(path)
		if lang == "" {
			return nil
		}
		if allowedLangs != nil && !allowedLangs[lang] {
			return nil
		}

		hash, err := fileHash(path)
		if err != nil {
			return nil
		}

		files = append(files, models.FileRecord{
			Path:     path,
			Language: lang,
			Hash:     hash,
		})

		return nil
	})

	return files, err
}

// extToLang maps file extensions to language identifiers.
var extToLang = map[string]string{
	".go":   "go",
	".py":   "python",
	".js":   "javascript",
	".jsx":  "javascript",
	".mjs":  "javascript",
	".ts":   "typescript",
	".tsx":  "typescript",
	".java": "java",
	".rs":   "rust",
	".c":    "c",
	".h":    "c",
	".cpp":  "cpp",
	".cc":   "cpp",
	".cxx":  "cpp",
	".hpp":  "cpp",
	".cs":   "csharp",
	".rb":   "ruby",
	".kt":   "kotlin",
	".php":  "php",
}

// Extensions returns a copy of the extension -> language map that decides
// which files are parsed. Keys include the leading dot and are lowercase.
func Extensions() map[string]string {
	out := make(map[string]string, len(extToLang))
	for ext, lang := range extToLang {
		out[ext] = lang
	}
	return out
}

func detectLanguage(path string) string {
	return extToLang[strings.ToLower(filepath.Ext(path))]
}

func fileHash(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := sha256.New()

	_, err = io.Copy(h, f)
	if err != nil {
		return "", err
	}

	return hex.EncodeToString(h.Sum(nil)), nil
}
