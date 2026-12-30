//go:build ignore && !js

package pages

import (
	"bytes"
	"math"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"

	"github.com/belluikit/bellui/x/mmedia/v2"
)

// Every bundled clip plays through x/mmedia's audio player to its end: opened
// from memory, as the page does, sought to a second before the end, and the
// end reported. A clip that would not decode, or a format the bundled FFmpeg
// lacks, fails here instead of on a device.
func TestAudioClipsPlayToTheirEnd(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	for _, f := range audioFormats {
		t.Run(f.label, func(t *testing.T) {
			data, err := audioClips.ReadFile("media/audio/" + f.file)
			if err != nil {
				t.Fatal(err)
			}
			ended := make(chan struct{}, 1)
			ap, err := mmedia.NewAudioPlayer(bytes.NewReader(data),
				mmedia.WithOnEnd(func() { ended <- struct{}{} }))
			if err != nil {
				if strings.Contains(err.Error(), "audio device") {
					t.Skipf("no audio device: %v", err)
				}
				t.Fatal(err)
			}
			defer ap.Close()
			if d := ap.Duration(); d < 11*time.Second || d > 13*time.Second {
				t.Fatalf("duration %v, want the clip's 12 s", d)
			}
			ap.Play()
			ap.Seek(11 * time.Second)
			select {
			case <-ended:
			case <-time.After(5 * time.Second):
				t.Fatalf("no end within 5 s of seeking to 11 s (at %v)", ap.CurrentTime())
			}
		})
	}
}

// The page builds on its first clip, and leaving it closes the player.
func TestAudioPlayerPageBuildsAndLeaves(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	w := test.NewWindow(nil)
	defer w.Close()
	w.Resize(geo.NewSize(900, 700))

	w.SetContent(AudioPlayerPage(w))
	LeavePage()
	LeavePage()
}

// audioPage builds the Audio Player page in a window and finds its parts by
// their text. It skips when the first clip cannot open the audio device.
type audioPage struct {
	page    core.CanvasObject
	checks  map[string]*widget.Check
	buttons map[string]*widget.Button
	sliders []*widget.Slider // the layers' volume sliders
}

func newAudioPage(t *testing.T) *audioPage {
	t.Helper()
	w := test.NewTempWindow(t, nil)
	w.Resize(geo.NewSize(900, 900))
	p := &audioPage{page: AudioPlayerPage(w), checks: map[string]*widget.Check{}, buttons: map[string]*widget.Button{}}
	w.SetContent(p.page)
	t.Cleanup(LeavePage)
	walkTree(p.page, func(o core.CanvasObject) {
		switch v := o.(type) {
		case *widget.Check:
			p.checks[v.Text] = v
		case *widget.Button:
			p.buttons[v.Text] = v
		case *widget.Form:
			for _, item := range v.Items() {
				if s, ok := item.Widget.(*widget.Slider); ok {
					p.sliders = append(p.sliders, s)
				}
			}
		case *widget.Label:
			if strings.HasPrefix(v.Text(), "Cannot play") && strings.Contains(v.Text(), "audio device") {
				t.Skipf("no audio device: %s", v.Text())
			}
		}
	})
	return p
}

// label is the text of the first label under the page that starts with prefix.
func (p *audioPage) label(prefix string) string {
	text := ""
	bellui.DoAndWait(func() {
		walkTree(p.page, func(o core.CanvasObject) {
			if l, ok := o.(*widget.Label); ok && text == "" && strings.HasPrefix(l.Text(), prefix) {
				text = l.Text()
			}
		})
	})
	return text
}

// player is the AudioPlayer the page shows.
func (p *audioPage) player() *mmedia.AudioPlayer {
	var ap *mmedia.AudioPlayer
	walkTree(p.page, func(o core.CanvasObject) {
		if v, ok := o.(*mmedia.AudioPlayer); ok {
			ap = v
		}
	})
	return ap
}

