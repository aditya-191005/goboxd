package sandbox

import (
	"bytes"
	"context"
	"io"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/aditya-191005/goboxd/internal/config"
	"github.com/aditya-191005/goboxd/internal/models"
)

func ExecuteContainerized(
	language config.Language,
	workspace string,
	stdin string,
) models.ExecutionResult {

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)

	defer cancel()

	args := []string{
		"run",
		"--rm",
		"-i",

		"--network",
		"none",

		"--memory",
		"128m",

		"--cpus",
		"1",

		"--pids-limit",
		"64",

		"--read-only",

		"--security-opt",
		"no-new-privileges",

		"--tmpfs",
		"/tmp:rw,noexec,nosuid,size=16m",

		"-v",
		filepath.Clean(workspace) + ":/workspace:rw",

		"-w",
		"/workspace",

		language.Image,
	}
	args = append(args, language.Run...)

	cmd := exec.CommandContext(
		ctx,
		"docker",
		args...,
	)

	cmd.Stdin = strings.NewReader(stdin + "\n")

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	cmd.Stdout = io.MultiWriter(
		&LimitedWriter{
			W: &stdout,
			N: MaxOutputSize,
		},
	)

	cmd.Stderr = io.MultiWriter(
		&LimitedWriter{
			W: &stderr,
			N: MaxOutputSize,
		},
	)

	start := time.Now()

	err := cmd.Run()

	duration := time.Since(start)
	result := models.ExecutionResult{
		Stdout: stdout.String(),
		Stderr: stderr.String(),
		TimeMS: duration.Milliseconds(),
	}

	if err == io.EOF {

		result.Error = "output limit exceeded"
		result.ExitCode = -2

		return result
	}

	if ctx.Err() == context.DeadlineExceeded {

		result.Error = "execution timed out"
		result.ExitCode = -1

		return result
	}

	if err != nil {

		result.Error = err.Error()

		if exitErr, ok := err.(*exec.ExitError); ok {
			result.ExitCode = exitErr.ExitCode()
		}

		return result
	}

	result.ExitCode = 0

	return result
}