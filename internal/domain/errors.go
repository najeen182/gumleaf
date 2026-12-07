package domain

import "errors"

// ErrTagNotFound means the registry has no image under that tag.
var ErrTagNotFound = errors.New("tag not found")
