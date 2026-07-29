package storage

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"redis-lite/data"
)

var storageMu sync.Mutex

func WriteSnapshot(snapshot map[string]data.Entry) (err error) {
	storageMu.Lock()
	defer storageMu.Unlock()

	snapshotPath := filepath.Join(storageDir, snapshotFile)
	file, err := os.OpenFile(snapshotPath, os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}

	defer func() {
		if closeErr := file.Close(); closeErr != nil && err == nil {
			err = closeErr
		}
	}()

	fmt.Printf("Writing %d lines to snapshot file...\n", len(snapshot))
	for key, entry := range snapshot {
		if entry.ExpiresAt != nil && time.Now().After(*entry.ExpiresAt) {
			continue
		}

		_, err = file.WriteString(key + " " + entry.Value + "\n")
		if err != nil {
			return err
		}
	}

	fmt.Println("Finished writing to snapshot file")
	return nil
}

func LoadSnapshot() (map[string]data.Entry, error) {
	snapshotPath := filepath.Join(storageDir, snapshotFile)
	snapshot := make(map[string]data.Entry)

	file, err := os.Open(snapshotPath)
	if err != nil {
		return snapshot, err
	}

	defer func() {
		_ = file.Close()
	}()

	scanner := bufio.NewScanner(file)

	fmt.Println("Loading snapshot...")
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if line == "" {
			continue
		}

		args := strings.Split(line, " ")

		if len(args) != 2 {
			return snapshot, fmt.Errorf("invalid snapshot line: %q", scanner.Text())
		}

		snapshot[args[0]] = data.Entry{
			Value: args[1],
		}
	}

	if err := scanner.Err(); err != nil {
		return snapshot, err
	}

	fmt.Printf("Snapshot loaded. Restored %d entries\n", len(snapshot))
	return snapshot, nil
}

func TakeSnapshot(db *data.Database) error {
	snapshot := db.Snapshot()

	err := WriteSnapshot(snapshot)
	if err != nil {
		return err
	}

	return ResetAOF()
}
