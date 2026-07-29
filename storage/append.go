package storage

import (
	"os"
	"path/filepath"
)

func Append(command string) error {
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

	defer file.Close()

	_, err = file.WriteString(command + "\n")
	return err
}
