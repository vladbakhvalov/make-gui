package runner

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"

	"make-gui/internal/domain"
)

type Runner struct{}

func NewRunner() Runner {
	return Runner{}
}

func (r Runner) RunTarget(ctx context.Context, opts domain.RunOptions) (domain.RunResult, error) {
	makeBin := opts.MakeBin
	if strings.TrimSpace(makeBin) == "" {
		makeBin = "make"
	}

	var args []string
	if opts.Makefile != "" {
		args = append(args, "-f", opts.Makefile)
	}
	args = append(args, opts.Target)

	if opts.DryRun {
		return domain.RunResult{ExitCode: 0, Output: strings.Join(append([]string{makeBin}, args...), " ")}, nil
	}

	cmd := exec.CommandContext(ctx, makeBin, args...)
	if opts.Dir != "" {
		cmd.Dir = opts.Dir
	}

	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		return domain.RunResult{}, fmt.Errorf("run make target: stdout pipe: %w", err)
	}

	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		return domain.RunResult{}, fmt.Errorf("run make target: stderr pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return domain.RunResult{}, fmt.Errorf("run make target: start: %w", err)
	}

	var outBuffer bytes.Buffer
	var mu sync.Mutex

	appendLine := func(stream domain.OutputStream, line string) {
		mu.Lock()
		outBuffer.WriteString(line)
		outBuffer.WriteByte('\n')
		mu.Unlock()

		if opts.OnOutput != nil {
			opts.OnOutput(stream, line)
		}
	}

	readErrCh := make(chan error, 2)
	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		readErrCh <- scanPipe(stdoutPipe, domain.OutputStreamStdout, appendLine)
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		readErrCh <- scanPipe(stderrPipe, domain.OutputStreamStderr, appendLine)
	}()

	waitErr := cmd.Wait()
	wg.Wait()
	close(readErrCh)

	for readErr := range readErrCh {
		if readErr != nil {
			return domain.RunResult{}, fmt.Errorf("run make target: read output: %w", readErr)
		}
	}

	aggregated := outBuffer.String()
	aggregated = strings.TrimSuffix(aggregated, "\n")

	if waitErr == nil {
		return domain.RunResult{ExitCode: 0, Output: aggregated}, nil
	}

	if ctxErr := ctx.Err(); ctxErr != nil {
		return domain.RunResult{ExitCode: 130, Output: aggregated}, ctxErr
	}

	var exitErr *exec.ExitError
	if errors.As(waitErr, &exitErr) {
		return domain.RunResult{ExitCode: exitErr.ExitCode(), Output: aggregated}, nil
	}

	return domain.RunResult{}, fmt.Errorf("run make target: %w", waitErr)
}

func scanPipe(reader io.Reader, stream domain.OutputStream, emit domain.OutputHandler) error {
	scanner := bufio.NewScanner(reader)
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 1024*1024)

	for scanner.Scan() {
		emit(stream, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		if isIgnorablePipeReadError(err) {
			return nil
		}
		return err
	}

	return nil
}

func isIgnorablePipeReadError(err error) bool {
	if errors.Is(err, os.ErrClosed) || errors.Is(err, io.ErrClosedPipe) {
		return true
	}
	return strings.Contains(strings.ToLower(err.Error()), "file already closed")
}
