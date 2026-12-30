//go:build ignore && !js

package main

import (
	"slices"
	"testing"

	"github.com/belluikit/gallery/pages"
)

// The drawer has the audio player on every platform but the web. It waits for
// x/mmedia on Bellui v2, as the page does: see pages/pending.go.
func TestPageRegistryHasAudio(t *testing.T) {
	if !slices.ContainsFunc(pageRegistry(), func(p pages.PageDef) bool { return p.Name == "Audio Player" }) {
		t.Error("Audio Player is missing from this build's pages")
	}
}
