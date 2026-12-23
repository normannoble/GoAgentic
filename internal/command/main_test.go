package command

import (
	"os"
	"testing"
)

// Tests that do not set it themselves must not see the Herdr app terminal
// they happen to run in: inside the app every Start would pick the app.
func TestMain(m *testing.M) {
	os.Unsetenv("HC_TERMINAL_ID")
	os.Exit(m.Run())
}
