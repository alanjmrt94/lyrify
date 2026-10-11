//go:build !linux

package spotify

import "fmt"

func newMPRISClient() (Client, error) {
	return nil, fmt.Errorf("mpris: solo disponible en Linux")
}
