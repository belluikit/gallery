//go:build ignore && !js

package pages

import (
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"time"

	"github.com/belluikit/bellui/x/mmedia/v2"
)

// clipServer serves the bundled clips over HTTP from inside the app, so the
// Audio Player page can play one as a network file: x/mmedia's network buffer
// applies to http and https files only. It listens on the loopback address,
// so nothing off the device reaches it. The web build has no Audio Player page
// (x/mmedia links FFmpeg through cgo), and no server.
type clipServer struct {
	srv  *http.Server
	base string
}

// startClipServer serves the clips on a free loopback port until Close.
func startClipServer() (*clipServer, error) {
	clips, err := fs.Sub(audioClips, "media/audio")
	if err != nil {
		return nil, err
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	// FileServerFS answers Range requests, which a network read seeks with.
	srv := &http.Server{Handler: http.FileServerFS(clips), ReadHeaderTimeout: 5 * time.Second}
	go func() { _ = srv.Serve(ln) }()
	return &clipServer{srv: srv, base: "http://" + ln.Addr().String() + "/"}, nil
}

// url is where the server serves the clip file.
func (c *clipServer) url(file string) string { return c.base + file }

// Close stops the server and drops its connections.
func (c *clipServer) Close() { _ = c.srv.Close() }

// The page's two network buffers: the usual one, and a smaller one for a
// metered network, where data costs money.
var (
	usualBuffer   = mmedia.NetworkBuffer{Prefetch: 5 * time.Second, Ahead: 30 * time.Second, MaxBytes: 2 << 20}
	meteredBuffer = mmedia.NetworkBuffer{Prefetch: 5 * time.Second, Ahead: 10 * time.Second, MaxBytes: 512 << 10}
)

// describeBuffer says what nb fetches, in a line.
func describeBuffer(nb mmedia.NetworkBuffer) string {
	return fmt.Sprintf("Fetches %s before playing, then keeps %s ahead, at most %s.",
		nb.Prefetch, nb.Ahead, byteSize(nb.MaxBytes))
}

// byteSize is n in KiB or MiB.
func byteSize(n int64) string {
	if n >= 1<<20 && n%(1<<20) == 0 {
		return fmt.Sprintf("%d MiB", n>>20)
	}
	return fmt.Sprintf("%d KiB", n>>10)
}
