package commands

import (
	"fmt"

	"github.com/fatih/color"
)

func Clear_Command() int {
	fmt.Print("\033[H\033[2J")
	color.Yellow("Terminal cleared !\n")
	return 0
}
