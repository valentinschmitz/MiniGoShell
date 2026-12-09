package main

import (
	"MiniGoShell/commands"
	"MiniGoShell/lib"
	"bufio"
	"os"
	"strings"
)

func check_command(command []string, last_exit_code *int) int {
	if len(command) == 0 {
		return 0
	}

	switch command[0] {
	case "quit", "exit":
		commands.Quit_Command()
	case "$?":
		commands.Get_Exit_Code(last_exit_code)
	case "ls":
		return commands.Ls_Command(command)
	case "clear":
		return commands.Clear_Command()
	case "help":
		return commands.Help_Command()
	default:
		return 84
	}

	return 0
}

func main() {
	var command []string
	input := ""
	last_exit_code := 0

	lib.Print().Version()
	scanner := bufio.NewScanner(os.Stdin)
	whileLoop := true
	for whileLoop {
		lib.Print().Prefix()
		if !scanner.Scan() || scanner.Err() != nil {
			break
		}
		input = scanner.Text()
		command = strings.Fields(input)
		last_exit_code = check_command(command, &last_exit_code)
		command = nil
	}
}
