package namespacer

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
)

type (
	// LocalFS is a directory-change-safe, and hopefully backwards compatible, wrapper for the local file system
	LocalFS struct{}
	// Guard instancess allow users to specify which files must be protected from collisions. info should never be nil, file a bug report if you ever find that it is
	Guard func(index uint, info fs.FileInfo) bool
	// Option instances allow the user to customize library behaviour
	Option struct {
		fn func(*NameSpacer)
	}
	// ErrorPolicy defines how errors are handled in (function|method)s named All{,Must}
	ErrorPolicy uint8
	// NameSpacer instances handle the spacing of path names by checking for existing matches
	// instances are thread-safe for concurrent use.
	//
	// Concurrency guarantees:
	//   - Multiple Space() calls can run concurrently (read lock)
	//   - Apply() blocks all operations (write lock)
	//   - Configuration changes are atomic
	//   - Clone() provides snapshot isolation
	//
	// For high-throughput scenarios, consider creating separate
	// instances or using Clone() to create read-only copies.
	NameSpacer struct {
		mt     *sync.RWMutex                            // to prevent inconsistencies from post-creation option-application
		format string                                   // Pattern that spaced names should follow. "_%v" is easier to parse but " (%v)" is common to major OSs.
		index  uint                                     // Starting index for collision evasion. For most uses it is best to set this equal to 2.
		sys    fs.FS                                    // the file system to check arguments against
		stat   func(fs.FS, string) (fs.FileInfo, error) // retrieves file information from an arbitrary file system
		guard  Guard
	}
)

var _ fs.FS = LocalFS{}

const (
	DefaultFormat = "_%d" // the default format string used by this library
	DefaultIndex  = 2     // the default starting index for new file-names in this library
)

const (
	ContinueOnError ErrorPolicy = iota
	ReturnOnError
)

func (ep ErrorPolicy) String() string {
	switch ep {
	case ContinueOnError:
		return "ContinueOnError"
	case ReturnOnError:
		return "ReturnOnError"
	default:
		return fmt.Sprintf("%T(%d)", ep, ep)
	}
}

// New initializes a new namespacer with the given, or default, options
func New(opts ...Option) *NameSpacer {
	ns := &NameSpacer{
		format: DefaultFormat,
		index:  DefaultIndex,
		sys:    LocalFS{},
		guard:  GuardNotNil,
		stat:   fs.Stat,
		mt:     new(sync.RWMutex),
	}
	return ns.Apply(opts...)
}

// SpacedName is a wrapper on Space
// Deprecated: please use Space(path)
func SpacedName(path string) (string, error) {
	return SpacedName2(path, DefaultFormat)
}

// SpacedName2 ...
// Deprecated: please use Space(path, must(WithFormat(...)))
func SpacedName2(path, format string) (string, error) {
	return SpacedName3(path, format, DefaultIndex)
}

// SpacedName3 ...
// Deprecated: please use Space(path, must(WithFormat(...)), WithIndex(...))
func SpacedName3(path, format string, index uint) (string, error) {
	return SpacedName4(path, format, index, LocalFS{})
}

// SpacedName4 ...
// Deprecated: please use Space(path, must(WithFormat(...)), WithIndex(...), WithFS(...))
func SpacedName4(path, format string, index uint, fileSystem fs.FS) (string, error) {
	fmt, err := WithFormat(format)
	if err != nil {
		return "", err
	}
	return New(fmt, WithIndex(index), WithFS(fileSystem)).Space(path)
}

// MustSpace ...
// Deprecated: use SpaceMust instead
func MustSpace(path string) string {
	return SpaceMust(path)
}

// SpaceMust will get the spaced version of a file path
// using the given guard to determine if a that exists is worth keeping
func SpaceMust(path string, opts ...Option) string {
	path, err := Space(path, opts...)
	if err != nil {
		panic(err)
	}
	return path
}

// Space gets the spaced version of a file path on a custom file system
// using the given guard to determine if a that exists is worth keeping
// we recommend using 2 as an index
func Space(path string, opts ...Option) (string, error) {
	return New(opts...).Space(path)
}

