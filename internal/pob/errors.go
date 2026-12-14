package pob

import "errors"

// Errors the window words in the player's language; any other error is PoB's
// own message.
var (
	ErrNoCode      = errors.New("paste a Path of Building code")
	ErrLink        = errors.New("this is a link; paste the code itself")
	ErrNotCode     = errors.New("not a Path of Building code")
	ErrNoBuild     = errors.New("load a build first")
	ErrNoItem      = errors.New("paste an item")
	ErrUnavailable = errors.New("Path of Building is not part of this build of the app")
	ErrUnknownItem = errors.New("PoB did not recognise this item (unknown base type)")
	ErrWrongSlot   = errors.New("this item does not fit that slot")
	ErrBuildFailed = errors.New("PoB did not calculate this build")
)

// bridgeErrors are bridge.lua's own messages for the errors above.
var bridgeErrors = map[string]error{
	"PoB did not recognise this item (unknown base type)": ErrUnknownItem,
	"This item does not fit that slot":                    ErrWrongSlot,
	"Load a build first":                                  ErrNoBuild,
	"PoB did not calculate this build":                    ErrBuildFailed,
}

func bridgeError(msg string) error {
	if err, ok := bridgeErrors[msg]; ok {
		return err
	}
	return errors.New(msg)
}
