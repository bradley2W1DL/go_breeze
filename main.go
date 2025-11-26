package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func main() {
	cmd := flag.String("cmd", "", "command name to execute")
	flag.Parse()

	switch *cmd {
	case "gitStatus":
		gitStatus()
	}
}

func gitStatus() {
	cmd := exec.Command("git", "status", "-s")

	out, err := cmd.Output()
	if err != nil {
		fmt.Fprintln(os.Stderr, "something went wrong", err)
	}

	// var modified []string
	// var deleted []string
	// var newFiles []string

	for line := range strings.Lines(string(out)) {
		// do stuff with each line.
		fmt.Printf("range line: %s", line)
	}
}
