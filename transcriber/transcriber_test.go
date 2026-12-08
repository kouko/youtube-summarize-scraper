package transcriber

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/kouko/youtube-summarize-scraper/config"
)

// Subprocess output must route through DefaultStderr (package-level, default
// os.Stderr) so an embedding UI can silence yt-dlp/whisper raw progress lines;
// it must never be hardcoded to os.Stderr.
func TestTranscriberRoutesSubprocessOutputThroughStderr(t *testing.T) {
	if DefaultStderr != os.Stderr {
		t.Fatalf("DefaultStderr must default to os.Stderr (CLI behavior unchanged), got %T", DefaultStderr)
	}

	var buf bytes.Buffer
	saved := DefaultStderr
	DefaultStderr = &buf
	defer func() { DefaultStderr = saved }()

	tr := NewTranscriber("/bin/echo", "/bin/echo", "/bin/echo", config.WhisperConfig{
		DownloadTimeout:   1,
		TranscribeTimeout: 1,
	})
	tmp := t.TempDir()
	// downloadAudio and runWhisper both exec their "tool" paths, which here
	// are /bin/echo: it writes its args to stdout/stderr and exits 0.
	_ = tr.downloadAudio("url", filepath.Join(tmp, "a.wav"), nil)
	_ = tr.runWhisper("model", "audio", filepath.Join(tmp, "w"), "ja")

	if !strings.Contains(buf.String(), "url") {
		t.Errorf("yt-dlp stdout did not land in DefaultStderr; got %q", buf.String())
	}
	if !strings.Contains(buf.String(), "model") {
		t.Errorf("whisper stdout did not land in DefaultStderr; got %q", buf.String())
	}
}

// writeFakeWhisper writes an executable shell script that stands in for the
// real whisper-cli binary, recording its full argv (one arg per line) to
// argsFile. Like writeFakeAgy (summarizer), these fakes exercise the
// transcriber's own command-assembly contract, not whisper.cpp's flag parser.
func writeFakeWhisper(t *testing.T, argsFile string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "whisper-cli")
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > " + argsFile + "\n"
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatalf("write fake whisper: %v", err)
	}
	return path
}

func readArgsFile(t *testing.T, path string) []string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading fake-whisper args file: %v", err)
	}
	var args []string
	for _, line := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n") {
		if line != "" {
			args = append(args, line)
		}
	}
	return args
}

func TestRunWhisper_VADFlag(t *testing.T) {
	// Acceptance: with VAD enabled, --vad and the resolved Silero model path
	// are passed; with VAD disabled (default), the command is byte-identical
	// to the pre-VAD behavior.
	tmp := t.TempDir()
	argsFile := filepath.Join(tmp, "args.txt")
	fake := writeFakeWhisper(t, argsFile)

	outBase := filepath.Join(tmp, "out")
	t.Run("vad_flag_when_enabled", func(t *testing.T) {
		modelDir := filepath.Join(tmp, "models")
		// The VAD model must already exist so runWhisper does not take its
		// download path (no source is configured in this fixture); flag
		// assembly is what this subtest pins.
		if err := os.MkdirAll(modelDir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(modelDir, "ggml-silero-vad.bin"), []byte("silero"), 0o644); err != nil {
			t.Fatal(err)
		}
		tr := NewTranscriber(fake, "", "", config.WhisperConfig{
			ModelDir:          modelDir,
			TranscribeTimeout: 1,
			VAD:               true,
		})
		if err := tr.runWhisper("mm", "aa", outBase, "zh"); err != nil {
			t.Fatalf("runWhisper: %v", err)
		}
		base := []string{"-m", "mm", "-f", "aa", "-osrt", "-of", outBase, "-l", "zh"}
		want := append(slices.Clone(base), "--vad", "--vad-model", filepath.Join(tmp, "models", "ggml-silero-vad.bin"))
		if got := readArgsFile(t, argsFile); !slices.Equal(got, want) {
			t.Errorf("args with VAD on:\n got %q\nwant %q", got, want)
		}
	})

	t.Run("no_vad_flag_when_disabled", func(t *testing.T) {
		tr := NewTranscriber(fake, "", "", config.WhisperConfig{
			ModelDir:          filepath.Join(tmp, "models"),
			TranscribeTimeout: 1,
		})
		if err := tr.runWhisper("mm", "aa", outBase, "zh"); err != nil {
			t.Fatalf("runWhisper: %v", err)
		}
		if !slices.Equal(readArgsFile(t, argsFile), []string{
			"-m", "mm",
			"-f", "aa",
			"-osrt",
			"-of", outBase,
			"-l", "zh",
		}) {
			t.Errorf("args with VAD off must be byte-identical to pre-VAD behavior, got %q", readArgsFile(t, argsFile))
		}
	})
}

