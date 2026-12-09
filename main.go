package main

import (
	"MiniGoShell/commands"
	"bufio"
	"fmt"
	"os"
	"os/user"
	"strings"

	"github.com/fatih/color"
)

func check_command(command []string, last_exit_code *int) int {
	if len(command) == 0 {
		return 0
	}
	if command[0] == "quit" || command[0] == "exit" {
		commands.Quit_Command()
	}
	if command[0] == "$?" {
		commands.Get_Exit_Code(last_exit_code)
	}
	if command[0] == "ls" {
		return commands.Ls_Command(command)
	}
	if command[0] == "clear" {
		return commands.Clear_Command()
	}
	if command[0] == "help" {
		return commands.Help_Command()
	}
	return 84
}

func print_prefix() {
	current_user, err := user.Current()

	if err != nil {
		color.Red("Error: %v", err)
		os.Exit(84)
	}

	color := color.New(color.FgCyan, color.Bold)
	color.Printf("%s$%s> ", current_user.Username, current_user.HomeDir)
}

func print_version() {
	version, err := os.ReadFile("version")

	fmt.Print("\033[H\033[2J")
	if err != nil {
		color.Red("No version was found !")
	}
	color.Yellow(string(version))
}

func main() {
	var command []string
	input := ""
	last_exit_code := 0

	print_version()
	scanner := bufio.NewScanner(os.Stdin)
	whileLoop := true
	for whileLoop {
		print_prefix()
		if !scanner.Scan() || scanner.Err() != nil {
			break
		}
		input = scanner.Text()
		command = strings.Fields(input)
		last_exit_code = check_command(command, &last_exit_code)
		command = nil
	}
}
