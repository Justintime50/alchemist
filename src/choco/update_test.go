package choco

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func fakeExecCommand(command string, args ...string) *exec.Cmd {
	cs := append([]string{"-test.run=TestFakeChocoProcess", "--", command}, args...)
	cmd := exec.Command(os.Args[0], cs...)
	cmd.Env = append(os.Environ(), "ALCHEMIST_FAKE_PROCESS=1")
	return cmd
}

func TestFakeChocoProcess(t *testing.T) {
	if os.Getenv("ALCHEMIST_FAKE_PROCESS") != "1" {
		return
	}
	args := os.Args
	for i, arg := range args {
		if arg == "--" {
			args = args[i+1:]
			break
		}
	}
	call := strings.Join(args[1:], " ")
	_ = os.WriteFile(os.Getenv("ALCHEMIST_FAKE_CALLS"), []byte(call+"\n"), 0o644)
	if os.Getenv("ALCHEMIST_FAKE_FAIL") == "1" {
		fmt.Fprintln(os.Stderr, "fake choco failed")
		os.Exit(1)
	}
	fmt.Println("fake choco", call)
	os.Exit(0)
}

// runUpdate runs Update in a subprocess so tests can observe its exit code, returning the output, exit code, and recorded choco call
func runUpdate(t *testing.T, fail bool) (string, int, string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	calls := home + "/choco-calls.log"
	t.Setenv("ALCHEMIST_FAKE_CALLS", calls)
	if fail {
		t.Setenv("ALCHEMIST_FAKE_FAIL", "1")
	}
	cmd := exec.Command(os.Args[0], "-test.run=TestUpdateProcess")
	cmd.Env = append(os.Environ(), "ALCHEMIST_UPDATE_PROCESS=1")
	out, err := cmd.CombinedOutput()
	code := 0
	if exitErr, ok := err.(*exec.ExitError); ok {
		code = exitErr.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	recorded, _ := os.ReadFile(calls)
	return string(out), code, strings.TrimSpace(string(recorded))
}

func TestUpdateProcess(t *testing.T) {
	if os.Getenv("ALCHEMIST_UPDATE_PROCESS") != "1" {
		return
	}
	execCommand = fakeExecCommand
	Update()
}

func TestUpdate(t *testing.T) {
	out, code, call := runUpdate(t, false)
	if code != 0 {
		t.Errorf("Update exited with %d, wanted 0. Output: %s", code, out)
	}
	if !strings.Contains(out, "Alchemist is finished updating choco!") {
		t.Errorf("Update did not report finishing, got: %s", out)
	}
	if call != "upgrade all -y" {
		t.Errorf("Update ran %q, wanted %q", call, "upgrade all -y")
	}
}

func TestUpdateFailure(t *testing.T) {
	out, code, _ := runUpdate(t, true)
	if code != 1 {
		t.Errorf("Update exited with %d when choco failed, wanted 1. Output: %s", code, out)
	}
	if !strings.Contains(out, "Alchemist could not update choco") {
		t.Errorf("Update did not report the choco failure, got: %s", out)
	}
}
