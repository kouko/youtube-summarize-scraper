package summarizer

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// AntigravityCLISummarizer invokes the Google Antigravity CLI (`agy`) in
// headless print mode. Prompt is passed via stdin to avoid ARG_MAX limits on
// long transcriptions.
//
// The model field (from config or SummarizeOptions) is passed as --model to agy
// when set. When unset, agy uses its persistent interactive-session model selection.
// The `--model` flag is grounded against agy 1.5.18 (see
// docs/loom/2026-11-25-antigravity-model-config/evidence/acceptance-test-evidence.md).
type AntigravityCLISummarizer struct {
	binaryPath string
	timeout    time.Duration
	model      string
}

func (a *AntigravityCLISummarizer) Summarize(text string, opts SummarizeOptions) (SummarizeResult, error) {
	combinedPrompt := resolvePrompt(text, opts)

	binary := a.binaryPath
	if binary == "" {
		var err error
		binary, err = exec.LookPath("agy")
		if err != nil {
			return SummarizeResult{}, fmt.Errorf("antigravity-cli: binary not found in PATH: %w", err)
		}
	}

	timeout := a.timeout
	if timeout == 0 {
		timeout = 15 * time.Minute
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	// Build agy CLI args. When a model is configured (either from struct field
	// or from SummarizeOptions), pass --model <value>; otherwise omit the flag
	// so agy uses its persistent interactive-session model selection.
	// opts.Model overrides struct field, mirroring claude-code/gemini-cli pattern.
	args := []string{"--print-timeout", timeout.String()}
	model := a.model
	if opts.Model != "" {
		model = opts.Model
	}
	if model != "" {
		args = append(args, "--model", model)
	}

	// Use stdin pipe for prompt content to avoid OS ARG_MAX limits on long transcripts.
	// agy automatically reads from stdin in print mode when no -p/--print flag is
	// provided and stdin is not a TTY.
	// --print-timeout bounds the headless wait (agy default is 5m).
	cmd := exec.CommandContext(ctx, binary, args...)
	detachFromTerminal(cmd)

	var stdout, stderr bytes.Buffer
	cmd.Stdin = strings.NewReader(combinedPrompt)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		combined := stderr.String() + "\n" + stdout.String()
		baseErr := fmt.Errorf("antigravity-cli: execution failed: %w\nstderr: %s", err, stderr.String())
		if qe := quotaErrorFrom("antigravity-cli", baseErr, 0, combined, "", time.Now()); qe != nil {
			return SummarizeResult{}, qe
		}
		return SummarizeResult{}, baseErr
	}

	return SummarizeResult{
		Text:     StripThinkingTags(strings.TrimSpace(stdout.String())),
		Provider: "antigravity-cli",
		Model:    model,
	}, nil
}
