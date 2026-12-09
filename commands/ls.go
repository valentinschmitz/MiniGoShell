package commands

import (
	"MiniGoShell/lib"
	"os"

	"github.com/fatih/color"
)

func Ls_Command(command []string) int {
	dir := "./"

	if len(command) > 1 {
		dir = command[1]
	}

	list, err := os.ReadDir(dir)

	if err != nil {
		lib.Print().Error("Error: %v", err)
		return 84
	}

	for _, object := range list {
		if object.IsDir() {
			color := color.New(color.FgBlue, color.Bold)
			color.Print(object.Name() + " ")
			continue
		}
		print(object.Name() + " ")
	}
	println()
	return 0
}
