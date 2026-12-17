package spinner_test

import (
	"context"
	"errors"
	"testing"

	"github.com/infracost/cliux/spinner"
	"github.com/stretchr/testify/assert"
)

// Tests run with stderr not a terminal: the work runs and nothing draws.
func TestNoTerminalRunsTheWork(t *testing.T) {
	ran := false
	err := spinner.Spinner{Title: "Working", Done: "Done"}.Run(context.Background(), func(ctx context.Context) error {
		ran = true
		spinner.SetTitle(ctx, "still working")
		return nil
	})
	assert.NoError(t, err)
	assert.True(t, ran)

	boom := errors.New("boom")
	err = spinner.Spinner{Title: "Working"}.Run(context.Background(), func(context.Context) error { return boom })
	assert.ErrorIs(t, err, boom)
}

func TestSetTitleOutsideASpinner(t *testing.T) {
	spinner.SetTitle(context.Background(), "nothing happens")
}
