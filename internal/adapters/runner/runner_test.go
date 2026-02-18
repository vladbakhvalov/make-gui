package runner

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"make-gui/internal/domain"
)

func TestRunner_RunTarget_DryRun(t *testing.T) {
	r := NewRunner()
	res, err := r.RunTarget(context.Background(), domain.RunOptions{MakeBin: "make", Target: "build", DryRun: true})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.ExitCode != 0 {
		t.Fatalf("unexpected exit code: %d", res.ExitCode)
	}
	if res.Output != "make build" {
		t.Fatalf("unexpected output: %s", res.Output)
	}
}

func TestRunner_RunTarget_Success(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix shell script test")
	}

	tmp := t.TempDir()
	bin := filepath.Join(tmp, "fake-make-ok.sh")
	script := "#!/bin/sh\necho success\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatalf("write fake binary: %v", err)
	}

	r := NewRunner()
	res, err := r.RunTarget(context.Background(), domain.RunOptions{MakeBin: bin, Target: "build"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.ExitCode != 0 {
		t.Fatalf("unexpected exit code: %d", res.ExitCode)
	}
	if strings.TrimSpace(res.Output) != "success" {
		t.Fatalf("unexpected output: %q", res.Output)
	}
}

func TestRunner_RunTarget_NonZeroExitReturnsResult(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix shell script test")
	}

	tmp := t.TempDir()
	bin := filepath.Join(tmp, "fake-make-fail.sh")
	script := "#!/bin/sh\necho boom\nexit 7\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatalf("write fake binary: %v", err)
	}

	r := NewRunner()
	res, err := r.RunTarget(context.Background(), domain.RunOptions{MakeBin: bin, Target: "build"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.ExitCode != 7 {
		t.Fatalf("unexpected exit code: %d", res.ExitCode)
	}
	if strings.TrimSpace(res.Output) != "boom" {
		t.Fatalf("unexpected output: %q", res.Output)
	}
}

func TestRunner_RunTarget_ContextCanceled(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix shell script test")
	}

	tmp := t.TempDir()
	bin := filepath.Join(tmp, "fake-make-slow.sh")
	script := "#!/bin/sh\nsleep 2\necho done\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatalf("write fake binary: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	r := NewRunner()
	res, err := r.RunTarget(ctx, domain.RunOptions{MakeBin: bin, Target: "build"})
	if err == nil {
		t.Fatal("expected cancellation error")
	}
	if !errors.Is(err, context.DeadlineExceeded) && !errors.Is(err, context.Canceled) {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.ExitCode != 130 {
		t.Fatalf("unexpected exit code: %d", res.ExitCode)
	}
}

func TestRunner_RunTarget_StreamsStdoutAndStderr(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix shell script test")
	}

	tmp := t.TempDir()
	bin := filepath.Join(tmp, "fake-make-stream.sh")
	script := "#!/bin/sh\necho out1\necho err1 1>&2\necho out2\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatalf("write fake binary: %v", err)
	}

	var mu sync.Mutex
	got := make([]string, 0)
	r := NewRunner()
	res, err := r.RunTarget(context.Background(), domain.RunOptions{
		MakeBin: bin,
		Target:  "build",
		OnOutput: func(stream domain.OutputStream, line string) {
			mu.Lock()
			defer mu.Unlock()
			got = append(got, string(stream)+":"+line)
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.ExitCode != 0 {
		t.Fatalf("unexpected exit code: %d", res.ExitCode)
	}

	sort.Strings(got)
	want := []string{"stderr:err1", "stdout:out1", "stdout:out2"}
	if len(got) != len(want) {
		t.Fatalf("unexpected streamed logs count: got=%v want=%v", got, want)
	}
	for idx := range want {
		if got[idx] != want[idx] {
			t.Fatalf("unexpected streamed logs: got=%v want=%v", got, want)
		}
	}
}
