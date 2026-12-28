package updater

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// TestMain lets the test binary stand in for a running ftm.
func TestMain(m *testing.M) {
	if os.Getenv("FTM_TEST_STAY_OPEN") != "" {
		time.Sleep(time.Minute)
		return
	}
	os.Exit(m.Run())
}

func TestApplyUpdateReplacesARunningProgram(t *testing.T) {
	dir := t.TempDir()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	program, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	execPath := filepath.Join(dir, "ftm.exe")
	if err := os.WriteFile(execPath, program, 0o755); err != nil {
		t.Fatal(err)
	}
	running := exec.Command(execPath)
	running.Env = append(os.Environ(), "FTM_TEST_STAY_OPEN=1")
	if err := running.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = running.Process.Kill()
		_ = running.Wait()
	}()

	tmpPath := filepath.Join(dir, "ftm-update-1.tmp")
	if err := os.WriteFile(tmpPath, []byte("new"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := applyUpdate(execPath, tmpPath); err != nil {
		t.Fatal(err)
	}

	if got, err := os.ReadFile(execPath); err != nil || string(got) != "new" {
		t.Errorf("after the update the program holds %d bytes, %v; want the new one", len(got), err)
	}
	if _, err := os.Stat(tmpPath); !os.IsNotExist(err) {
		t.Errorf("the download is still there: %v", err)
	}
}

func TestApplyUpdateKeepsTheProgramWhenTheDownloadIsGone(t *testing.T) {
	execPath := filepath.Join(t.TempDir(), "ftm")
	if err := os.WriteFile(execPath, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := applyUpdate(execPath, execPath+".tmp"); err == nil {
		t.Fatal("applyUpdate succeeded without a download")
	}
	if got, _ := os.ReadFile(execPath); string(got) != "old" {
		t.Errorf("program = %q, want the old one", got)
	}
}
