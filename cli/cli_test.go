package cli

import (
	"strings"
	"testing"
)

func TestHelpDoesNotLeakThePassword(t *testing.T) {
	t.Setenv("GOBOX_PASSWORD", "hunter2")

	for _, args := range [][]string{
		{"GO-BOX", "--help"},
		{"GO-BOX", "--ip", "192.0.2.1", "livebox", "--help"},
		{"GO-BOX", "--password", "hunter2", "--help"},
	} {
		var out strings.Builder
		app := newApp("test")
		app.Writer, app.ErrWriter = &out, &out
		if err := app.Run(t.Context(), args); err != nil {
			t.Errorf("%v: unexpected error: %v", args, err)
		}
		if strings.Contains(out.String(), "hunter2") {
			t.Errorf("%v: the help contains the password:\n%s", args, out.String())
		}
	}
}

func TestIPIsRequired(t *testing.T) {
	var out strings.Builder
	app := newApp("test")
	app.Writer, app.ErrWriter = &out, &out
	if err := app.Run(t.Context(), []string{"GO-BOX", "livebox"}); err == nil || !strings.Contains(err.Error(), "ip") {
		t.Errorf("got error %v, want one about the missing --ip flag", err)
	}
}
