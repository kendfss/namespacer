package namespacer

import (
	"errors"
	"fmt"
	"io/fs"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"testing/fstest"
	"time"
)

const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ._-"

// touch creates a file on the local system
func touch(name string) error {
	return os.WriteFile(name, []byte(name), os.ModePerm)
}

// randStr generates a random string using the alphabet above and the functions below
func randStr(n int) string {
	return getLetters(takeN(n, upto(len(alphabet))...)...)
}

// upto returns a slice of indices in [0, n)
func upto(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}
	return out
}

// takeN randomly selects a given number of the variadic terms
func takeN(amount int, indices ...int) []int {
	out := make([]int, amount)
	for i := range out {
		out[i] = indices[rand.Intn(len(indices))]
	}
	return out
}

// get letters fetches the letters at the given indices from the alphabet string
func getLetters(indices ...int) string {
	buf := make([]byte, len(indices))
	for i, arg := range indices {
		buf[i] = alphabet[arg]
	}
	return string(buf)
}

// randBool returns a random boolean value
func randBool() bool {
	return []bool{false, true}[rand.Intn(2)]
}

func TestSpaceLocal(t *testing.T) {
	tests := []struct {
		name   string
		levels int
		dir    bool
	}{
		{name: randStr(10), levels: rand.Intn(10) + 1, dir: randBool()},
		{name: randStr(10), levels: rand.Intn(10) + 1, dir: randBool()},
		{name: randStr(10), levels: rand.Intn(10) + 1, dir: randBool()},
		{name: randStr(10), levels: rand.Intn(10) + 1, dir: randBool()},
	}

	dir := t.TempDir()
	defer t.Cleanup(func() {
		err := os.RemoveAll(dir)
		if err != nil {
			t.Error(err)
		}
	})
	for _, test := range tests {
		name := filepath.Join(dir, test.name)
		t.Run(name, func(t *testing.T) {
			var err error
			if test.dir {
				err = os.Mkdir(name, 0o777&fs.ModePerm)
			} else {
				err = touch(name)
			}
			if err != nil {
				t.Fatal(err)
			}

			for range make([]int, test.levels) {
				next := MustSpace(name)
				if name == next {
					t.Fatalf("new name (%q) == old name (%q)", next, name)
				}
				err := touch(next)
				if err != nil {
					t.Fatal(err)
				}
				name = next
			}
		})
	}
}

func TestGuard(t *testing.T) {
	sys := new(fstest.MapFS)
	*sys = fstest.MapFS{
		"regular": &fstest.MapFile{
			Data:    nil,
			Mode:    0,
			ModTime: time.Now(),
			Sys:     sys,
		},
		"dir": &fstest.MapFile{
			Data:    nil,
			Mode:    os.ModeDir,
			ModTime: time.Now(),
			Sys:     sys,
		},
		"symLink": &fstest.MapFile{
			Data:    nil,
			Mode:    os.ModeSymlink,
			ModTime: time.Now(),
			Sys:     sys,
		},
		"temporary": &fstest.MapFile{
			Data:    nil,
			Mode:    os.ModeTemporary,
			ModTime: time.Now(),
			Sys:     sys,
		},
		"device": &fstest.MapFile{
			Data:    nil,
			Mode:    os.ModeDevice,
			ModTime: time.Now(),
			Sys:     sys,
		},
		"namedpipe": &fstest.MapFile{
			Data:    nil,
			Mode:    os.ModeNamedPipe,
			ModTime: time.Now(),
			Sys:     sys,
		},
		"socket": &fstest.MapFile{
			Data:    nil,
			Mode:    os.ModeSocket,
			ModTime: time.Now(),
			Sys:     sys,
		},
		"chardevice": &fstest.MapFile{
			Data:    nil,
			Mode:    os.ModeCharDevice,
			ModTime: time.Now(),
			Sys:     sys,
		},
		"irregular": &fstest.MapFile{
			Data:    nil,
			Mode:    os.ModeIrregular,
			ModTime: time.Now(),
			Sys:     sys,
		},
	}
	tests := make([]struct {
		name string
		want bool
	}, 0, len(*sys))
	dir := t.TempDir()
	defer t.Cleanup(func() {
		err := os.RemoveAll(dir)
		if err != nil {
			t.Error(err)
		}
	})
	for name, file := range *sys {
		path := filepath.Join(dir, name)
		var err error
		switch file.Mode {
		case os.ModeDir:
			err = os.MkdirAll(path, os.ModePerm)
		case os.ModeSymlink:
			var exe string
			exe, err = os.Executable()
			if err != nil {
				break
			}
			err = os.Symlink(exe, path)
		case os.ModeNamedPipe:
			if runtime.GOOS == "windows" {
				t.Log("skipping NamedPipe for windows")
				continue
			}
			err = syscall.Mkfifo(path, uint32(os.ModePerm))
		default:
			err = os.WriteFile(path, file.Data, os.ModePerm)
		}
		if err != nil {
			t.Fatalf("%s: %q", err, name)
		}
		tests = append(tests, struct {
			name string
			want bool
		}{path, true})
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			info, err := os.Stat(test.name)
			if err != nil {
				t.Fatalf("os.Stat(%q): %s", test.name, err)
			}
			have := GuardNotNil(DefaultIndex, info)
			if have != test.want {
				t.Errorf("%q\n\thave: %v\n\twant: %v", test.name, have, test.want)
			}
		})
	}
}

