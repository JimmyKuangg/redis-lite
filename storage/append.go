package storage

import (
	"os"
	"path/filepath"
)

func Append(command string) (err error) {
	storageMu.Lock()
	defer storageMu.Unlock()

	aofPath := filepath.Join(storageDir, aofFile)

	file, err := os.OpenFile(
		aofPath,
		os.O_APPEND|os.O_WRONLY,
		0o644,
	)
	if err != nil {
		return err
	}

	defer func() {
		if closeErr := file.Close(); closeErr != nil && err == nil {
			err = closeErr
		}
	}()

	_, err = file.WriteString(command + "\n")
	return err
}
