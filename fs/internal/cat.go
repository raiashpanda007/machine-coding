package commands

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
)

func Cat(path string) {
	file, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			slog.Error("Invalid file path")
			return
		}
		panic(err)
	}
	reader := bufio.NewReader(file)
	defer func() {
		if err := file.Close(); err != nil {
			panic(err)
		}
	}()

	buffer := make([]byte, 1024)
	for {
		n, err := reader.Read(buffer)
		if err != nil {
			// rn not know kind of errs can occur here.
			if err == io.EOF {
				fmt.Print("\n----------------File ends----------------\n")
				return
			}
			panic(err)
		}
		if n == 0 {
			break
		}

		fmt.Print(string(buffer))
	}
}
