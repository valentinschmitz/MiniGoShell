package commands

import (
	"MiniGoShell/lib"
	"fmt"
)

func Clear_Command() int {
	fmt.Print("\033[H\033[2J")
	lib.Print().Success("Terminal cleared !\n")
	return 0
}
