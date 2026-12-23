package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"go.mattglei.ch/scripts/internal/logger"
	"go.mattglei.ch/scripts/internal/util"
	"go.mattglei.ch/timber"
)

type command struct {
	binary string
	args   []string
}

func (c command) String() string {
	s := c.binary
	if len(c.args) != 0 {
		s = fmt.Sprintf("%s %s", s, strings.Join(c.args, " "))
	}
	return s
}

var commands = []command{
	{binary: "brew", args: []string{"update"}},
	{binary: "brew", args: []string{"upgrade", "-y"}},
	{binary: "brew", args: []string{"cleanup", "-s"}},
	{binary: "mas", args: []string{"update"}},
	{binary: "rustup", args: []string{"update"}},
	{binary: "cargo", args: []string{"install-update", "-a"}},
	{binary: "gup", args: []string{"update"}},
	{binary: "code", args: []string{"--update-extensions"}},
	{binary: "codex", args: []string{"update"}},
	{binary: "claude", args: []string{"update"}},
}

func main() {
	logger.Setup()

	if !slices.Contains(os.Args, "--no-dots") {
		commands = append(commands, command{binary: "dots"})
	}

	home, err := os.UserHomeDir()
	if err != nil {
		timber.Fatal(err, "failed to get user's home directory")
	}
	filepath := filepath.Join(home, ".update", "time.txt")
	checkTime(time.Now(), filepath)
	quitApps()

	start := time.Now()
	elapsedTimes := []string{}
	for _, cmd := range commands {
		execStart := time.Now()

		timber.Infof("running %q", cmd)

		cmdExec := exec.Command(cmd.binary, cmd.args...)
		cmdExec.Stdout = os.Stdout
		cmdExec.Stderr = os.Stderr
		cmdExec.Stdin = os.Stdin

		err := cmdExec.Run()
		if err != nil {
			timber.Fatal(err, "failed to run command")
		}

		elapsed := util.FormatDuration(time.Since(execStart))
		elapsedTimes = append(elapsedTimes, elapsed)
		timber.Donef("ran %q in %s", cmd, elapsed)
	}

	writeTime(time.Now(), filepath)

	fmt.Println()
	timber.DoneSince(start, fmt.Sprintf("executed %d command(s)", len(commands)))
	timber.Done("breakdown:")
	for i, cmd := range commands {
		fmt.Printf("\t%s: %s\n", cmd, elapsedTimes[i])
	}
}
