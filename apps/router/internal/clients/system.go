package clients

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

const rules = ".skills/rules.yaml"

func Platform() string {
	if runtime.GOOS == "darwin" {
		return "macos"
	}
	return runtime.GOOS
}

func Available(commands []string) []string {
	found := []string{}
	for _, command := range commands {
		if _, err := exec.LookPath(command); err == nil {
			found = append(found, command)
		}
	}
	return found
}

func Rules(dir string) ([]byte, error) {
	for dir != "" {
		data, err := os.ReadFile(filepath.Join(dir, rules))
		if !errors.Is(err, fs.ErrNotExist) {
			return data, err
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return nil, nil
}
