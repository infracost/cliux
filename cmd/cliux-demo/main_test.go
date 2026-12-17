package main

import (
	"context"
	"testing"

	"github.com/infracost/cliux/prompt"
	"github.com/stretchr/testify/assert"
)

// Every demo's play script answers its prompts. Spinners are left out: they
// only sleep.
func TestPlayScriptsAnswerEveryPrompt(t *testing.T) {
	for _, d := range demos() {
		if d.name == "Spinner" {
			continue
		}
		t.Run(d.name, func(t *testing.T) {
			assert.NoError(t, d.run(context.Background(), true))
		})
	}
}

func TestNoTerminal(t *testing.T) {
	assert.ErrorIs(t, run(context.Background(), "", false), prompt.ErrNotInteractive)
}