// All is the batch-processing version of Space
func All(paths []string, policy ErrorPolicy, opts ...Option) ([]string, error) {
	return New(opts...).All(paths, policy)
}

// AllMust is the batch-processing version of SpaceMust
func AllMust(paths []string, policy ErrorPolicy, opts ...Option) []string {
	paths, err := All(paths, policy, opts...)
	if err != nil {
		panic(err)
	}
	return paths
}

// WithFormat configures a [NameSpacer] to use the given format string when generating new file names
func WithFormat(format string) (Option, error) {
	err := ValidateFormat(format)
	if err != nil {
		return Option{}, err
	}
	return Option{func(ns *NameSpacer) { ns.format = format }}, nil
}

// WithIndex configures a [NameSpacer] to start at the given index when generating new filenames
func WithIndex(index uint) Option {
	return Option{func(ns *NameSpacer) { ns.index = index }}
}

// WithFS configures a [NameSpacer] to read file information from the given [fs.FS]
func WithFS(sys fs.FS) Option {
	return Option{func(ns *NameSpacer) { ns.sys = sys }}
}

// WithStat configures a [NameSpacer] to retrieve [fs.fileInfo] instances using the given stat function.
// this library's default stat function is fs.Stat, so it DOESN'T detect symlinks by default
func WithStat(stat func(fs.FS, string) (fs.FileInfo, error)) Option {
	return Option{func(ns *NameSpacer) {
		ns.stat = stat
	}}
}

// WithGuard configures a [NameSpacer] to use the given [Guard] when deciding whether or not to avoid clobbering existing files
func WithGuard(guard Guard) Option {
	return Option{func(ns *NameSpacer) { ns.guard = guard }}
}

// GuardNotNil instructs a [NameSpacer] to protect files whose associated [fs.FileInfo] is not nil
// This protects files that exist and is the default guard for this library
func GuardNotNil(_ uint, info fs.FileInfo) bool { return info != nil }

// GuardSizeEqual instructs a [NameSpacer] to protect files that have size equal to lim
func GuardSizeEqual(lim int64) Guard {
	return func(_ uint, fi fs.FileInfo) bool { return fi != nil && fi.Size() == lim }
}

// GuardSizeSmaller instructs a [NameSpacer] to protect files that have size smaller than lim
func GuardSizeSmaller(lim int64) Guard {
	return func(_ uint, fi fs.FileInfo) bool { return fi != nil && fi.Size() < lim }
}

// GuardSizeBigger instructs a [NameSpacer] to protect files that have size greater than lim
func GuardSizeBigger(lim int64) Guard {
	return func(_ uint, fi fs.FileInfo) bool { return fi != nil && fi.Size() > lim }
}

// GuardNot returns a [Guard] that inverts the behaviour of g
func GuardNot(g Guard) Guard { return func(i uint, fi fs.FileInfo) bool { return !g(i, fi) } }

// GuardOr returns a [Guard] that protects any file matching ANY of the guards
func GuardOr(args ...Guard) Guard {
	return func(i uint, fi fs.FileInfo) bool {
		for _, arg := range args {
			if arg(i, fi) {
				return true
			}
		}
		return false
	}
}

// GuardAnd returns a [Guard] that protects any file matching ALL of the guards
func GuardAnd(args ...Guard) Guard {
	return func(i uint, fi fs.FileInfo) bool {
		for _, arg := range args {
			if !arg(i, fi) {
				return false
			}
		}
		return true
	}
}

// GuardXor returns a [Guard] that protects any file matching exactly one of the guards
func GuardXor(args ...Guard) Guard {
	return func(i uint, fi fs.FileInfo) bool {
		var counter uint
		for _, arg := range args {
			if arg(i, fi) {
				if counter > 0 {
					return false
				}
				counter++
			}
		}
		return counter == 1
	}
}

// Apply modifies a [NameSpacer] in-place by changing it for each option, in given order, in a thread-safe manner
func (ns *NameSpacer) Apply(opts ...Option) *NameSpacer {
	defer ns.mt.Unlock()
	ns.mt.Lock()
	for _, opt := range opts {
		opt.fn(ns)
	}
	return ns
}

