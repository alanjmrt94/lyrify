//go:build windows

package spotify

import (
	"errors"

	"github.com/go-ole/go-ole"
)

// wrapHRESULT reemplaza el texto FormatMessage de go-ole por el código WinRT.
func wrapHRESULT(err error) error {
	if err == nil {
		return nil
	}
	var oleErr *ole.OleError
	if errors.As(err, &oleErr) {
		return errHRESULT{code: uint32(oleErr.Code())}
	}
	return err
}

type errHRESULT struct {
	code uint32
}

func (e errHRESULT) Error() string {
	return formatHRESULT(e.code)
}
