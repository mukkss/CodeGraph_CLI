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

	err = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}

		name := info.Name()

		// Skip ignored directories
		if info.IsDir() && ignored[name] {
			return filepath.SkipDir
		}

		if info.IsDir() {
			return nil
		}

		lang := detectLanguage(path)
		if lang == "" {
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