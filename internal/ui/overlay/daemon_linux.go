//go:build linux

package overlay

import (
	"errors"
	"fmt"
	"os"
	"sync"
	"sync/atomic"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/introspect"
	"github.com/godbus/dbus/v5/prop"
)

const (
	daemonBusName    = "org.lyrify.Daemon"
	daemonObjectPath = "/org/lyrify/Daemon"
	daemonInterface  = "org.lyrify.Daemon"
)

var errDaemonMissing = errors.New("daemon: Lyrify no está en ejecución")

type daemonAPI struct {
	mu   sync.Mutex
	conn *dbus.Conn
}

func senderUID(conn *dbus.Conn, sender dbus.Sender) (uint32, error) {
	var uid uint32
	err := conn.BusObject().Call("org.freedesktop.DBus.GetConnectionUnixUser", 0, string(sender)).Store(&uid)
	return uid, err
}

func (d *daemonAPI) allow(sender dbus.Sender) *dbus.Error {
	if d.conn == nil || sender == "" {
		return dbus.NewError("org.lyrify.Daemon.Error.Denied", []interface{}{"emisor D-Bus no válido"})
	}
	uid, err := senderUID(d.conn, sender)
	if err != nil || uid != uint32(os.Getuid()) {
		return dbus.NewError("org.lyrify.Daemon.Error.Denied", []interface{}{"solo el mismo usuario puede controlar Lyrify"})
	}
	return nil
}

func nameOwnerSameUser(conn *dbus.Conn, name string) bool {
	var owner string
	if err := conn.BusObject().Call("org.freedesktop.DBus.GetNameOwner", 0, name).Store(&owner); err != nil || owner == "" {
		return false
	}
	uid, err := senderUID(conn, dbus.Sender(owner))
	return err == nil && uid == uint32(os.Getuid())
}

func (d *daemonAPI) Ping(sender dbus.Sender) (string, *dbus.Error) {
	if err := d.allow(sender); err != nil {
		return "", err
	}
	return "ok", nil
}

func (d *daemonAPI) Show(sender dbus.Sender) *dbus.Error {
	if err := d.allow(sender); err != nil {
		return err
	}
	setOverlayVisible(true)
	return nil
}

func (d *daemonAPI) Hide(sender dbus.Sender) *dbus.Error {
	if err := d.allow(sender); err != nil {
		return err
	}
	setOverlayVisible(false)
	return nil
}

func (d *daemonAPI) Quit(sender dbus.Sender) *dbus.Error {
	if err := d.allow(sender); err != nil {
		return err
	}
	requestOverlayQuit()
	return nil
}

func (d *daemonAPI) OpenSettings(sender dbus.Sender) *dbus.Error {
	if err := d.allow(sender); err != nil {
		return err
	}
	openOverlaySettings()
	return nil
}

func openOverlaySettings() {
	setOverlayVisible(true)
	COpenSettings()
}

func daemonCall(method string) error {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return fmt.Errorf("daemon: bus: %w", err)
	}
	defer conn.Close()

	var hasOwner bool
	if err := conn.BusObject().Call("org.freedesktop.DBus.NameHasOwner", 0, daemonBusName).Store(&hasOwner); err != nil {
		return fmt.Errorf("daemon: NameHasOwner: %w", err)
	}
	if !hasOwner {
		return errDaemonMissing
	}
	return conn.Object(daemonBusName, daemonObjectPath).Call(daemonInterface+"."+method, 0).Err
}

// RequestQuit asks a running daemon to exit. No-op if Lyrify is not running.
func RequestQuit() error {
	err := daemonCall("Quit")
	if errors.Is(err, errDaemonMissing) {
		return nil
	}
	return err
}

// TryOpenSettings asks a running daemon to open Options. False if none is running.
func TryOpenSettings() bool {
	return daemonCall("OpenSettings") == nil
}

var (
	spotifyPresent atomic.Bool
	overlayVisible atomic.Bool
	daemonProps    *prop.Properties
)

func setSpotifyPresent(present bool) {
	spotifyPresent.Store(present)
	if daemonProps != nil {
		daemonProps.SetMust(daemonInterface, "SpotifyPresent", present)
	}
}

func setOverlayVisible(visible bool) {
	overlayVisible.Store(visible)
	if visible {
		CShowOverlay()
	} else {
		CHideOverlay()
	}
	if daemonProps != nil {
		daemonProps.SetMust(daemonInterface, "Visible", visible)
	}
}

func requestOverlayQuit() {
	CQuitOverlay()
}

// claimDaemonBus takes org.lyrify.Daemon. If taken, asks the other instance to Show and returns ErrAlreadyRunning.
func claimDaemonBus() (*dbus.Conn, error) {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return nil, fmt.Errorf("daemon: bus: %w", err)
	}

	reply, err := conn.RequestName(daemonBusName, dbus.NameFlagDoNotQueue)
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("daemon: RequestName: %w", err)
	}
	if reply != dbus.RequestNameReplyPrimaryOwner {
		if nameOwnerSameUser(conn, daemonBusName) {
			_ = conn.Object(daemonBusName, daemonObjectPath).Call(daemonInterface+".Show", 0).Store()
		}
		_ = conn.Close()
		return nil, ErrAlreadyRunning
	}

	api := &daemonAPI{conn: conn}
	props, err := prop.Export(conn, daemonObjectPath, prop.Map{
		daemonInterface: {
			"Visible": {
				Value:    false,
				Writable: false,
				Emit:     prop.EmitTrue,
			},
			"SpotifyPresent": {
				Value:    false,
				Writable: false,
				Emit:     prop.EmitTrue,
			},
		},
	})
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("daemon: props: %w", err)
	}
	daemonProps = props

	if err := conn.Export(api, daemonObjectPath, daemonInterface); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("daemon: export: %w", err)
	}

	node := &introspect.Node{
		Name: daemonObjectPath,
		Interfaces: []introspect.Interface{
			introspect.IntrospectData,
			prop.IntrospectData,
			{
				Name: daemonInterface,
				Methods: []introspect.Method{
					{Name: "Ping"},
					{Name: "Show"},
					{Name: "Hide"},
					{Name: "Quit"},
					{Name: "OpenSettings"},
				},
				Properties: props.Introspection(daemonInterface),
			},
		},
	}
	if err := conn.Export(introspect.NewIntrospectable(node), daemonObjectPath, "org.freedesktop.DBus.Introspectable"); err != nil {
		fmt.Fprintf(os.Stderr, "lyrify: daemon introspect: %v\n", err)
	}

	fmt.Fprintf(os.Stderr, "lyrify: daemon D-Bus %s listo\n", daemonBusName)
	return conn, nil
}