func TestRunWhisper_VADModel(t *testing.T) {
	// Acceptance 3: with VAD enabled and the Silero model absent, it is
	// downloaded through the existing model_sources mechanism to the resolved
	// path (<model_dir>/ggml-silero-vad.bin); without a configured source the
	// error surfaces before whisper spawns. The disabled path stays untouched.
	tmp := t.TempDir()
	outBase := filepath.Join(tmp, "out")

	t.Run("vad_model_downloaded_when_missing", func(t *testing.T) {
		argsFile := filepath.Join(tmp, "args-pos.txt")
		fake := writeFakeWhisper(t, argsFile)

		served := []byte("silero-vad-ggml")
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Write(served)
		}))
		defer srv.Close()

		modelDir := filepath.Join(tmp, "models-pos")
		tr := NewTranscriber(fake, "", "", config.WhisperConfig{
			ModelDir:          modelDir,
			TranscribeTimeout: 1,
			VAD:               true,
			ModelSources:      map[string]string{"silero-vad": srv.URL + "/ggml-silero-vad.bin"},
		})
		if err := tr.runWhisper("mm", "aa", outBase, "zh"); err != nil {
			t.Fatalf("runWhisper: %v", err)
		}
		wantPath := filepath.Join(modelDir, "ggml-silero-vad.bin")
		got, err := os.ReadFile(wantPath)
		if err != nil {
			t.Fatalf("VAD model not downloaded to %s: %v", wantPath, err)
		}
		if !bytes.Equal(got, served) {
			t.Errorf("downloaded VAD model content: got %q, want %q", got, served)
		}
		args := readArgsFile(t, argsFile)
		if !slices.Contains(args, "--vad-model") || !slices.Contains(args, wantPath) {
			t.Errorf("args must pass --vad-model %s, got %q", wantPath, args)
		}
	})

	t.Run("vad_model_missing_returns_error", func(t *testing.T) {
		argsFile := filepath.Join(tmp, "args-neg.txt")
		fake := writeFakeWhisper(t, argsFile)

		modelDir := filepath.Join(tmp, "models-neg")
		tr := NewTranscriber(fake, "", "", config.WhisperConfig{
			ModelDir:          modelDir,
			TranscribeTimeout: 1,
			VAD:               true,
			// No silero-vad source configured: the download must fail before
			// whisper is spawned.
			ModelSources: map[string]string{},
		})
		err := tr.runWhisper("mm", "aa", outBase, "zh")
		if err == nil {
			t.Fatal("runWhisper: want error when VAD model missing and no source configured")
		}
		if !strings.Contains(err.Error(), "silero-vad") {
			t.Errorf("error should name the missing model, got %q", err)
		}
		if _, statErr := os.Stat(argsFile); statErr == nil {
			t.Error("whisper was spawned despite the pre-invocation failure (args file written)")
		}
	})
}

func TestRunWhisper_ThreadsFlag(t *testing.T) {
	// Acceptance: when threads is set (> 0), whisper-cli receives `-t N`;
	// when unset (0, the default), no `-t` flag is passed and the command
	// stays byte-identical to the pre-threads behavior.
	tmp := t.TempDir()
	argsFile := filepath.Join(tmp, "args.txt")
	fake := writeFakeWhisper(t, argsFile)

	outBase := filepath.Join(tmp, "out")
	base := []string{"-m", "mm", "-f", "aa", "-osrt", "-of", outBase, "-l", "zh"}

	t.Run("thread_flag_when_set", func(t *testing.T) {
		tr := NewTranscriber(fake, "", "", config.WhisperConfig{
			ModelDir:          filepath.Join(tmp, "models"),
			TranscribeTimeout: 1,
			Threads:           8,
		})
		if err := tr.runWhisper("mm", "aa", outBase, "zh"); err != nil {
			t.Fatalf("runWhisper: %v", err)
		}
		want := append(slices.Clone(base), "-t", "8")
		if got := readArgsFile(t, argsFile); !slices.Equal(got, want) {
			t.Errorf("args with threads set:\n got %q\nwant %q", got, want)
		}
	})

	t.Run("no_thread_flag_when_unset", func(t *testing.T) {
		tr := NewTranscriber(fake, "", "", config.WhisperConfig{
			ModelDir:          filepath.Join(tmp, "models"),
			TranscribeTimeout: 1,
		})
		if err := tr.runWhisper("mm", "aa", outBase, "zh"); err != nil {
			t.Fatalf("runWhisper: %v", err)
		}
		if !slices.Equal(readArgsFile(t, argsFile), base) {
			t.Errorf("args with threads unset must be byte-identical to pre-threads behavior, got %q", readArgsFile(t, argsFile))
		}
	})
}
