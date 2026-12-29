package general

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/justintime50/mockcmd"
)

func TestSetupDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	setupDir := SetupDir("mock-directory")
	wanted := filepath.Join(home, "alchemist", "mock-directory")
	if setupDir != wanted {
		t.Errorf("SetupDir did not build the app path inside the home directory, got: %s, wanted: %s", setupDir, wanted)
	}
	if info, err := os.Stat(setupDir); err != nil || !info.IsDir() {
		t.Errorf("SetupDir did not create the directory %s: %v", setupDir, err)
	}
}

func TestRunCommandSuccess(t *testing.T) {
	stdout, err := RunCommand(mockcmd.MockExecSuccess, "mock-command", []string{"mock", "args"})
	mockcmd.Success(t, stdout, err)
}

func TestRunCommandFailure(t *testing.T) {
	_, err := RunCommand(mockcmd.MockExecFailure, "mock-command", []string{"mock", "args"})
	mockcmd.Fail(t, err)
}

// The following two functions are required by `mockcmd` for all mocked cmd tests
func TestMockProcessSuccess(t *testing.T) {
	if os.Getenv("GO_TEST_PROCESS") != "1" {
		return
	}
	_, _ = os.Stdout.WriteString("mocked Stdout")
	os.Exit(0)
}

func TestMockProcessFailure(t *testing.T) {
	if os.Getenv("GO_TEST_PROCESS") != "1" {
		return
	}
	os.Exit(1)
}
