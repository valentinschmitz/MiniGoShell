package commands

import "fmt"

func Clear_Command() int {
	fmt.Print("\033[H\033[2J\n")
	return 0
}
