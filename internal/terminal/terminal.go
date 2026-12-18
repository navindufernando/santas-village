package terminal

import (
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// Size returns the terminal's width and height in characters. It asks
// `stty`, then falls back to $COLUMNS / $LINES, then to 120×40.
func Size() (cols, rows int) {
	cmd := exec.Command("stty", "size")
	cmd.Stdin = os.Stdin
	if out, err := cmd.Output(); err == nil {
		if f := strings.Fields(string(out)); len(f) == 2 {
			rows, _ = strconv.Atoi(f[0])
			cols, _ = strconv.Atoi(f[1])
			if rows > 0 && cols > 0 {
				return cols, rows
			}
		}
	}
	cols, _ = strconv.Atoi(os.Getenv("COLUMNS"))
	rows, _ = strconv.Atoi(os.Getenv("LINES"))
	if cols > 0 && rows > 0 {
		return cols, rows
	}
	return 120, 40
}

// SupportsTruecolor guesses whether the terminal can show 24-bit colour.
// macOS Terminal can't; iTerm2, Ghostty, VS Code and Windows Terminal can.
func SupportsTruecolor() bool {
	if ct := os.Getenv("COLORTERM"); ct == "truecolor" || ct == "24bit" {
		return true
	}
	switch os.Getenv("TERM_PROGRAM") {
	case "iTerm.app", "vscode", "WezTerm", "ghostty":
		return true
	}
	return os.Getenv("WT_SESSION") != "" // Windows Terminal
}

// Enter switches to a separate full-screen buffer, hides the cursor and
// paints the background. Leave undoes it, so the user's terminal comes back
// exactly as it was.
func Enter(w io.Writer, background string) {
	io.WriteString(w, "\x1b[?1049h\x1b[?25l"+background+"\x1b[2J")
}

// Leave restores the normal screen and cursor.
func Leave(w io.Writer) {
	io.WriteString(w, "\x1b[0m\x1b[2J\x1b[?25h\x1b[?1049l")
}

// Repaint clears the screen with the background colour (after a resize).
func Repaint(w io.Writer, background string) {
	io.WriteString(w, background+"\x1b[2J")
}
