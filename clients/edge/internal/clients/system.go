package clients

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/cli/browser"
)

const rules = ".skills/rules.yaml"

func Platform() string {
	if runtime.GOOS == "darwin" {
		return "macos"
	}
	return runtime.GOOS
}

func Browse(url string) error {
	return browser.OpenURL(url)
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

func Rules(directory string) ([]byte, error) {
	for directory != "" {
		data, err := os.ReadFile(filepath.Join(directory, rules))
		if !errors.Is(err, fs.ErrNotExist) {
			return data, err
		}
		parent := filepath.Dir(directory)
		if parent == directory {
			break
		}
		directory = parent
	}
	return nil, nil
}
