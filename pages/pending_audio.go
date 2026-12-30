//go:build !ignore && !js

package pages

// AudioPages returns no destinations until x/mmedia is on Bellui v2. See pending.go.
func AudioPages() []PageDef { return nil }
