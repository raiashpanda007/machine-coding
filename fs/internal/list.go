package commands

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
)

func readDir(dir string, aflag bool) error {
	enteries, err := os.ReadDir(dir)

	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			slog.Error("Directory does not exist")
			return err
		}

		slog.Info("The CLI is not able to read dir of the dir", "dir", dir)
		return err
	}

	for _, entry := range enteries {
		if !aflag {
			if string(entry.Name()[0]) == "." {
				continue
			}

		}
		if entry.IsDir() {
			fmt.Print(entry.Name()+"/", "\n")
			continue

		}
		fmt.Print(entry.Name(), "\n")
	}
	return nil
}

func List(args []string) {

	// TODO: 1. -a and 2. directory
	dir, err := os.Getwd()

	if err != nil {
		slog.Info("The cli don't have the permission to read the CWD")
		panic(err)
	}
	aflag := false
	if len(args) >= 1 {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			slog.Error("CLI doesn't have permission to get home dir", "error", err)
		}
		dir = filepath.Join(homeDir, args[0])
		slog.Info("finaldir", ":", dir)

	}
	if len(args) > 1 && args[1] == "-a" {
		aflag = true
	}
	err = readDir(dir, aflag)
	if err != nil {
		panic(err)
	}

}
