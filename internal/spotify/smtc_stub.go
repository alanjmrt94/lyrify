//go:build !windows

package spotify

import "fmt"

func newSMTCClient() (Client, error) {
	return nil, fmt.Errorf("smtc: solo disponible en Windows")
}