// Clone derives a new [NameSpacer] from ns and applies the given options to it
func (ns *NameSpacer) Clone(opts ...Option) *NameSpacer {
	ns.mt.RLock()
	out := *ns
	ns.mt.RUnlock()
	out.mt = new(sync.RWMutex)
	return out.Apply(opts...)
}

// Space will apply the spacing operation on the path until a satisfactory name is reached
func (ns *NameSpacer) Space(path string) (string, error) {
	return ns.space(path, true)
}

// All offers batch processing multiple filepaths.
// It's single threaded and allows a custom error-handling policy.
// It returns an ErrUnrecognizedPolicy, before doing anything, if the given policy is not exported by the library
func (ns *NameSpacer) All(paths []string, policy ErrorPolicy) ([]string, error) {
	switch policy {
	case ContinueOnError:
	case ReturnOnError:
	default:
		return nil, errUnrecognizedPolicyFunc(policy)
	}
	defer ns.mt.RUnlock()
	ns.mt.RLock()
	results := make([]string, len(paths))
	errs := make([]error, len(paths))
	for i, path := range paths {
		result, err := ns.space(path, false)
		if err != nil && policy == ReturnOnError {
			return nil, err
		}
		results[i], errs[i] = result, err
	}
	return results, join(errs...)
}

// space applies the name-spacing operation to a given path while allowing to define synchronization behaviour
func (ns *NameSpacer) space(path string, lock bool) (string, error) {
	if lock {
		defer ns.mt.RUnlock()
		ns.mt.RLock()
	}
	info, err := ns.stat(ns.sys, path)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			return "", err
		}
		return path, nil
	}
	if !ns.guard(ns.index, info) {
		return path, nil
	}
	for index := ns.index; ; index++ {
		n := ns.next(path, index)
		info, err = ns.stat(ns.sys, n)
		if err != nil {
			if !errors.Is(err, fs.ErrNotExist) {
				return "", err
			}
			return n, nil
		}
		if !ns.guard(index, info) {
			return n, nil
		}
	}
}

// SpaceMust will apply the spacing operation on the path AND PANIC if an error is incurred
func (ns *NameSpacer) SpaceMust(path string) string {
	path, err := ns.Space(path)
	if err != nil {
		panic(err)
	}
	return path
}

// AllMust will apply the spacing operation to a batch of paths AND PANIC if an error is incurred
func (ns *NameSpacer) AllMust(paths []string, policy ErrorPolicy) []string {
	paths, err := ns.All(paths, policy)
	if err != nil {
		panic(err)
	}
	return paths
}

// next is responsible for generating a file name without clobbering the extension
func (ns NameSpacer) next(path string, index uint) string {
	ext := Ext(path)
	name := path[:len(path)-len(ext)]
	return (name + fmt.Sprintf(ns.format, index) + ext)
}

// Open attempts to retrieve a file from the disk
func (LocalFS) Open(name string) (fs.File, error) { return os.Open(name) }

const (
	statePassing = iota
	stateReading
	stateWidth
)

func reinit() (state, width int, padder, flag rune) {
	return
}

var allowed = map[rune]struct{}{} // cache of special cases to allow in strings

// Allow enables you to extend the space of runes allowed in file paths
// This can be help when trying to space a path that's allowed by unix but forbidden elsewhere
// Currently, we reject:
//   - asterisks (*)
//   - slashes (/)
//   - line separators (\n)
func Allow(args ...rune) {
	for _, arg := range args {
		allowed[arg] = struct{}{}
	}
}

