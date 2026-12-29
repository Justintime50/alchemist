package brew

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// fakeBrew replaces execCommand with a fake brew that records each call and fails the subcommands named in failOn
func fakeBrew(t *testing.T, failOn ...string) string {
	t.Helper()
	home := t.TempDir()
	setenv(t, "HOME", home)
	setenv(t, "USERPROFILE", home)
	calls := home + "/brew-calls.log"
	setenv(t, "ALCHEMIST_FAKE_CALLS", calls)
	setenv(t, "ALCHEMIST_FAKE_FAIL", strings.Join(failOn, ","))
	original := execCommand
	execCommand = fakeExecCommand
	t.Cleanup(func() { execCommand = original })
	return calls
}

func fakeExecCommand(command string, args ...string) *exec.Cmd {
	cs := append([]string{"-test.run=TestFakeBrewProcess", "--", command}, args...)
	cmd := exec.Command(os.Args[0], cs...)
	cmd.Env = append(os.Environ(), "ALCHEMIST_FAKE_PROCESS=1")
	return cmd
}

func TestFakeBrewProcess(t *testing.T) {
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
	f, err := os.OpenFile(os.Getenv("ALCHEMIST_FAKE_CALLS"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		os.Exit(2)
	}
	_, _ = fmt.Fprintln(f, call)
	_ = f.Close()
	for _, fail := range strings.Split(os.Getenv("ALCHEMIST_FAKE_FAIL"), ",") {
		if fail != "" && call == fail {
			fmt.Fprintf(os.Stderr, "fake brew %s failed", call)
			os.Exit(1)
		}
	}
	fmt.Println("fake brew", call)
	os.Exit(0)
}

// setenv sets an environment variable for the test and restores it afterwards (t.Setenv needs Go 1.17)
func setenv(t *testing.T, key string, value string) {
	t.Helper()
	original, ok := os.LookupEnv(key)
	_ = os.Setenv(key, value)
	t.Cleanup(func() {
		if ok {
			_ = os.Setenv(key, original)
		} else {
			_ = os.Unsetenv(key)
		}
	})
}
