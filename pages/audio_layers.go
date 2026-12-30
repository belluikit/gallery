//go:build ignore && !js

package pages

import (
	"bytes"
	"encoding/binary"
	"math"

	"github.com/belluikit/bellui/x/mmedia/v2"
)

// droneRate is the drone's sample rate, and droneLength its length in
// seconds: the scale's 12, so the two layers end together.
const (
	droneRate   = 22050
	droneLength = 12
)

// droneWAV is a drone on A2 with the E3 above it, under the scale's first
// note, as 16-bit mono WAV. It is made here rather than bundled: the gallery
// has one recording, the scale, and a layered playback needs a second.
func droneWAV() []byte {
	n := droneRate * droneLength
	var buf bytes.Buffer
	le := binary.LittleEndian
	buf.WriteString("RIFF")
	_ = binary.Write(&buf, le, uint32(36+2*n))
	buf.WriteString("WAVEfmt ")
	_ = binary.Write(&buf, le, struct {
		Size             uint32
		Format, Channels uint16
		Rate, ByteRate   uint32
		Align, Bits      uint16
	}{16, 1, 1, droneRate, 2 * droneRate, 2, 16}) // PCM, mono
	buf.WriteString("data")
	_ = binary.Write(&buf, le, uint32(2*n))
	samples := make([]int16, n)
	for i := range samples {
		t := float64(i) / droneRate
		v := 0.2*math.Sin(2*math.Pi*110*t) + 0.1*math.Sin(2*math.Pi*164.81*t)
		// Half a second's fade at each end, so it neither clicks in nor out.
		v *= min(1, t/0.5, (droneLength-t)/0.5)
		samples[i] = int16(v * math.MaxInt16)
	}
	_ = binary.Write(&buf, le, samples)
	return buf.Bytes()
}

// openLayers opens the scale, as MP3, with the drone under it, as one
// playback, each layer starting at its volume.
func openLayers(scaleVolume, droneVolume float64, opts []mmedia.Option) (*mmedia.AudioPlayback, error) {
	scale, err := audioClips.ReadFile("media/audio/scale.mp3")
	if err != nil {
		return nil, err
	}
	// The first layer is the song: the playback is as long as it is.
	return mmedia.NewAudioPlaybackLayers([]mmedia.Layer{
		{Name: "scale", Reader: bytes.NewReader(scale), Volume: scaleVolume},
		{Name: "drone", Reader: bytes.NewReader(droneWAV()), Volume: droneVolume},
	}, opts...)
}