// ValidateFormat is a strict, and reasonably opinionated, format string validator.
// With the exception of ErrUnrecognizedPolicy, all error types exposed by this library pertain to this function.
// Anything returning nil should never panic at runtime.
// If you find that executing this panics, we have reached a presupposed impossible state.
// In either case, please file a bug report!
func ValidateFormat(format string) error {
	runes := []rune(format)
	found := 0
	verb := rune(0)
	state, width, padder, flag := reinit()
	for i, char := range runes {
		switch state {
		case statePassing:
			switch char {
			case '%':
				if found > 0 {
					return errAt(i, ErrMultipleSpecifiers)
				}
				state = stateReading
			default:
				switch char {
				case '/', '*', '\n':
					_, ok := allowed[char]
					if !ok {
						return errAt(i, errForbiddenFunc(char))
					}
				default:
					if !fs.ValidPath(string(char)) {
						_, ok := allowed[char]
						if !ok {
							return errAt(i, errForbiddenFunc(char))
						}
					}
				}
			}
		case stateReading:
			switch char {
			case '%':
				if runes[i-1] == '%' {
					goto reinit
				}
				return errAt(i, ErrUnexpectedMeta)
			case '+', '#', '-':
				switch flag {
				case 0:
					flag = char
				case char:
					return errAt(i, errFlagDuplicationFunc(char))
				default:
					if (flag == '-' && char == '#') || (flag == '#' && char == '-') {
						return errAt(i, errConflictingFlagsFunc(flag, char))
					}
				}
			case 'U', 'c':
				return errAt(i, errPathologicalFunc(char))
			case 'd', 'b', 'x', 'X', 'o', 'O', 'p':
				switch flag {
				case 0:
				case '-':
				case '+':
				case '#':
					if char == 'd' || char == 'p' {
						return errAt(i, errIncompatibleVerbFunc(flag, char))
					}
				default:
					// panic: This branch should never be reached; indicates a bug in the validator.
					panic(errAt(i, ErrInvalidState))
				}
				if flag != 0 && flag != '+' {
					if char == 'p' {
						return errAt(i, errIncompatibleVerbFunc(flag, char))
					}
				}
				fallthrough
			case 'v':
				if verb != 0 {
					// panic: This branch should never be reached; indicates a bug in the validator.
					panic(errAt(i, ErrMultipleVerbs))
				}
				found++
				verb = char
				goto reinit
			case 'e', 'E', 'f', 'F', 'g', 'G', 's', 't', 'T', 'q', 'w':
				return errAt(i, errInvalidVerbFunc(char))
			case ' ', '0':
				switch padder {
				case 0:
					padder = char
				case char:
					return errAt(i, errUnexpectedCharFunc(char))
				default:
					return errAt(i, ErrMixedPadder)
				}
			case '1', '2', '3', '4', '5', '6', '7', '8', '9':
				width = (width * 10) + int(char-'0')
				state = stateWidth
			default:
				return errAt(i, errUnexpectedCharFunc(char))
			}
			continue
		reinit:
			state, width, padder, flag = reinit()
		case stateWidth:
			switch char {
			case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
				width = (width * 10) + int(char-'0')
			case 'd', 'b', 'x', 'X', 'o', 'O', 'p':
				if flag != 0 && flag != '+' {
					if char == 'p' {
						return errAt(i, errIncompatibleVerbFunc(flag, char))
					}
				}
				fallthrough
			case 'v':
				if verb != 0 {
					// panic: This branch should never be reached; indicates a bug in the validator.
					panic(errAt(i, ErrMultipleVerbs))
				}
				found++
				verb = char
				state, width, padder, flag = reinit()
			default:
				return errAt(i, errUnexpectedCharFunc(char))
			}
		default:
			// panic: This branch should never be reached; indicates a bug in the validator.
			panic(errAt(i, ErrInvalidState))
		}
	}
	if state != statePassing {
		return ErrVerbNotFound
	}
	switch found {
	case 0:
		return ErrNoFormatFound
	case 1:
	default:
		return errMultipleSpecifiersFunc(found)
	}
	switch verb {
	case 'v', 'd', 'b', 'x', 'X', 'o', 'O', 'p':
		return nil
	default:
		return errInvalidVerbFunc(verb)
	}
}

var (
	ErrNoFormatFound       = errors.New("no format found")
	ErrUnexpectedMeta      = errors.New("unexpected '%'")
	ErrInvalidState        = errors.New("reached invalid state")
	ErrVerbNotFound        = errors.New("found '%' but no verb")
	ErrMultipleSpecifiers  = errors.New("only wanted one format specifier")
	ErrMultipleVerbs       = errors.New("cannot use multiple format verbs")
	ErrInvalidVerb         = errors.New("specifier doesn't support integer types")
	ErrUnexpectedChar      = errors.New("unexpected char")
	ErrIncompatibleVerb    = errors.New("not compatible")
	ErrOperatorDuplication = errors.New("cannot use multiple copies of flag")
	ErrConflictingFlags    = errors.New("flags conflict")
	ErrMixedPadder         = errors.New("cannot pad with both ' ' and '0'")
	ErrPathological        = errors.New("found a verb which is technically supported by ints but would generate a pathological file-path")
	ErrForbidden           = errors.New("found forbidden character")
)

