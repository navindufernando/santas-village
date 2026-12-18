package audio

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

// Jingle is the special music name that plays the built-in Jingle Bells.
const Jingle = "jingle"

// Play starts the music on repeat in the background and returns a function
// that stops it. name is a path to an audio file (mp3, m4a, wav) or Jingle.
func Play(name string) (stop func(), err error) {
	path := name
	if name == Jingle {
		path = filepath.Join(os.TempDir(), "santas-village-jingle-bells.wav")
		if err := WriteJingleBells(path); err != nil {
			return nil, err
		}
	}
	path, err = filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(path); err != nil {
		return nil, fmt.Errorf("can't find the music file %q", name)
	}
	cmdName, args, err := playerFor(path)
	if err != nil {
		return nil, err
	}

	l := &looper{name: cmdName, args: args}
	go l.run()
	return l.stop, nil
}

// looper runs the player again each time the song ends, until stopped.
type looper struct {
	name string
	args []string

	mu      sync.Mutex
	current *exec.Cmd
	stopped bool
}

func (l *looper) run() {
	for {
		l.mu.Lock()
		if l.stopped {
			l.mu.Unlock()
			return
		}
		cmd := exec.Command(l.name, l.args...)
		if cmd.Start() != nil {
			l.mu.Unlock()
			return
		}
		l.current = cmd
		l.mu.Unlock()

		began := time.Now()
		cmd.Wait()
		if time.Since(began) < time.Second {
			return // the player gave up straight away; don't retry forever
		}
	}
}

func (l *looper) stop() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.stopped = true
	if l.current != nil && l.current.Process != nil {
		l.current.Process.Kill()
	}
}

// playerFor picks the command that plays an audio file on this computer.
func playerFor(path string) (string, []string, error) {
	switch runtime.GOOS {
	case "darwin":
		return "afplay", []string{path}, nil
	case "windows":
		ps := `Add-Type -AssemblyName presentationCore; $p = New-Object System.Windows.Media.MediaPlayer; ` +
			`$p.Open([uri]'` + strings.ReplaceAll(path, "'", "''") + `'); $p.Play(); ` +
			`while (-not $p.NaturalDuration.HasTimeSpan) { Start-Sleep -Milliseconds 100 }; ` +
			`Start-Sleep -Milliseconds ([int]$p.NaturalDuration.TimeSpan.TotalMilliseconds)`
		return "powershell", []string{"-NoProfile", "-Command", ps}, nil
	}
	for _, p := range [][]string{
		{"ffplay", "-nodisp", "-autoexit", "-loglevel", "quiet", path},
		{"mpg123", "-q", path},
		{"paplay", path},
		{"aplay", "-q", path},
	} {
		if _, err := exec.LookPath(p[0]); err == nil {
			return p[0], p[1:], nil
		}
	}
	return "", nil, errors.New("no audio player found (install ffmpeg or mpg123)")
}
