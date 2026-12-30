//go:build ignore && !android && !js

package pages

import (
	"bytes"
	"fmt"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"

	"github.com/belluikit/bellui/x/mmedia/v2"
)

// VideoPlayerPage shows x/mmedia's VideoPlayer, the bare video surface
// (gallery#47). Unlike MediaPlayer it has no transport controls of its own, so
// the page makes them: Play, Pause and Stop buttons and a clock fed by
// WithOnTimeUpdate. It reads the bundled sample from memory, the io.Reader form,
// where the Media Player page opens it by path. Without audio opens it again
// with WithoutAudio (bellui#1102).
func VideoPlayerPage(_ bellui.Window) core.CanvasObject {
	clock := widget.NewLabel("0:00 / 0:00")
	slot := container.NewStack()
	var vp *mmedia.VideoPlayer
	closePlayer := func() {
		if vp != nil {
			vp.Close()
			vp = nil
		}
	}
	open := func(withoutAudio bool) {
		closePlayer()
		opts := []mmedia.Option{
			mmedia.WithAutoPlay(), mmedia.WithLoop(),
			mmedia.WithOnTimeUpdate(func(current, total time.Duration) {
				bellui.Do(func() { clock.SetText(clockText(current) + " / " + clockText(total)) })
			}),
		}
		if withoutAudio {
			// The sound track is left out: no audio device is opened.
			opts = append(opts, mmedia.WithoutAudio())
		}
		p, err := mmedia.NewVideoPlayer(bytes.NewReader(sampleVideo), opts...)
		if err != nil {
			Show(slot, widget.NewLabel("Cannot play the sample video: "+err.Error()))
			return
		}
		vp = p
		Show(slot, p)
	}
	OnLeave(closePlayer)
	open(false)

	play := widget.NewButtonWithIcon("Play", theme.MediaPlayIcon(), func() {
		if vp != nil {
			vp.Play()
		}
	})
	pause := widget.NewButtonWithIcon("Pause", theme.MediaPauseIcon(), func() {
		if vp != nil {
			vp.Pause()
		}
	})
	stop := widget.NewButtonWithIcon("Stop", theme.MediaStopIcon(), func() {
		if vp != nil {
			vp.Stop()
		}
	})
	withoutAudio := widget.NewCheck("Without audio", open)
	controls := container.NewVBox(container.NewHBox(play, pause, stop, clock), withoutAudio)

	return container.NewBorder(
		note("VideoPlayer draws only the video. These buttons and the clock are the page's own, calling Play, Pause and Stop and listening with WithOnTimeUpdate. "+
			"Without audio opens the video again with WithoutAudio: its sound track is left out and no audio device is opened, "+
			"for a clip shown muted beside other sound. The sample's track is silent, so it sounds the same."),
		controls, nil, nil, slot)
}

// clockText is d as minutes and seconds.
func clockText(d time.Duration) string {
	s := int(d.Round(time.Second) / time.Second)
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}
