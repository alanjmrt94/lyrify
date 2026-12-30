//go:build linux

package spotify

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/godbus/dbus/v5"
)

// WatchSpotifyPresence calls onChange whenever the Spotify MPRIS name appears or leaves the bus.
// onChange is invoked once immediately with the current state.
func WatchSpotifyPresence(ctx context.Context, onChange func(present bool)) error {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return fmt.Errorf("mpris watch: bus: %w", err)
	}

	go func() {
		defer conn.Close()
		onChange(SpotifyPresent(conn))

		rule := "type='signal',sender='org.freedesktop.DBus',interface='org.freedesktop.DBus',member='NameOwnerChanged',arg0='" + mprisBusName + "'"
		if call := conn.BusObject().Call("org.freedesktop.DBus.AddMatch", 0, rule); call.Err != nil {
			fmt.Fprintf(os.Stderr, "lyrify: mpris watch: AddMatch: %v (sigo por sondeo)\n", call.Err)
			ticker := time.NewTicker(2 * time.Second)
			defer ticker.Stop()
			var last = SpotifyPresent(conn)
			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					now := SpotifyPresent(conn)
					if now != last {
						last = now
						onChange(now)
					}
				}
			}
		}

		ch := make(chan *dbus.Signal, 8)
		conn.Signal(ch)
		for {
			select {
			case <-ctx.Done():
				return
			case sig, ok := <-ch:
				if !ok {
					return
				}
				if sig == nil || sig.Name != "org.freedesktop.DBus.NameOwnerChanged" || len(sig.Body) < 3 {
					continue
				}
				name, _ := sig.Body[0].(string)
				if name != mprisBusName {
					continue
				}
				newOwner, _ := sig.Body[2].(string)
				onChange(strings.TrimSpace(newOwner) != "")
			}
		}
	}()
	return nil
}