// The clip fetched over HTTP comes from the page's own loopback server,
// through a network buffer the Metered network switch changes as it plays.
// A clip read from memory has none, and the page says so. Leaving the page
// stops the server (#1679).
func TestAudioNetworkBuffer(t *testing.T) {
	test.NewTempApp(t)
	p := newAudioPage(t)
	overHTTP, metered := p.checks["Fetch the clip over HTTP"], p.checks["Metered network"]
	if overHTTP == nil || metered == nil {
		t.Fatalf("Fetch over HTTP %v, Metered network %v", overHTTP != nil, metered != nil)
	}

	test.Tap(overHTTP)
	events := ""
	walkTree(p.page, func(o core.CanvasObject) {
		if l, ok := o.(*widget.Label); ok && strings.Contains(l.Text(), "serving the clips at ") {
			events = l.Text()
		}
	})
	_, after, ok := strings.Cut(events, "serving the clips at ")
	if !ok {
		t.Fatalf("no server address in the events: %q", events)
	}
	base, _, _ := strings.Cut(after, "\n")
	if !strings.HasPrefix(base, "http://127.0.0.1:") {
		t.Fatalf("the clips are served at %q, not on the loopback address", base)
	}
	if !strings.Contains(events, "opened MP3 clip over HTTP (0:12)") {
		t.Fatalf("the clip over HTTP did not open: %q", events)
	}

	if want := "Fetches 5s before playing, then keeps 30s ahead, at most 2 MiB."; p.label("Fetches") != want {
		t.Errorf("buffer line %q, want %q", p.label("Fetches"), want)
	}
	test.Tap(metered)
	if got := p.label("Changed for"); got != "Changed for the file playing." {
		t.Errorf("Metered network on the clip over HTTP: %q", p.label("The file playing"))
	}
	if want := "Fetches 5s before playing, then keeps 10s ahead, at most 512 KiB."; p.label("Fetches") != want {
		t.Errorf("metered buffer line %q, want %q", p.label("Fetches"), want)
	}

	test.Tap(overHTTP) // back to the clip in memory
	test.Tap(metered)
	if got := p.label("The file playing"); !strings.Contains(got, "not fetched over the network") {
		t.Errorf("Metered network on a clip in memory says %q", got)
	}

	LeavePage()
	if resp, err := http.Get(base + "scale.mp3"); err == nil {
		resp.Body.Close()
		t.Errorf("the clip server still answers after the page is left: %s", resp.Status)
	}
}

// Play the layers plays the scale with the drone as one playback, as long as
// the scale, each layer at its slider's volume; a slider moved while it plays
// changes its layer (#1544). The page shows the sound device's delay
// (#1530).
func TestAudioLayersAndDelay(t *testing.T) {
	test.NewTempApp(t)
	p := newAudioPage(t)
	play := p.buttons["Play the layers"]
	if play == nil || len(p.sliders) != 2 {
		t.Fatalf("Play the layers %v, %d sliders", play != nil, len(p.sliders))
	}
	scale, drone := p.sliders[0], p.sliders[1]

	test.Tap(play)
	ap := p.player()
	if ap == nil || ap.Playback() == nil {
		t.Fatal("Play the layers shows no player")
	}
	pb := ap.Playback()
	if d := pb.Duration(); d < 11*time.Second || d > 13*time.Second {
		t.Errorf("the layers play for %v, want the scale's 12 s", d)
	}
	if pb.LayerVolume("scale") != 1 || pb.LayerVolume("drone") != 0.5 {
		t.Errorf("layer volumes %v and %v, want the sliders' 1 and 0.5", pb.LayerVolume("scale"), pb.LayerVolume("drone"))
	}
	bellui.DoAndWait(func() { drone.SetValue(0.2); scale.SetValue(0.6) })
	near := func(a, b float64) bool { return math.Abs(a-b) < 1e-9 }
	if !near(pb.LayerVolume("scale"), 0.6) || !near(pb.LayerVolume("drone"), 0.2) {
		t.Errorf("after the sliders moved: %v and %v, want 0.6 and 0.2", pb.LayerVolume("scale"), pb.LayerVolume("drone"))
	}

	eventually(t, "the layers don't play", pb.IsPlaying)
	eventually(t, "the page never shows the output delay", func() bool {
		return strings.HasPrefix(p.label("Output delay:"), "Output delay:")
	})

	LeavePage()
	eventually(t, "leaving the page leaves the layers playing", func() bool { return !pb.IsPlaying() })
}

// The drone is a 12-second 16-bit mono WAV that FFmpeg opens.
func TestDroneWAV(t *testing.T) {
	test.NewTempApp(t)
	pb, err := mmedia.NewAudioPlayback(bytes.NewReader(droneWAV()))
	if err != nil {
		if strings.Contains(err.Error(), "audio device") {
			t.Skipf("no audio device: %v", err)
		}
		t.Fatal(err)
	}
	defer pb.Close()
	if d := pb.Duration(); d != 12*time.Second {
		t.Errorf("the drone lasts %v, want 12 s", d)
	}
}

// The Audio Player page fits a 360 dp phone, inside the padding main.go puts
// round it.
func TestAudioPlayerPageFitsAPhone(t *testing.T) {
	a := test.NewTempApp(t)
	a.Settings().SetTheme(theme.DefaultTheme())
	w := test.NewTempWindow(t, nil)
	page := AudioPlayerPage(w)
	defer LeavePage()
	got := container.NewPadded(page).MinSize().Width
	if got > 360 {
		t.Errorf("the Audio Player page needs %.0f dp with its padding, more than a phone's 360", got)
	}
}