// errForbiddenFunc wraps ErrForbidden with extra information
func errForbiddenFunc(char rune) error {
	return fmt.Errorf("%w: %q", ErrForbidden, char)
}

// errPathologicalFunc wraps ErrPathological with extra information
func errPathologicalFunc(verb rune) error {
	return fmt.Errorf("%w: %c", ErrPathological, verb)
}

// errInvalidVerbFunc wraps ErrInvalidVerb with extra information
func errInvalidVerbFunc(verb rune) error {
	return fmt.Errorf("%w: %q verb doesn't format integer types", ErrInvalidVerb, verb)
}

// errMultipleSpecifiersFunc wraps ErrMultipleSpecifiers with extra information
func errMultipleSpecifiersFunc(found int) error {
	return fmt.Errorf("%w: found %d", ErrMultipleSpecifiers, found)
}

// errUnexpectedCharFunc wraps ErrUnexpectedChar with extra information
func errUnexpectedCharFunc(char rune) error {
	return fmt.Errorf("%w: %q", ErrUnexpectedChar, char)
}

// errIncompatibleVerbFunc wraps ErrIncompatibleVerb with extra information
func errIncompatibleVerbFunc(flag, verb rune) error {
	return fmt.Errorf("%q verb is %w with %q operator", verb, ErrIncompatibleVerb, flag)
}

// errConflictingFlagsFunc wraps ErrConflictingFlags with extra information
func errConflictingFlagsFunc(first, second rune) error {
	return fmt.Errorf("%q and %q %w", first, second, ErrConflictingFlags)
}

// errFlagDuplicationFunc wraps ErrOperatorDuplication with extra information
func errFlagDuplicationFunc(flag rune) error {
	return fmt.Errorf("%w %q", ErrOperatorDuplication, flag)
}

// errAt wraps an error with index information
func errAt(index int, err error) error {
	return fmt.Errorf("@index %d: %w", index, err)
}

// exts contains extensions known to be the tails of compound-extensions
// for thread-safety, NEVER MUTATE AT RUNTIME
var exts = map[string]struct{}{
	".gz":     {},
	".bz":     {},
	".bz2":    {},
	".xz":     {},
	".lzma":   {},
	".zst":    {},
	".bak":    {},
	".backup": {},
	".bckp":   {},
	".Z":      {},
	".rpm":    {},
	".md5":    {},
	".sha256": {},
}

// Ext returns the file extension, intelligently handling compound extensions
// like .tar.gz, .tar.bz2, etc. It also recognizes backup extensions (.bak, .backup)
// and checksum extensions (.md5, .sha256). Please file a report if your desired compound extension is not supported.
//
// Examples:
//
//	Ext("file.tar.gz")      // ".tar.gz"
//	Ext("file.tar.gz.bak")  // ".tar.gz.bak"
//	Ext("script")           // ""
//	Ext(".hidden")          // ""
func Ext(path string) string {
	ext := filepath.Ext(path)
	if path[:len(path)-len(ext)] == "" || ext == "." {
		return ""
	}
	for _, found := exts[ext]; found; {
		delta := len(path) - len(ext)
		part := filepath.Ext(path[:delta])
		ext = part + ext
		_, found = exts[part]
	}
	return ext
}

var ErrUnrecognizedPolicy = errors.New("unrecognized error-handling policy")

func errUnrecognizedPolicyFunc(policy ErrorPolicy) error {
	return fmt.Errorf("%w: %s", ErrUnrecognizedPolicy, policy)
}

// Create spaces the given path and returns a writable [os.File] pointer to it
func Create(path string, opts ...Option) (*os.File, error) {
	path, err := Space(path, opts...)
	if err != nil {
		return nil, err
	}
	return os.Create(path)
}
