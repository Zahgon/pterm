package pterm

import "errors"

var (
	ErrTerminalSizeNotDetectable = errors.New("terminal size could not be detected - using fallback value")

	ErrHexCodeIsInvalid = errors.New("hex code is not valid")

	ErrKeyWithoutValue = "ERROR: key_without_value"
)
