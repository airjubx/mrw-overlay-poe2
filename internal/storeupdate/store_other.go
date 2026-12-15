//go:build !windows

package storeupdate

import "errors"

// Store is the Microsoft Store, which exists only on Windows.
type Store struct{ OnUI func(func()) }

func (Store) Available() (bool, error) { return false, errors.ErrUnsupported }
func (Store) Install(uintptr) (Outcome, error) {
	return Failed, errors.ErrUnsupported
}
