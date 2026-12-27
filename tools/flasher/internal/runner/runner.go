package runner

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"os/exec"
	"strings"
	"sync"
	"syscall"
)

const createNoWindowFlag = 0x08000000

// LineHandler receives streamed output lines from stdout or stderr.
type LineHandler func(stream string, line string)

// Result holds the complete captured output and exit status of a subprocess.
type Result struct {
	ExitCode int
	Stdout   string
	Stderr   string
	Combined string
	Err      error
}

// CmdRunner abstracts external process invocation so tests can plug in stateful mocks.
type CmdRunner interface {
	Run(ctx context.Context, exe string, args []string, onLine LineHandler) Result
}

// OSRunner executes real Windows subprocesses without flashing any console window.
type OSRunner struct{}

func NewOSRunner() *OSRunner {
	return &OSRunner{}
}

func (o *OSRunner) Run(ctx context.Context, exe string, args []string, onLine LineHandler) Result {
	cmd := exec.CommandContext(ctx, exe, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: createNoWindowFlag,
	}

	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		return Result{ExitCode: -1, Err: err}
	}
	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		return Result{ExitCode: -1, Err: err}
	}

	if err := cmd.Start(); err != nil {
		return Result{ExitCode: -1, Err: err}
	}

	var (
		mu       sync.Mutex
		outBuf   strings.Builder
		errBuf   strings.Builder
		combBuf  strings.Builder
		wg       sync.WaitGroup
	)

	consume := func(stream string, r io.Reader, target *strings.Builder) {
		defer wg.Done()
		sc := bufio.NewScanner(r)
		sc.Buffer(make([]byte, 64*1024), 1024*1024)
		sc.Split(scanLinesWithCR)
		for sc.Scan() {
			line := sc.Text()
			mu.Lock()
			target.WriteString(line)
			target.WriteByte('\n')
			combBuf.WriteString(line)
			combBuf.WriteByte('\n')
			mu.Unlock()
			if onLine != nil {
				onLine(stream, line)
			}
		}
	}

	wg.Add(2)
	go consume("stdout", stdoutPipe, &outBuf)
	go consume("stderr", stderrPipe, &errBuf)
	wg.Wait()

	waitErr := cmd.Wait()
	exitCode := 0
	if waitErr != nil {
		var ee *exec.ExitError
		if errors.As(waitErr, &ee) {
			exitCode = ee.ExitCode()
		} else {
			exitCode = -1
		}
	}

	return Result{
		ExitCode: exitCode,
		Stdout:   outBuf.String(),
		Stderr:   errBuf.String(),
		Combined: combBuf.String(),
		Err:      waitErr,
	}
}

// scanLinesWithCR splits lines on \r\n, \n, or standalone \r so fastboot chunk progress streams live.
func scanLinesWithCR(data []byte, atEOF bool) (advance int, token []byte, err error) {
	if atEOF && len(data) == 0 {
		return 0, nil, nil
	}
	for i := 0; i < len(data); i++ {
		if data[i] == '\n' {
			return i + 1, bytes.TrimRight(data[:i], "\r"), nil
		}
		if data[i] == '\r' {
			if i+1 < len(data) {
				if data[i+1] == '\n' {
					return i + 2, data[:i], nil
				}
				return i + 1, data[:i], nil
			}
			if atEOF {
				return i + 1, data[:i], nil
			}
			return 0, nil, nil
		}
	}
	if atEOF {
		return len(data), data, nil
	}
	return 0, nil, nil
}
