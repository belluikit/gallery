//go:build ignore && !android && !js

package pages

import (
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"

	"github.com/belluikit/bellui/x/mmedia/v2"
)

// Without audio opens the sample again with WithoutAudio (bellui#1102): the
// old player is closed, the new one plays and the page's buttons drive it,
// and it has no sound device behind it, so no output delay, where the player
// with its sound track has one. Unticked, the sound track is back.
func TestVideoPlayerWithoutAudio(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, nil)
	w.Resize(geo.NewSize(900, 600))
	page := VideoPlayerPage(w)
	w.SetContent(page)
	defer LeavePage()

	find := func() (vp *mmedia.VideoPlayer, box *widget.Check, pause *widget.Button) {
		failed := ""
		bellui.DoAndWait(func() {
			walkTree(page, func(o core.CanvasObject) {
				switch v := o.(type) {
				case *mmedia.VideoPlayer:
					vp = v
				case *widget.Check:
					if v.Text() == "Without audio" {
						box = v
					}
				case *widget.Button:
					if v.Text() == "Pause" {
						pause = v
					}
				case *widget.Label:
					if strings.HasPrefix(v.Text(), "Cannot play") {
						failed = v.Text()
					}
				}
			})
		})
		if failed != "" {
			t.Skipf("the sample does not open: %s", failed)
		}
		return vp, box, pause
	}
	withSound, box, _ := find()
	if withSound == nil || box == nil {
		t.Fatalf("player %v, Without audio box %v", withSound != nil, box != nil)
	}
	eventually(t, "the sample doesn't start playing", withSound.IsPlaying)
	if runtime.GOOS != "windows" { // Windows reports no output delay
		eventually(t, "the sample with its sound track has no output delay", func() bool {
			return withSound.OutputDelay() > 0
		})
	}

	bellui.DoAndWait(func() { box.SetChecked(true) })
	silent, _, pause := find()
	if silent == nil || silent == withSound {
		t.Fatal("Without audio did not open the video again")
	}
	if withSound.IsPlaying() {
		t.Error("the player with sound still plays after Without audio")
	}
	eventually(t, "the video without audio doesn't play", silent.IsPlaying)
	start := silent.CurrentTime()
	time.Sleep(500 * time.Millisecond)
	if silent.CurrentTime() == start {
		t.Error("the video without audio does not move on")
	}
	if d := silent.OutputDelay(); d != 0 {
		t.Errorf("the video without audio has an output delay of %v: a sound device is open", d)
	}
	test.Tap(pause)
	eventually(t, "Pause leaves the video without audio playing", func() bool { return !silent.IsPlaying() })

	bellui.DoAndWait(func() { box.SetChecked(false) })
	again, _, _ := find()
	if again == silent || again == nil {
		t.Fatal("unticking Without audio did not open the video again")
	}
	if runtime.GOOS != "windows" {
		eventually(t, "the video with its sound track back has no output delay", func() bool {
			return again.OutputDelay() > 0
		})
	}
}
