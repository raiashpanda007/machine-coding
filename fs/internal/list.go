package commands

import (
	"log/slog"
	"os"
	"os/exec"
)

func List(args ...string) {

	cmd := exec.Command("ls", args...)

	cmd.Stderr = os.Stderr
	cmd.Stdout = os.Stdout

	err := cmd.Run()
	if err != nil {
		slog.Error("List failed", "err", err)
		panic(err)
	}

}
