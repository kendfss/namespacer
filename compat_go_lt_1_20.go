//go:build !go1.20

package namespacer

import "unsafe"

// join returns an error that wraps the given errors.
//
// This is a compatibility shim for errors.Join (added in Go 1.20).
// When Go 1.20+ is required, this is replaced with errors.Join directly.
//
// Any nil error values are discarded.
// join returns nil if every value in errs is nil.
// The error formats as the concatenation of the strings obtained
// by calling the Error method of each element of errs, with a newline
// between each string.
//
// A non-nil error returned by join implements the Unwrap() []error method.
func join(errs ...error) error {
	n := 0
	for _, err := range errs {
		if err != nil {
			n++
		}
	}
	if n == 0 {
		return nil
	}
	if n == 1 {
		for _, err := range errs {
			if _, ok := err.(interface {
				Unwrap() []error // introduced in go 1.13
			}); ok {
				return err
			}
		}
	}

	e := &joinError{
		errs: make([]error, 0, n),
	}
	for _, err := range errs {
		if err != nil {
			e.errs = append(e.errs, err)
		}
	}
	return e
}

type joinError struct {
	errs []error
}

func (e *joinError) Unwrap() []error {
	return e.errs
}

func (e *joinError) Error() string {
	// Since Join returns nil if every value in errs is nil,
	// e.errs cannot be empty.
	if len(e.errs) == 1 {
		return e.errs[0].Error()
	}

	b := []byte(e.errs[0].Error())
	for _, err := range e.errs[1:] {
		b = append(b, '\n')
		b = append(b, err.Error()...)
	}
	// At this point, b has at least one byte '\n'.
	// Safe conversion: []byte -> string without allocation
	// This is safe because b is not modified after this point
	return *(*string)(unsafe.Pointer(&b))
}
