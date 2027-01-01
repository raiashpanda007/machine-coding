package runnner

import (
	"os"
	"os/exec"
)

func Runner(args ...string) error {
	cmd := exec.Command(args[0], args[1:]...)

	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout

	return cmd.Run()

}
