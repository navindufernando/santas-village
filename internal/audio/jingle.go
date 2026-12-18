package audio

import (
	"bufio"
	"encoding/binary"
	"io"
	"math"
	"math/rand"
	"os"
)

// SampleRate of the built-in tune, in samples per second.
const SampleRate = 22050

const (
	tempo      = 150.0 // beats per minute
	beat       = 60.0 / tempo
	totalBeats = 64 + 2 // 16 bars, plus a short breath before it loops
)

type note struct{ freq, beats float64 }

// Note frequencies (Hz).
const (
	c5, d5, e5, f5, g5 = 523.25, 587.33, 659.25, 698.46, 783.99
	c3, f3, g3         = 130.81, 174.61, 196.0
)

// The chorus of "Jingle Bells" (James Lord Pierpont, 1857 — public domain).
var (
	jingleAllTheWay = []note{{e5, 1}, {e5, 1}, {e5, 2}, {e5, 1}, {e5, 1}, {e5, 2}, {e5, 1}, {g5, 1}, {c5, 1.5}, {d5, 0.5}, {e5, 4}}
	middleLine      = []note{{f5, 1}, {f5, 1}, {f5, 1.5}, {f5, 0.5}, {f5, 1}, {e5, 1}, {e5, 1}, {e5, 0.5}, {e5, 0.5}}
	firstEnding     = []note{{e5, 1}, {d5, 1}, {d5, 1}, {e5, 1}, {d5, 2}, {g5, 2}}
	lastEnding      = []note{{g5, 1}, {g5, 1}, {f5, 1}, {d5, 1}, {c5, 4}}

	// one bass note per bar: C C C C | F C G G | C C C C | F C G C
	bassLine = []float64{c3, c3, c3, c3, f3, c3, g3, g3, c3, c3, c3, c3, f3, c3, g3, c3}
)

// WriteJingleBells saves the built-in tune as a WAV file at path.
func WriteJingleBells(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	w := bufio.NewWriter(f)
	if err := writeWAV(w, synthJingleBells()); err != nil {
		f.Close()
		return err
	}
	if err := w.Flush(); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// synthJingleBells makes the tune as a music box with a soft bass and
// sleigh bells. Samples are roughly in -1..1.
func synthJingleBells() []float64 {
	n := int(totalBeats * beat * SampleRate)
	buf := make([]float64, n)

	var melody []note
	for _, part := range [][]note{jingleAllTheWay, middleLine, firstEnding, jingleAllTheWay, middleLine, lastEnding} {
		melody = append(melody, part...)
	}
	at := 0.0
	for _, nt := range melody {
		addTone(buf, at*beat, nt.freq, 0.5, 3.2, 1, 0.35, 0.12, 0.06) // bell-like: a few overtones
		at += nt.beats
	}
	for bar, freq := range bassLine { // bass on beats 1 and 3
		addTone(buf, float64(bar*4)*beat, freq, 0.35, 2.2, 1, 0.3)
		addTone(buf, float64(bar*4+2)*beat, freq, 0.25, 2.2, 1, 0.3)
	}
	addSleighBells(buf)
	return buf
}

// addTone mixes in one plucked note. partials are the strengths of the
// fundamental and its overtones; decay is how fast it fades.
func addTone(buf []float64, start, freq, vol, decay float64, partials ...float64) {
	i0 := int(start * SampleRate)
	for i := 0; i < int(1.6*SampleRate) && i0+i < len(buf); i++ {
		t := float64(i) / SampleRate
		env := math.Min(1, t/0.004) * math.Exp(-t*decay)
		v := 0.0
		for h, a := range partials {
			v += a * math.Sin(2*math.Pi*freq*float64(h+1)*t)
		}
		buf[i0+i] += vol * env * v
	}
}

// addSleighBells adds a short bright noise burst on every half beat.
func addSleighBells(buf []float64) {
	rng := rand.New(rand.NewSource(1))
	for k := 0; k < (totalBeats-2)*2; k++ {
		i0 := int(float64(k) * beat / 2 * SampleRate)
		vol := 0.06
		if k%2 == 0 {
			vol = 0.1 // accent on the beat
		}
		prev := 0.0
		for i := 0; i < int(0.12*SampleRate) && i0+i < len(buf); i++ {
			r := rng.Float64()*2 - 1
			buf[i0+i] += vol * (r - prev) * math.Exp(-float64(i)/SampleRate*35) // r-prev keeps it bright
			prev = r
		}
	}
}

// writeWAV writes 16-bit mono PCM, normalised to 80% of full volume.
func writeWAV(w io.Writer, samples []float64) error {
	peak := 0.0
	for _, v := range samples {
		peak = math.Max(peak, math.Abs(v))
	}
	if peak == 0 {
		peak = 1
	}
	n := len(samples)
	header := []any{
		[4]byte{'R', 'I', 'F', 'F'}, uint32(36 + n*2), [4]byte{'W', 'A', 'V', 'E'},
		[4]byte{'f', 'm', 't', ' '}, uint32(16), uint16(1), uint16(1), // PCM, mono
		uint32(SampleRate), uint32(SampleRate * 2), uint16(2), uint16(16), // byte rate, block align, bits
		[4]byte{'d', 'a', 't', 'a'}, uint32(n * 2),
	}
	for _, h := range header {
		if err := binary.Write(w, binary.LittleEndian, h); err != nil {
			return err
		}
	}
	pcm := make([]int16, n)
	for i, v := range samples {
		pcm[i] = int16(v / peak * 0.8 * 32767)
	}
	return binary.Write(w, binary.LittleEndian, pcm)
}
