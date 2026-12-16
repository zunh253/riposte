package host

import (
	"bytes"
	"encoding/binary"
	"math"

	"github.com/zunh253/riposte/internal/alert"
)

const (
	rate = 22050 // samples in a second
	loud = 0.22  // of what's possible, so that it doesn't startle anyone
)

// note is a tone and when it starts, in seconds.
type note struct{ pitch, at float64 }

// melody returns the notes for an alert. Going up asks something of you, and a chord says that something is complete.
func melody(kind alert.Kind) []note {
	switch kind {
	case alert.Needed:
		return []note{{659.26, 0}, {987.77, 0.13}}
	case alert.Merged:
		return []note{{523.25, 0}, {659.26, 0.09}, {783.99, 0.18}, {1046.5, 0.27}}
	case alert.New:
	}
	return []note{{783.99, 0}}
}

// Sound returns a short WAV file for an alert.
func Sound(kind alert.Kind) []byte {
	const length = 0.55 // how long a note rings
	notes := melody(kind)
	samples := make([]int16, int((notes[len(notes)-1].at+length)*rate))
	for i := range samples {
		now, level := float64(i)/rate, 0.0
		for _, n := range notes {
			t := now - n.at
			if t < 0 || t > length {
				continue
			}
			// A soft start, then fading out like a bell, with a quiet overtone.
			shape := min(t/0.006, 1) * math.Exp(-9*t) * min((length-t)/0.05, 1)
			level += shape * (math.Sin(2*math.Pi*n.pitch*t) + 0.25*math.Sin(4*math.Pi*n.pitch*t))
		}
		samples[i] = int16(max(-1, min(1, level*loud)) * math.MaxInt16)
	}
	return wav(samples)
}

// wav puts samples into a file that every player knows.
func wav(samples []int16) []byte {
	size := uint32(len(samples) * 2) //nolint:gosec // G115: a second of sound is far below 4 GB
	var out bytes.Buffer
	for _, part := range []any{
		[]byte("RIFF"), 36 + size, []byte("WAVEfmt "),
		uint32(16), uint16(1), uint16(1), uint32(rate), uint32(rate * 2), uint16(2), uint16(16), // plain samples, one channel, 16 bits
		[]byte("data"), size, samples,
	} {
		_ = binary.Write(&out, binary.LittleEndian, part) // writing to memory can't fail
	}
	return out.Bytes()
}
