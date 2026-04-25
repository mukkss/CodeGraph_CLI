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

func detectLanguage(path string) string {
	ext := strings.ToLower(filepath.Ext(path))

	switch ext {
	case ".go":
		return "go"
	case ".py":
		return "python"
	case ".js":
		return "javascript"
	case ".ts":
		return "typescript"
	case ".java":
		return "java"
	default:
		return ""
	}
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