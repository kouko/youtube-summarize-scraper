package summarizer

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestMain lets the test binary double as a fake CLI: when the env flag is set
// it reports whether it is a session leader (sid == pid) and exits, so the
// session test needs no second compiled helper.
func TestMain(m *testing.M) {
	if os.Getenv("YTSS_FAKE_CLI_SID") == "1" {
		sid, err := syscall.Getsid(0)
		fmt.Printf("sid==pid:%v err:%v", err == nil && sid == os.Getpid(), err)
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// writeFakeAgy writes an executable shell script to a temp dir that stands in
// for the real `agy` binary, and returns its path. The script body receives
// the prompt on stdin and may inspect "$@" for the arguments agy was called with.
//
// These fakes exercise the summarizer's own contract (stdin wiring, arg
// construction, thinking-strip, quota mapping). They do NOT exercise real agy's
// flag parser — the `-p /dev/stdin` REQUIRES-a-value behavior and the
// --print-timeout flag name are verified by manual end-to-end runs against
// agy 1.0.3, not by this suite.
func writeFakeAgy(t *testing.T, body string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "agy")
	script := "#!/bin/sh\n" + body
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatalf("write fake agy: %v", err)
	}
	return path
}

func TestAntigravityCLISummarize_StripsThinkingAndSetsProvider(t *testing.T) {
	// Fake agy emits a thinking block plus the real content; the summarizer
	// must strip the <think> block and report provider "antigravity-cli".
	fake := writeFakeAgy(t, "printf '<think>plan</think>\\n## Summary\\nbody\\n'\n")

	s := &AntigravityCLISummarizer{binaryPath: fake, timeout: time.Minute}
	res, err := s.Summarize("transcript text", SummarizeOptions{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Contains(res.Text, "<think>") || strings.Contains(res.Text, "plan") {
		t.Errorf("thinking block not stripped: %q", res.Text)
	}
	if !strings.Contains(res.Text, "## Summary") {
		t.Errorf("content missing: %q", res.Text)
	}
	if res.Provider != "antigravity-cli" {
		t.Errorf("provider = %q, want antigravity-cli", res.Provider)
	}
}

func TestAntigravityCLISummarize_PassesPromptViaStdin(t *testing.T) {
	// Fake agy echoes whatever it reads on stdin; the prompt must arrive there
	// (not as an argv flag) to avoid ARG_MAX limits on long transcripts.
	fake := writeFakeAgy(t, "cat\n")

	s := &AntigravityCLISummarizer{binaryPath: fake, timeout: time.Minute}
	res, err := s.Summarize("UNIQUE_TRANSCRIPT_MARKER", SummarizeOptions{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(res.Text, "UNIQUE_TRANSCRIPT_MARKER") {
		t.Errorf("prompt not passed via stdin: %q", res.Text)
	}
}

func TestAntigravityCLISummarize_ArgsModelFlag(t *testing.T) {
	// When model is NOT set on the summarizer struct or options, no --model flag
	// should be sent; agy uses its persistent interactive-session model.
	fake := writeFakeAgy(t, `printf '%s' "$*"`+"\n")

	s := &AntigravityCLISummarizer{binaryPath: fake, timeout: time.Minute}
	res, err := s.Summarize("x", SummarizeOptions{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(res.Text, "--print-timeout") {
		t.Errorf("missing required --print-timeout flag: %q", res.Text)
	}
	for _, arg := range strings.Fields(res.Text) {
		if arg == "-p" || arg == "--print" {
			t.Errorf("print flag must not be sent when piping to agy: %q", res.Text)
		}
		if arg == "-m" || arg == "--model" {
			t.Errorf("model flag must NOT be sent when config/opts have no model: %q", res.Text)
		}
	}

	// When model IS set on the summarizer struct, --model <value> must be sent
	// and echoed back in the result (SummaryResult.Model feeds the pipeline log).
	s = &AntigravityCLISummarizer{binaryPath: fake, timeout: time.Minute, model: "gemini-4-hydrogen-low"}
	res, err = s.Summarize("x", SummarizeOptions{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Model != "gemini-4-hydrogen-low" {
		t.Errorf("result.Model = %q, want gemini-4-hydrogen-low (feeds pipeline log)", res.Model)
	}
	hasModelFlag := false
	args := strings.Fields(res.Text)
	for i, arg := range args {
		if arg == "--model" {
			hasModelFlag = true
			if i+1 >= len(args) || args[i+1] != "gemini-4-hydrogen-low" {
				t.Errorf("--model value mismatch, got %q", args[i+1:])
			}
		}
	}
	if !hasModelFlag {
		t.Errorf("--model flag not found in args: %q", res.Text)
	}

	// When model is set via SummarizeOptions (pipeline override), it must be sent.
	s = &AntigravityCLISummarizer{binaryPath: fake, timeout: time.Minute, model: "gemini-4-hydrogen-low"}
	res, err = s.Summarize("x", SummarizeOptions{Model: "gemini-4-neon-medium"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	hasModelFlag = false
	args = strings.Fields(res.Text)
	for i, arg := range args {
		if arg == "--model" {
			hasModelFlag = true
			if i+1 >= len(args) || args[i+1] != "gemini-4-neon-medium" {
				t.Errorf("--model value mismatch (opts override), got %q", args[i+1:])
			}
		}
	}
	if !hasModelFlag {
		t.Errorf("--model flag not found in args (opts override): %q", res.Text)
	}
}

func TestAntigravityCLISummarize_QuotaErrorMapped(t *testing.T) {
	// A non-zero exit whose output signals quota exhaustion must surface as a
	// QuotaError so the circuit breaker can skip to the next provider.
	fake := writeFakeAgy(t, "echo 'error: quota exceeded for this week' >&2\nexit 1\n")

	s := &AntigravityCLISummarizer{binaryPath: fake, timeout: time.Minute}
	_, err := s.Summarize("x", SummarizeOptions{})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !IsQuotaError(err) {
		t.Errorf("expected QuotaError, got %T: %v", err, err)
	}
}

func TestAntigravityCLISummarize_NonQuotaErrorNotMisclassified(t *testing.T) {
	// A non-zero exit whose output does NOT signal quota must surface as a
	// plain error, not a QuotaError — otherwise the circuit breaker would
	// wrongly skip the provider on a transient failure.
	fake := writeFakeAgy(t, "echo 'fatal: model gateway unreachable' >&2\nexit 1\n")

	s := &AntigravityCLISummarizer{binaryPath: fake, timeout: time.Minute}
	_, err := s.Summarize("x", SummarizeOptions{})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if IsQuotaError(err) {
		t.Errorf("non-quota failure must not be a QuotaError: %v", err)
	}
}

func TestCLISummarizers_ChildRunsInOwnSession(t *testing.T) {
	// cli-child-runs-in-own-session: a child in its own session has no
	// controlling terminal, so it cannot write terminal queries to /dev/tty.
	// Every CLI provider must detach; the fake is this test binary (see TestMain).
	t.Setenv("YTSS_FAKE_CLI_SID", "1")

	bin := os.Args[0]
	providers := []struct {
		name string
		s    interface {
			Summarize(string, SummarizeOptions) (SummarizeResult, error)
		}
	}{
		{"antigravity", &AntigravityCLISummarizer{binaryPath: bin, timeout: time.Minute}},
		{"claude-code", &ClaudeCodeSummarizer{binaryPath: bin, timeout: time.Minute}},
		{"gemini-cli", &GeminiCLISummarizer{binaryPath: bin, timeout: time.Minute}},
		{"qwen-code", &QwenCodeSummarizer{binaryPath: bin, timeout: time.Minute}},
	}
	for _, p := range providers {
		t.Run(p.name, func(t *testing.T) {
			res, err := p.s.Summarize("x", SummarizeOptions{})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !strings.Contains(res.Text, "sid==pid:true") {
				t.Errorf("child is not a session leader: %q", res.Text)
			}
		})
	}
}

func TestAntigravityCLISummarize_ProviderTimeoutStillKills(t *testing.T) {
	// cli-provider-timeout-still-kills: Setsid must not stop the context
	// deadline from killing the child. `exec` keeps sleep as the direct child
	// so the stdout pipe closes when it is killed.
	fake := writeFakeAgy(t, "exec sleep 30\n")

	s := &AntigravityCLISummarizer{binaryPath: fake, timeout: 300 * time.Millisecond}
	start := time.Now()
	_, err := s.Summarize("x", SummarizeOptions{})
	if err == nil {
		t.Fatal("expected error from timed-out child")
	}
	if elapsed := time.Since(start); elapsed > 10*time.Second {
		t.Errorf("Summarize took %v after a 300ms timeout", elapsed)
	}
}
