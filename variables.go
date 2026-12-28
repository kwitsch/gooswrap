package gooswrap

import "errors"

// ErrNotVirtual is returned by the methods of [VirtualData] in os mode.
var ErrNotVirtual = errors.New("wrapper is not virtual")
