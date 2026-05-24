package sandbox

import (
	"bytes"
	"context"
	"io"
	"os/exec"
	"strings"
	"time"

	"github.com/aditya-191005/goboxd/internal/models"
)

const MaxOutputSize = 64 * 1024 // 64 KB

func ExecutePython(
	workspace string,
	sourceFile string,
	stdin string,
) models.ExecutionResult {

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)

	defer cancel()

	cmd := exec.CommandContext(
		ctx,
		"python",
		sourceFile,
	)

	cmd.Dir = workspace

	// Pass stdin into program
	cmd.Stdin = strings.NewReader(stdin)

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	// Limit stdout size
	cmd.Stdout = io.MultiWriter(
		&LimitedWriter{
			W: &stdout,
			N: MaxOutputSize,
		},
	)

	// Limit stderr size
	cmd.Stderr = io.MultiWriter(
		&LimitedWriter{
			W: &stderr,
			N: MaxOutputSize,
		},
	)

	err := cmd.Run()

	result := models.ExecutionResult{
		Stdout: stdout.String(),
		Stderr: stderr.String(),
	}

	// Output exceeded limit
	if err == io.EOF {

		result.Error = "output limit exceeded"
		result.ExitCode = -2

		return result
	}

	// Timeout occurred
	if ctx.Err() == context.DeadlineExceeded {

		result.Error = "execution timed out"
		result.ExitCode = -1

		return result
	}

	// Execution failed
	if err != nil {

		result.Error = err.Error()

		if exitErr, ok := err.(*exec.ExitError); ok {
			result.ExitCode = exitErr.ExitCode()
		}

		return result
	}

	// Successful execution
	result.ExitCode = 0

	return result
}