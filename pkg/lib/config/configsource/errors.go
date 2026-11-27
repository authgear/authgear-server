package configsource

import "errors"

var ErrAppNotFound = errors.New("app not found")
var ErrDuplicatedAppID = errors.New("duplicated app ID")

// ErrResourceUpdateConflict means a resource was changed after the checksum
// an update was based on was read.
var ErrResourceUpdateConflict = errors.New("resource update conflict")
