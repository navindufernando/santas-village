package main

import (
	"flag"
	"fmt"
	"math"
	"math/rand"
	"os"
	"os/signal"
	"syscall"
	"time"

	"santas-village/internal/audio"
	"santas-village/internal/render"
	"santas-village/internal/scene"
	"santas-village/internal/terminal"
)

const frameTime = 33 * time.Millisecond // about 30 frames per second

type options struct {
	cols, rows int
	force256   bool
	snow       float64
	seed       int64
	music      string
}

func parseFlags() options {
	var o options
	flag.IntVar(&o.cols, "cols", 0, "width in characters (0 = use the terminal's)")
	flag.IntVar(&o.rows, "rows", 0, "height in characters (0 = use the terminal's)")
	flag.BoolVar(&o.force256, "256", false, "use 256 colours even if the terminal supports more")
	flag.Float64Var(&o.snow, "snow", 1, "amount of snow (1 = normal)")
	flag.Int64Var(&o.seed, "seed", time.Now().UnixNano(), "random seed (same seed = same village)")
	flag.StringVar(&o.music, "music", "", `music on repeat: an audio file (mp3, m4a, wav), or "jingle" for Jingle Bells`)
	flag.Parse()
	return o
}

// size is the terminal size, unless the user chose one.
func (o options) size() (int, int) {
	cols, rows := terminal.Size()
	if o.cols > 0 {
		cols = o.cols
	}
	if o.rows > 0 {
		rows = o.rows
	}
	return cols, rows
}

func main() {
	if err := run(parseFlags()); err != nil {
		fmt.Fprintln(os.Stderr, "santas-village:", err)
		os.Exit(1)
	}
}

func run(o options) error {
	if o.music != "" {
		stop, err := audio.Play(o.music)
		if err != nil {
			return fmt.Errorf("music: %w", err)
		}
		defer stop()
	}

	village := scene.New(rand.New(rand.NewSource(o.seed)), o.snow)
	cols, rows := o.size()
	screen := render.New(cols, rows, terminal.SupportsTruecolor() && !o.force256)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	terminal.Enter(os.Stdout, screen.Background())
	defer terminal.Leave(os.Stdout)

	tick := time.NewTicker(frameTime)
	defer tick.Stop()
	start, last := time.Now(), time.Now()

	for frame := 0; ; frame++ {
		select {
		case <-quit:
			return nil
		case <-tick.C:
		}
		now := time.Now()
		t := now.Sub(start).Seconds()
		dt := math.Min(now.Sub(last).Seconds(), 0.1) // don't jump after a pause
		last = now

		if frame%30 == 0 { // about once a second, follow terminal resizes
			if c, r := o.size(); c != cols || r != rows {
				cols, rows = c, r
				screen.Resize(cols, rows)
				terminal.Repaint(os.Stdout, screen.Background())
			}
		}

		screen.SetCamera(0.18 * math.Sin(t*0.06)) // drift gently side to side
		village.Update(t, dt)
		village.Draw(screen, t)
		if err := screen.Flush(os.Stdout); err != nil {
			return err
		}
	}
}
