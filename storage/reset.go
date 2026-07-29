package storage

import (
	"os"
	"path/filepath"
)

func ResetAOF() (err error) {
	storageMu.Lock()
	defer storageMu.Unlock()

	aofPath := filepath.Join(storageDir, aofFile)
	file, err := os.OpenFile(aofPath, os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}

	defer func() {
		if closeErr := file.Close(); closeErr != nil && err == nil {
			err = closeErr
		}
	}()

	return nil
}
