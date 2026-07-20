package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// ParseGoWork parses a go.work file and returns a list of absolute paths to the local modules.
func ParseGoWork(goWorkPath string) ([]string, error) {
	content, err := os.ReadFile(goWorkPath)
	if err != nil {
		return nil, err
	}

	workDir := filepath.Dir(goWorkPath)
	var modules []string
	lines := strings.Split(string(content), "\n")
	inUseBlock := false

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}

		if strings.HasPrefix(line, "use (") {
			inUseBlock = true
			continue
		}
		if inUseBlock && line == ")" {
			inUseBlock = false
			continue
		}

		if inUseBlock {
			path := strings.Trim(line, `"'`)
			absPath := filepath.Join(workDir, path)
			modules = append(modules, absPath)
		} else if strings.HasPrefix(line, "use ") {
			path := strings.TrimSpace(strings.TrimPrefix(line, "use"))
			path = strings.Trim(path, `"'`)
			absPath := filepath.Join(workDir, path)
			modules = append(modules, absPath)
		}
	}

	return modules, nil
}

// HashFile computes the SHA256 hash of a file.
func HashFile(filePath string) (string, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// GetModuleFiles returns all Go files in a module directory recursively, excluding vendor and hidden directories.
func GetModuleFiles(modulePath string) ([]string, error) {
	var files []string
	err := filepath.Walk(modulePath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			name := info.Name()
			if name == "vendor" || strings.HasPrefix(name, ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(info.Name(), ".go") {
			files = append(files, path)
		}
		return nil
	})
	return files, err
}

// ComputeCacheKey computes a cache key for a target package, incorporating local workspace dependencies.
func ComputeCacheKey(targetPkgPath string, goWorkPath string) (string, error) {
	hash := sha256.New()

	// 1. Hash target package files
	targetFiles, err := GetModuleFiles(targetPkgPath)
	if err != nil {
		return "", err
	}
	for _, file := range targetFiles {
		fileHash, err := HashFile(file)
		if err != nil {
			return "", err
		}
		hash.Write([]byte(fileHash))
	}

	// 2. If go.work exists, find local workspace modules and hash their files as well
	if goWorkPath != "" {
		if _, err := os.Stat(goWorkPath); err == nil {
			localModules, err := ParseGoWork(goWorkPath)
			if err == nil {
				for _, modPath := range localModules {
					// Skip the target package itself since it's already hashed
					if modPath == targetPkgPath {
						continue
					}
					modFiles, err := GetModuleFiles(modPath)
					if err != nil {
						continue
					}
					for _, file := range modFiles {
						fileHash, err := HashFile(file)
						if err != nil {
							continue
						}
						hash.Write([]byte(fileHash))
					}
				}
			}
		}
	}

	return hex.EncodeToString(hash.Sum(nil)), nil
}

func main() {
	// Find go.work in current or parent directories
	goWorkPath := ""
	currentDir, err := os.Getwd()
	if err == nil {
		for {
			candidate := filepath.Join(currentDir, "go.work")
			if _, err := os.Stat(candidate); err == nil {
				goWorkPath = candidate
				break
			}
			parent := filepath.Dir(currentDir)
			if parent == currentDir {
				break
			}
			currentDir = parent
		}
	}

	// Compute and print cache key for the current directory
	key, err := ComputeCacheKey(".", goWorkPath)
	if err != nil {
		fmt.Printf("Error computing cache key: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(key)
}
