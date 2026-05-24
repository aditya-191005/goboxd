package sandbox

import "os"

func CleanupWorkspace(path string) error {
	return os.RemoveAll(path)
}