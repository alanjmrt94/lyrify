//go:build linux

package spotify

import (
	"fmt"
	"os"
	"time"

	"github.com/godbus/dbus/v5"
)

func (c *mprisClient) ensureWatch() {
	if c == nil {
		return
	}
	c.mu.Lock()
	if c.watching {
		c.mu.Unlock()
		return
	}
	c.watching = true
	c.mu.Unlock()
	go c.watchPlayerSignals()
}

func (c *mprisClient) watchPlayerSignals() {
	defer func() {
		c.mu.Lock()
		c.watching = false
		c.mu.Unlock()
	}()

	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		fmt.Fprintf(os.Stderr, "lyrify: mpris signals: bus: %v\n", err)
		return
	}
	defer conn.Close()

	rules := []string{
		"type='signal',sender='" + mprisBusName + "',path='" + mprisObjectPath + "',interface='org.freedesktop.DBus.Properties',member='PropertiesChanged'",
		"type='signal',sender='" + mprisBusName + "',path='" + mprisObjectPath + "',interface='" + mprisPlayerIface + "',member='Seeked'",
	}
	for _, rule := range rules {
		if call := conn.BusObject().Call("org.freedesktop.DBus.AddMatch", 0, rule); call.Err != nil {
			fmt.Fprintf(os.Stderr, "lyrify: mpris signals: AddMatch: %v\n", call.Err)
			return
		}
	}

	ch := make(chan *dbus.Signal, 16)
	conn.Signal(ch)
	for sig := range ch {
		if sig == nil {
			continue
		}
		switch sig.Name {
		case "org.freedesktop.DBus.Properties.PropertiesChanged":
			c.handlePropertiesChanged(sig)
		case mprisPlayerIface + ".Seeked":
			c.handleSeeked(sig)
		}
	}
}

func (c *mprisClient) handlePropertiesChanged(sig *dbus.Signal) {
	if len(sig.Body) < 2 {
		return
	}
	iface, _ := sig.Body[0].(string)
	if iface != mprisPlayerIface {
		return
	}
	changed, _ := sig.Body[1].(map[string]dbus.Variant)
	var invalidated []string
	if len(sig.Body) >= 3 {
		invalidated, _ = sig.Body[2].([]string)
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.haveRaw {
		return
	}
	prevTrack := c.raw.TrackID
	if v, ok := changed["Metadata"]; ok {
		metaMap, ok := v.Value().(map[string]dbus.Variant)
		if !ok {
			c.haveRaw = false
			return
		}
		c.applyMetadataMap(metaMap)
	}
	if v, ok := changed["PlaybackStatus"]; ok {
		c.raw.Status = variantString(v.Value())
		// Pausar/reanudar: forzar lectura de Position en el próximo tick.
		c.sampledAt = time.Time{}
	}
	for _, name := range invalidated {
		if name == "Metadata" || name == "PlaybackStatus" {
			c.haveRaw = false
			return
		}
	}
	if c.raw.TrackID != prevTrack {
		// El caller refresca Position en el próximo poll.
		c.sampledAt = time.Time{}
	}
}

func (c *mprisClient) handleSeeked(sig *dbus.Signal) {
	if len(sig.Body) < 1 {
		return
	}
	pos := variantInt64(sig.Body[0])
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.haveRaw {
		return
	}
	c.raw.PositionUs = pos
	c.sampledAt = time.Now()
}
