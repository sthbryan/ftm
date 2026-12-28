package updater

import (
	"os"
	"os/exec"
	"runtime"
)

// applyUpdate puts the download where the running binary is. Windows won't
// overwrite or delete a running program but does let it be renamed, so the old
// one steps aside first and the next start already runs the new one.
func applyUpdate(execPath, tmpPath string) error {
	if err := os.Chmod(tmpPath, 0755); err != nil {
		os.Remove(tmpPath)
		return err
	}

	oldPath := execPath + ".old"
	_ = os.Remove(oldPath)
	if err := os.Rename(execPath, oldPath); err != nil {
		os.Remove(tmpPath)
		return err
	}
	if err := os.Rename(tmpPath, execPath); err != nil {
		_ = os.Rename(oldPath, execPath)
		os.Remove(tmpPath)
		return err
	}

	// On Windows the old one is still running; RemoveReplaced gets it later.
	_ = os.Remove(oldPath)

	if runtime.GOOS == "darwin" {
		_ = exec.Command("xattr", "-d", "com.apple.quarantine", execPath).Run()
	}
	return nil
}

// RemoveReplaced deletes the version an update left behind on Windows, where a
// program can't delete itself while it runs.
func RemoveReplaced() {
	if runtime.GOOS != "windows" {
		return
	}
	if execPath, err := os.Executable(); err == nil {
		_ = os.Remove(execPath + ".old")
	}
}
