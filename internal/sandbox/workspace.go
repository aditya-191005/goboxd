package sandbox

import (
	"os"
)

func CreateWorkspace() (string, error) {
	err := os.MkdirAll("/var/lib/goboxd", 0777)
	if err != nil {
		return "", err
	}
	return os.MkdirTemp("/var/lib/goboxd", "goboxd-*")
}

func CleanupWorkspace(workspace string) {
	_ = os.RemoveAll(workspace)
}
