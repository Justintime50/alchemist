package brew

import (
	"os"
	"os/exec"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

// runUpdate runs Update in a subprocess so tests can observe its exit code, returning the output, exit code, and recorded brew calls
func runUpdate(t *testing.T, greedy bool, failOn ...string) (string, int, []string) {
	t.Helper()
	calls := fakeBrew(t, failOn...)
	cmd := exec.Command(os.Args[0], "-test.run=TestUpdateProcess")
	cmd.Env = append(os.Environ(), "ALCHEMIST_UPDATE_PROCESS=1")
	if greedy {
		cmd.Env = append(cmd.Env, "ALCHEMIST_UPDATE_GREEDY=1")
	}
	out, err := cmd.CombinedOutput()
	code := 0
	if exitErr, ok := err.(*exec.ExitError); ok {
		code = exitErr.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	recorded, _ := os.ReadFile(calls)
	return string(out), code, strings.Split(strings.TrimSpace(string(recorded)), "\n")
}

func TestUpdateProcess(t *testing.T) {
	if os.Getenv("ALCHEMIST_UPDATE_PROCESS") != "1" {
		return
	}
	execCommand = fakeExecCommand
	Update(os.Getenv("ALCHEMIST_UPDATE_GREEDY") == "1")
}

func TestUpdate(t *testing.T) {
	out, code, calls := runUpdate(t, false)
	if code != 0 {
		t.Errorf("Update exited with %d, wanted 0. Output: %s", code, out)
	}
	if !strings.Contains(out, "Alchemist is finished updating brew!") {
		t.Errorf("Update did not report finishing, got: %s", out)
	}
	wanted := []string{"update", "upgrade", "upgrade --cask", "cleanup", "doctor"}
	if runtime.GOOS != "darwin" {
		wanted = []string{"update", "upgrade", "cleanup", "doctor"}
	}
	if !reflect.DeepEqual(calls, wanted) {
		t.Errorf("Update ran %v, wanted %v", calls, wanted)
	}
}

func TestUpdateGreedy(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("casks are only upgraded on macOS")
	}
	_, code, calls := runUpdate(t, true)
	if code != 0 {
		t.Errorf("Update exited with %d, wanted 0", code)
	}
	if !reflect.DeepEqual(calls, []string{"update", "upgrade", "upgrade --cask --greedy", "cleanup", "doctor"}) {
		t.Errorf("Update ran %v, wanted a greedy cask upgrade", calls)
	}
}

func TestUpdateDoctorFailure(t *testing.T) {
	out, code, _ := runUpdate(t, false, "doctor")
	if code != 1 {
		t.Errorf("Update exited with %d when brew doctor failed, wanted 1. Output: %s", code, out)
	}
	if !strings.Contains(out, "Alchemist could not doctor brew") {
		t.Errorf("Update did not report the brew doctor failure, got: %s", out)
	}
}

func TestUpdateFailure(t *testing.T) {
	out, code, calls := runUpdate(t, false, "update")
	if code != 1 {
		t.Errorf("Update exited with %d when brew update failed, wanted 1. Output: %s", code, out)
	}
	if !reflect.DeepEqual(calls, []string{"update"}) {
		t.Errorf("Update kept running after brew update failed, ran %v", calls)
	}
}
