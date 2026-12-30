//go:build ignore && !js

package pages

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"io"
	"runtime"
	"strings"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/dialog"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"

	"github.com/belluikit/bellui/x/mmedia/v2"
)

// audioClips are a 12-second rising whole-tone scale from A3, one note per
// second, made for this gallery (no third-party audio), in each format the
// page offers. A note per second makes a seek audible: after a seek to 0:05
// the sixth note plays.
//
//go:embed media/audio/scale.*
var audioClips embed.FS

// audioFormats lists the bundled clips in the order the page offers them.
var audioFormats = []struct{ label, file string }{
	{"MP3", "scale.mp3"},
	{"AAC (m4a)", "scale.m4a"},
	{"Ogg Vorbis", "scale.ogg"},
	{"Opus", "scale.opus"},
	{"FLAC", "scale.flac"},
	{"WAV", "scale.wav"},
}

// AudioPages returns the audio-only player, which runs wherever FFmpeg links:
// desktop, iOS and Android. The web build gets the stub in audio_pages_js.go.
func AudioPages() []PageDef {
	return []PageDef{{Name: "Audio Player", Icon: theme.VolumeUpIcon(), New: AudioPlayerPage}}
}

// AudioPlayerPage demos x/mmedia's audio-only player: the bundled clip in each
// format, any local file, and network streams by URL, with loop and auto-play
// switches and a log of what the player reports. It also shows the network
// buffer, on the clip fetched from a server inside the app; a layered
// playback, the scale with a drone under it; and the sound device's delay.
func AudioPlayerPage(w bellui.Window) core.CanvasObject {
	slot := container.NewStack()
	position := widget.NewLabel("")
	delay := widget.NewLabel("")
	delay.SetWrapping(bellui.TextWrapWord)
	logLines := []string{}
	events := widget.NewLabel("")
	events.SetWrapping(bellui.TextWrapWord)
	logf := func(format string, args ...any) {
		line := time.Now().Format("15:04:05") + "  " + fmt.Sprintf(format, args...)
		logLines = append([]string{line}, logLines...)
		if len(logLines) > 8 {
			logLines = logLines[:8]
		}
		events.SetText(strings.Join(logLines, "\n"))
	}

	loop := widget.NewCheck("Loop", nil)
	autoPlay := widget.NewCheck("Auto-play", nil)
	autoPlay.SetChecked(true)

	var current *mmedia.AudioPlayer
	var source io.Closer              // a reader the current player reads through, if any
	var layered *mmedia.AudioPlayback // the layered playback current shows; current does not own it
	var server *clipServer            // started when a clip is first fetched over HTTP
	closeCurrent := func() {
		if current != nil {
			current.Close()
			current = nil
		}
		if layered != nil {
			layered.Close()
			layered = nil
		}
		if source != nil {
			_ = source.Close()
			source = nil
		}
	}
	loop.SetOnChanged(func(on bool) {
		if current != nil {
			current.SetLoop(on)
		}
	})
	OnLeave(func() {
		closeCurrent()
		if server != nil {
			server.Close()
			server = nil
		}
	})

	// options are rebuilt for each source so the switches apply to it.
	options := func() []mmedia.Option {
		opts := []mmedia.Option{
			mmedia.WithOnEnd(func() { bellui.Do(func() { logf("ended") }) }),
			mmedia.WithOnError(func(err error) { bellui.Do(func() { logf("error: %v", err) }) }),
			mmedia.WithOnTimeUpdate(func(cur, total time.Duration) {
				bellui.Do(func() {
					position.SetText(formatClock(cur) + " / " + formatClock(total))
					if current != nil {
						delay.SetText(outputDelayText(current.OutputDelay()))
					}
				})
			}),
		}
		if loop.Checked() {
			opts = append(opts, mmedia.WithLoop())
		}
		if autoPlay.Checked() {
			opts = append(opts, mmedia.WithAutoPlay())
		}
		return opts
	}
	show := func(name string, open func([]mmedia.Option) (*mmedia.AudioPlayer, error)) {
		closeCurrent()
		position.SetText("")
		delay.SetText("")
		ap, err := open(options())
		if err != nil {
			Show(slot, widget.NewLabel("Cannot play "+name+": "+err.Error()))
			logf("cannot open %s: %v", name, err)
			return
		}
		current = ap
		Show(slot, ap)
		logf("opened %s (%s)", name, formatClock(ap.Duration()))
	}

	// buffer is how far ahead an http(s) file is fetched: given to each one
	// opened, and changed on the one playing by the Metered network switch.
	buffer := usualBuffer
	overHTTP := widget.NewCheck("Fetch the clip over HTTP", nil)
	playClip := func(i int) {
		f := audioFormats[i]
		if overHTTP.Checked() {
			if server == nil {
				s, err := startClipServer()
				if err != nil {
					logf("cannot start the clip server: %v", err)
					return
				}
				server = s
				logf("serving the clips at %s", s.base)
			}
			u := server.url(f.file)
			show(f.label+" clip over HTTP", func(opts []mmedia.Option) (*mmedia.AudioPlayer, error) {
				return mmedia.NewAudioPlayerURL(u, append(opts, mmedia.WithNetworkBuffer(buffer))...)
			})
			return
		}
		data, err := audioClips.ReadFile("media/audio/" + f.file)
		if err != nil {
			logf("cannot read %s: %v", f.file, err)
			return
		}
		show(f.label+" clip", func(opts []mmedia.Option) (*mmedia.AudioPlayer, error) {
			return mmedia.NewAudioPlayer(bytes.NewReader(data), opts...)
		})
	}

	labels := make([]string, len(audioFormats))
	for i, f := range audioFormats {
		labels[i] = f.label
	}
	format := widget.NewSelect(labels, nil)
	selectedClip := func() int { return max(0, format.SelectedIndex()) }
	format.SetOnChanged(func(string) { playClip(selectedClip()) })
	overHTTP.SetOnChanged(func(bool) { playClip(selectedClip()) })

	url := widget.NewEntry()
	url.SetPlaceHolder("http://… or https://… (a file or an HLS playlist)")
	playURL := widget.NewButtonWithIcon("Play URL", theme.MediaPlayIcon(), func() {
		u := strings.TrimSpace(url.Text())
		if u == "" {
			return
		}
		show(u, func(opts []mmedia.Option) (*mmedia.AudioPlayer, error) {
			return mmedia.NewAudioPlayerURL(u, append(opts, mmedia.WithNetworkBuffer(buffer))...)
		})
	})
	url.SetOnSubmitted(func(string) { playURL.OnTapped()() })

	openFile := widget.NewButtonWithIcon("Open file…", theme.FolderOpenIcon(), func() {
		dialog.ShowFileOpen(func(r bellui.URIReadCloser, err error) {
			if err != nil {
				logf("cannot open the file: %v", err)
				return
			}
			if r == nil {
				logf("no file chosen")
				return
			}
			// Read it through the dialog's reader, which seeks on every
			// platform, and close it with the player: on iOS the reader holds
			// the access a file picked from outside the app needs.
			show(r.URI().Name(), func(opts []mmedia.Option) (*mmedia.AudioPlayer, error) {
				return mmedia.NewAudioPlayer(r, opts...)
			})
			if current != nil {
				source = r
			} else {
				_ = r.Close()
			}
		}, w)
	})

	bufferLine := widget.NewLabel(describeBuffer(buffer))
	bufferLine.SetWrapping(bellui.TextWrapWord)
	bufferResult := widget.NewLabel("")
	bufferResult.SetWrapping(bellui.TextWrapWord)
	metered := widget.NewCheck("Metered network", func(on bool) {
		buffer = usualBuffer
		if on {
			buffer = meteredBuffer
		}
		bufferLine.SetText(describeBuffer(buffer))
		if current == nil {
			return
		}
		// It fails with ErrNoNetworkBuffer for media not fetched this way:
		// a clip read from memory, a local file, an HLS playlist.
		switch err := current.SetNetworkBuffer(buffer); {
		case err == nil:
			bufferResult.SetText("Changed for the file playing.")
		case errors.Is(err, mmedia.ErrNoNetworkBuffer):
			bufferResult.SetText("The file playing is not fetched over the network, so it has no buffer to change.")
		default:
			bufferResult.SetText(err.Error())
		}
	})
	network := widget.NewCard("Network buffer", "For http and https files", container.NewVBox(
		note("How far ahead a network file is fetched. Less saves data on a metered network; more rides out a longer gap. "+
			"Fetch the clip over HTTP plays it from a small web server inside the app, on this device only. "+
			"The clips are small, so each is fetched whole at once."),
		overHTTP, metered, bufferLine, bufferResult,
	))

	// The layers' volumes, as they start and while they play.
	scaleVolume := widget.NewSlider(0, 1)
	scaleVolume.SetStep(0.05)
	scaleVolume.SetValue(1)
	scaleVolume.SetOnChanged(func(v float64) {
		if layered != nil {
			layered.SetLayerVolume("scale", v)
		}
	})
	droneVolume := widget.NewSlider(0, 1)
	droneVolume.SetStep(0.05)
	droneVolume.SetValue(0.5)
	droneVolume.SetOnChanged(func(v float64) {
		if layered != nil {
			layered.SetLayerVolume("drone", v)
		}
	})
	playLayers := widget.NewButtonWithIcon("Play the layers", theme.MediaPlayIcon(), func() {
		var pb *mmedia.AudioPlayback
		show("the scale with a drone", func(opts []mmedia.Option) (*mmedia.AudioPlayer, error) {
			var err error
			pb, err = openLayers(scaleVolume.Value(), droneVolume.Value(), opts)
			if err != nil {
				return nil, err
			}
			// One set of controls for every layer.
			return mmedia.NewAudioPlayerFor(pb), nil
		})
		if current != nil {
			layered = pb
		}
	})
	layers := widget.NewCard("Layers", "Two files played as one", container.NewVBox(
		note("The scale, an MP3, with a drone under it, a WAV made by the app. They play as one, kept on the same sample. "+
			"Each slider sets one layer's volume, also while it plays."),
		widget.NewForm(widget.NewFormItem("Scale", scaleVolume), widget.NewFormItem("Drone", droneVolume)),
		playLayers,
	))

	controls := container.NewVBox(
		widget.NewForm(widget.NewFormItem("Bundled clip", format)),
		container.NewBorder(nil, nil, nil, playURL, url),
		container.NewHBox(openFile, loop, autoPlay),
	)
	log := widget.NewCard("Player events", "Newest first", events)

	format.SetSelected(audioFormats[0].label)
	return container.NewVBox(controls, slot, position, delay, network, layers, log)
}

// outputDelayText says how far the sound lags what the player has handed the
// sound device. The player's time already allows for it.
func outputDelayText(d time.Duration) string {
	if runtime.GOOS == "windows" {
		return "Output delay: not reported on Windows, so the time runs that far ahead of the sound."
	}
	return fmt.Sprintf("Output delay: %d ms. The time shown is what you hear: it already allows for it.", d.Milliseconds())
}

// formatClock renders d as m:ss.
func formatClock(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	s := int(d.Round(time.Second) / time.Second)
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}
