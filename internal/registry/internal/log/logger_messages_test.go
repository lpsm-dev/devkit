package log

import (
	"bytes"
	"strings"
	"testing"
)

func TestInfoPreservesLiteralPercentSigns(t *testing.T) {
	var output bytes.Buffer
	previous := logger.Out
	t.Cleanup(func() { logger.SetOutput(previous) })
	logger.SetOutput(&output)

	message := "registry 95% full, tag %s"
	Info(message)
	if !strings.Contains(output.String(), message) {
		t.Fatalf("expected literal message %q in %q", message, output.String())
	}
}
