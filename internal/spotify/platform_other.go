//go:build !linux && !windows

package spotify

import "fmt"

func newPlatformDefaultClient() (Client, error) {
	return nil, fmt.Errorf("sin fuente local en esta plataforma; usá --source=stub o webapi (futuro)")
}
