// Learning ....
// if process ends ... it's exit code tells you it ended . “
package main

import (
	"errors"
	"log/slog"
	"os"
	"os/exec"

	runnner "github.com/raiashpanda007/process-runner/internal"
)

func main() {

	if len(os.Args) < 2 {
		slog.Info("NO COMMAND FOUND")
		os.Exit(1)
	}

	_, err := exec.LookPath(os.Args[1])
	if err != nil {
		slog.Error("Command not found")
		os.Exit(1)
	}

	err = runnner.Runner(os.Args[1:]...)
	if err != nil {
		slog.Error("Error occured when running ... the command", "error", err)
		// this is the error exit code handling .
		var exitErr *exec.ExitError

		if errors.As(err, &exitErr) {
			slog.Info("exit status", exitErr.ExitCode())
			os.Exit(exitErr.ExitCode())
		}
		os.Exit(1)
	}

	os.Exit(0)

}
