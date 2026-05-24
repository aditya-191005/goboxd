package sandbox

import (
	"os"
)

func CreateWorkspace() (string, error) {
	return os.MkdirTemp("", "goboxd-*")
}