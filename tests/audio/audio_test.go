package audio_test

import (
	"testing"

	"santas-village/internal/audio"
)

func TestMissingFile(t *testing.T) {
	if _, err := audio.Play("definitely-not-here.mp3"); err == nil {
		t.Fatal("expected an error for a missing file")
	}
}
