package models

import "errors"

var ErrLocationNotFound error = errors.New("location not found")
var ErrJobConfigNotFound error = errors.New("job config not found")
var ErrNotUpdated error = errors.New("no records updated")
