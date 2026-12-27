//go:build linux

package spotify

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/godbus/dbus/v5"
)

const (
	mprisBusName     = "org.mpris.MediaPlayer2.spotify"
	mprisObjectPath  = "/org/mpris/MediaPlayer2"
	mprisPlayerIface = "org.mpris.MediaPlayer2.Player"
)

// mprisClient reads playback state from the Spotify desktop client via MPRIS.
type mprisClient struct {
	conn *dbus.Conn
	obj  dbus.BusObject

	watchOnce sync.Once
	mu        sync.Mutex
	raw       mprisRaw
	haveRaw   bool
	sampledAt time.Time
}

func (c *mprisClient) Name() string { return "mpris" }

func (c *mprisClient) PlayPause(ctx context.Context) error {
	return c.callPlayer(ctx, "PlayPause")
}

func (c *mprisClient) Next(ctx context.Context) error {
	return c.callPlayer(ctx, "Next")
}

func (c *mprisClient) Previous(ctx context.Context) error {
	return c.callPlayer(ctx, "Previous")
}

func (c *mprisClient) callPlayer(ctx context.Context, method string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if c == nil || c.obj == nil {
		return fmt.Errorf("mpris: %w", ErrUnavailable)
	}
	call := c.obj.Call(mprisPlayerIface+"."+method, 0)
	if call.Err != nil {
		return wrapMPRISUnavailable(call.Err)
	}
	return nil
}

func (c *mprisClient) CurrentPlayback(ctx context.Context) (*PlaybackState, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if c == nil || c.conn == nil {
		return nil, fmt.Errorf("mpris: %w", ErrUnavailable)
	}
	c.ensureWatch()
	if !SpotifyPresent(c.conn) {
		c.clearSnapshot()
		return nil, fmt.Errorf("%w: Spotify no está abierto o no expone MPRIS", ErrUnavailable)
	}
	c.obj = c.conn.Object(mprisBusName, dbus.ObjectPath(mprisObjectPath))

	now := time.Now()
	c.mu.Lock()
	if c.haveRaw && now.Sub(c.sampledAt) < mprisPositionRefresh {
		state, err := c.snapshotLocked(now)
		c.mu.Unlock()
		return state, err
	}
	have := c.haveRaw
	c.mu.Unlock()

	if !have {
		full, err := c.readFull()
		if err != nil {
			return nil, err
		}
		c.mu.Lock()
		c.raw = full
		c.haveRaw = true
		c.sampledAt = time.Now()
		state, err := c.snapshotLocked(c.sampledAt)
		c.mu.Unlock()
		return state, err
	}

	posUs, err := c.readPositionUs()
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	if !c.haveRaw {
		c.mu.Unlock()
		full, err := c.readFull()
		if err != nil {
			return nil, err
		}
		c.mu.Lock()
		c.raw = full
		c.haveRaw = true
	} else {
		c.raw.PositionUs = posUs
	}
	c.sampledAt = time.Now()
	state, err := c.snapshotLocked(c.sampledAt)
	c.mu.Unlock()
	return state, err
}

func (c *mprisClient) snapshotLocked(now time.Time) (*PlaybackState, error) {
	state, err := playbackFromMPRIS(c.raw)
	if err != nil {
		return nil, err
	}
	state.ProgressMs = interpolateProgressMs(state.ProgressMs, c.sampledAt, now, state.IsPlaying, state.DurationMs)
	return state, nil
}

func (c *mprisClient) clearSnapshot() {
	c.mu.Lock()
	c.haveRaw = false
	c.raw = mprisRaw{}
	c.sampledAt = time.Time{}
	c.mu.Unlock()
}

func (c *mprisClient) readFull() (mprisRaw, error) {
	metaVar, err := c.obj.GetProperty(mprisPlayerIface + ".Metadata")
	if err != nil {
		return mprisRaw{}, wrapMPRISUnavailable(err)
	}
	statusVar, err := c.obj.GetProperty(mprisPlayerIface + ".PlaybackStatus")
	if err != nil {
		return mprisRaw{}, wrapMPRISUnavailable(err)
	}
	posUs, err := c.readPositionUs()
	if err != nil {
		return mprisRaw{}, err
	}
	metaMap, ok := metaVar.Value().(map[string]dbus.Variant)
	if !ok {
		return mprisRaw{}, fmt.Errorf("mpris: Metadata con tipo inesperado")
	}
	return mprisRaw{
		Title:      variantString(valueOf(metaMap["xesam:title"])),
		Artists:    variantStrings(valueOf(metaMap["xesam:artist"])),
		Album:      variantString(valueOf(metaMap["xesam:album"])),
		TrackID:    variantString(valueOf(metaMap["mpris:trackid"])),
		LengthUs:   variantInt64(valueOf(metaMap["mpris:length"])),
		PositionUs: posUs,
		Status:     variantString(statusVar.Value()),
	}, nil
}

func (c *mprisClient) readPositionUs() (int64, error) {
	posVar, err := c.obj.GetProperty(mprisPlayerIface + ".Position")
	if err != nil {
		return 0, wrapMPRISUnavailable(err)
	}
	return variantInt64(posVar.Value()), nil
}

func (c *mprisClient) applyMetadataMap(metaMap map[string]dbus.Variant) {
	c.raw.Title = variantString(valueOf(metaMap["xesam:title"]))
	c.raw.Artists = variantStrings(valueOf(metaMap["xesam:artist"]))
	c.raw.Album = variantString(valueOf(metaMap["xesam:album"]))
	c.raw.TrackID = variantString(valueOf(metaMap["mpris:trackid"]))
	c.raw.LengthUs = variantInt64(valueOf(metaMap["mpris:length"]))
}

func valueOf(v dbus.Variant) any {
	if v.Value() == nil {
		return nil
	}
	return v.Value()
}

func wrapMPRISUnavailable(err error) error {
	if err == nil {
		return nil
	}
	msg := err.Error()
	// Typical when Spotify is closed or MPRIS name is missing.
	if strings.Contains(msg, "No such name") ||
		strings.Contains(msg, "was not provided") ||
		strings.Contains(msg, "unknown service") ||
		strings.Contains(msg, "NoReply") {
		return fmt.Errorf("%w: Spotify no está abierto o no expone MPRIS", ErrUnavailable)
	}
	return fmt.Errorf("mpris: %w", err)
}

func newMPRISClient() (Client, error) {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return nil, fmt.Errorf("mpris: no se pudo conectar al bus de sesión D-Bus: %w", err)
	}

	// Lazy: el daemon puede arrancar sin Spotify y esperar NameOwnerChanged.
	client := &mprisClient{
		conn: conn,
		obj:  conn.Object(mprisBusName, dbus.ObjectPath(mprisObjectPath)),
	}
	return client, nil
}

// SpotifyPresent reports whether the Spotify MPRIS name is on the session bus.
func SpotifyPresent(conn *dbus.Conn) bool {
	if conn == nil {
		return false
	}
	var owner string
	if err := conn.BusObject().Call("org.freedesktop.DBus.GetNameOwner", 0, mprisBusName).Store(&owner); err != nil {
		return false
	}
	return owner != ""
}

// SpotifyBusName is the MPRIS well-known name for the Spotify desktop client.
func SpotifyBusName() string { return mprisBusName }

func newPlatformDefaultClient() (Client, error) {
	client, err := newMPRISClient()
	if err != nil {
		// Allow local demo without Spotify when LYRIFY_ALLOW_STUB=1
		if os.Getenv("LYRIFY_ALLOW_STUB") == "1" {
			return StubClient{}, nil
		}
		return nil, err
	}
	return client, nil
}
