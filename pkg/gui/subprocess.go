package gui

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"strings"

	"github.com/fatih/color"
	"github.com/jesseduffield/lazydocker/pkg/terminal"
	"github.com/jesseduffield/lazydocker/pkg/utils"
)

func (gui *Gui) runSubprocess(cmd *exec.Cmd) error {
	return gui.runSubprocessWithMessage(cmd, "")
}

func (gui *Gui) runLogSubprocess(cmd *exec.Cmd) error {
	return gui.runSubprocessOutput(cmd, "", true)
}

func (gui *Gui) runSubprocessWithMessage(cmd *exec.Cmd, msg string) error {
	return gui.runSubprocessOutput(cmd, msg, false)
}

func (gui *Gui) runSubprocessOutput(cmd *exec.Cmd, msg string, safeLogs bool) error {
	gui.Mutexes.SubprocessMutex.Lock()
	defer gui.Mutexes.SubprocessMutex.Unlock()

	if err := gui.g.Suspend(); err != nil {
		return gui.createErrorPanel(err.Error())
	}

	gui.PauseBackgroundThreads = true

	gui.runCommand(cmd, msg, safeLogs)

	// Input that is still queued was not typed at the interface. A container
	// can make the terminal send some by printing a query during an attached
	// session, and it would be handled as key presses here.
	terminal.DiscardInput(os.Stdin)

	if err := gui.g.Resume(); err != nil {
		return gui.createErrorPanel(err.Error())
	}

	gui.PauseBackgroundThreads = false

	return nil
}

func (gui *Gui) runCommand(cmd *exec.Cmd, msg string, safeLogs bool) {
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stdout
	cmd.Stdin = os.Stdin
	if safeLogs {
		output := terminal.NewLogWriter(os.Stdout)
		cmd.Stdout = output
		cmd.Stderr = output
		cmd.Stdin = nil
	}

	stop := make(chan os.Signal, 1)
	defer signal.Stop(stop)

	signal.Notify(stop, os.Interrupt)

	fmt.Fprintf(terminal.NewLogWriter(os.Stdout), "\n%s\n\n", utils.ColoredString("+ "+strings.Join(cmd.Args, " "), color.FgBlue))
	if msg != "" {
		fmt.Fprintf(terminal.NewLogWriter(os.Stdout), "\n%s\n\n", utils.ColoredString(msg, color.FgGreen))
	}
	if err := cmd.Start(); err != nil {
		gui.Log.Error(err)
	} else {
		done := make(chan struct{})
		go func() {
			select {
			case <-stop:
				if err := gui.OSCommand.Kill(cmd); err != nil {
					gui.Log.Error(err)
				}
			case <-done:
			}
		}()
		if err := cmd.Wait(); err != nil {
			gui.Log.Error(err)
		}
		close(done)
	}

	cmd.Stdin = nil
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard

	gui.promptToReturn()
}
