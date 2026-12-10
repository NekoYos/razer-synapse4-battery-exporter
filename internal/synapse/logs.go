package synapse

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

const defaultLogGlob = `Razer\RazerAppEngine\User Data\Logs\systray_systrayv*.log`

func DefaultLogPath() (string, error) {
	paths, err := DefaultLogPaths()
	if err != nil {
		return "", err
	}
	return paths[0], nil
}

func DefaultLogPaths() ([]string, error) {
	localAppData := os.Getenv("LOCALAPPDATA")
	if localAppData == "" {
		return nil, errors.New("LOCALAPPDATA is not set")
	}

	pattern := filepath.Join(localAppData, defaultLogGlob)
	matches, err := matchingLogs(pattern)
	if err != nil {
		return nil, err
	}
	if len(matches) == 0 {
		return nil, fmt.Errorf("no Razer Synapse systray logs found at %s", pattern)
	}
	return matches, nil
}

func matchingLogs(pattern string) ([]string, error) {
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return nil, err
	}
	sort.Slice(matches, func(i, j int) bool {
		left, leftErr := os.Stat(matches[i])
		right, rightErr := os.Stat(matches[j])
		if leftErr != nil || rightErr != nil || left.ModTime().Equal(right.ModTime()) {
			return matches[i] < matches[j]
		}
		return left.ModTime().After(right.ModTime())
	})

	return matches, nil
}
