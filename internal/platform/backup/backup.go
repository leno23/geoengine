package backup

import (
	"io"
	"os"
	"path/filepath"
)

type BackupManager struct {
	dataDir string
}

func NewBackupManager(dataDir string) *BackupManager {
	return &BackupManager{dataDir: dataDir}
}

func (bm *BackupManager) Backup(dest string) error {
	src, err := os.Open(bm.dataDir)
	if err != nil {
		return err
	}
	defer src.Close()

	dst, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer dst.Close()

	_, err = io.Copy(dst, src)
	return err
}

func (bm *BackupManager) Restore(src string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(bm.dataDir, "restored.db"), data, 0644)
}