func TestExt(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{"bacon.tar.gz.bak", ".tar.gz.bak"},
		{"bacon.tar.gz", ".tar.gz"},
		{"bacon.bckp.tar.gz", ".tar.gz"},
		{"bacon.tar", ".tar"},
		{"a.zip", ".zip"},
		{"a..zip", ".zip"},
		{"a....zip", ".zip"},
		{"..absurd.tar.gz", ".tar.gz"},
		{".hidden", ""},
		{".tmux.conf", ".conf"},
		{"bacon.zip", ".zip"},
		{"script", ""},
		{"script.", ""},
		{"chive.gz", ".gz"},
		{".", ""},
		{"silly.name.zip", ".zip"},
		{"very.silly.name.zip", ".zip"},
		{"silly.name.bak.zip", ".zip"},
		{"silly.name.zip.bak", ".zip.bak"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			have := Ext(test.name)
			if have != test.want {
				t.Errorf("Ext(%q)\n\thave: %q\n\twant: %q", test.name, have, test.want)
			}
		})
	}
}

func TestValidateFormat(t *testing.T) {
	tests := []struct {
		arg  string
		want error
	}{
		//

		/*0*/ {"%d", nil},
		/*1*/ {"%+d", nil},
		/*2*/ {"%-10d", nil},
		/*3*/ {"%+-10d", nil},
		/*4*/ {"%-+10d", nil},
		/*5*/ {"%010d", nil},
		/*6*/ {"%x", nil},
		/*7*/ {"% d", nil},
		/*8*/ {"%0d", nil},
		/*9*/ {"%+#d", nil},
		/*10*/ {"%+#v", nil},
		/*11*/ {"%+p", nil},
		/*12*/ {"%#x", nil},
		/*13*/ {"%10d", nil},
		/*14*/ {"%100d", nil},
		/*15*/ {"%%%d", nil},
		/*16*/ {"%%%+d", nil},
		/*17*/ {"%%% d", nil},
		/*18*/ {"%%% d\n", ErrForbidden},
		/*19*/ {"%%/% d", ErrForbidden},
		/*20*/ {"%%*% d", ErrForbidden},
		/*21*/ {"%%", ErrNoFormatFound},
		/*22*/ {"%%%", ErrVerbNotFound},
		/*23*/ {"%s", ErrInvalidVerb},
		/*24*/ {"%-#d", ErrConflictingFlags},
		/*25*/ {"%05.2d", ErrUnexpectedChar},
		/*26*/ {"%U", ErrPathological},
		/*27*/ {"%c", ErrPathological},
		/*28*/ {"% %d", ErrUnexpectedMeta},
		/*29*/ {"%w", ErrInvalidVerb},
		/*30*/ {"%", ErrVerbNotFound},
		/*31*/ {"%.2f", ErrUnexpectedChar},
		/*32*/ {"%#d", ErrIncompatibleVerb},
		/*33*/ {"%++v", ErrOperatorDuplication},
		/*34*/ {"%0 d", ErrMixedPadder},
		/*35*/ {"% 0d", ErrMixedPadder},
		/*36*/ {"%-#d", ErrConflictingFlags},
		/*37*/ {"%#p", ErrIncompatibleVerb},
		/*38*/ {"%-p", ErrIncompatibleVerb},
		/*39*/ {"%[3]*.[2]*[1]d", ErrUnexpectedChar},
		/*40*/ {"%*d", ErrUnexpectedChar},

		// {"", ErrInvalidState},
		// {"", ErrMultipleSpecifiers},
	}
	for i, test := range tests {
		t.Run(fmt.Sprintf("%d: ", i)+test.arg, func(t *testing.T) {
			have := ValidateFormat(test.arg)
			if !errors.Is(have, test.want) {
				want := "nil"
				if test.want != nil {
					want = test.want.Error()
				}
				t.Errorf("%d: ValidateFormat(%q)\n\thave: %q\n\twant: %q", i, test.arg, have, want)
				t.Logf("%d: %q", i, test.arg)
			}
		})
	}
}
