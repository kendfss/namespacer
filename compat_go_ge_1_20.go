//go:build go1.20

package namespacer

import "errors"

// join returns an error that wraps the given errors.
//
// Any nil error values are discarded.
// join returns nil if every value in errs is nil.
// The error formats as the concatenation of the strings obtained
// by calling the Error method of each element of errs, with a newline
// between each string.
//
// A non-nil error returned by join implements the Unwrap() []error method.
func join(errs ...error) error {
	return errors.Join(errs...)
}
