package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	ns "github.com/kendfss/namespacer"
)

var flags struct {
	format   string
	index    uint
	Continue bool
}

func init() {
	flag.StringVar(&flags.format, "format", ns.DefaultFormat, "Format string to append to the path's name. Must contain %v, %d, %b (binary), or %x (hex). For more information visit https://pkg.go.dev/fmt.")
	flag.UintVar(&flags.index, "index", ns.DefaultIndex, "First index used for incrementation")
	flag.BoolVar(&flags.Continue, "continue", false, "let errors aggregate instead of exiting on the first one")
}

func main() {
	flag.Parse()
	if flag.NArg() == 0 {
		userInputError.abort(fmt.Errorf("need at least one argument"))
	}
	formatOption, err := ns.WithFormat(flags.format)
	if err != nil {
		userInputError.abort(err)
	}
	policy := ns.ReturnOnError
	if flags.Continue {
		policy = ns.ContinueOnError
	}
	var code errorCode
	results, err := ns.All(flag.Args(), policy, formatOption)
	if err != nil {
		code = internalError
	}
	if err == nil || policy == ns.ContinueOnError {
		for _, path := range results {
			fmt.Println(path)
		}
	}
	code.abort(err)
}

type errorCode int

const (
	noError errorCode = iota
	userInputError
	internalError
)

func (code errorCode) String() string {
	return []string{"NO ERROR", "USER INPUT ERROR", "INTERNAL ERROR"}[code]
}

func (code errorCode) fmt(message error) string {
	var b strings.Builder
	if code != noError {
		b.WriteString(code.String() + ": ")
	}
	if message != nil {
		b.WriteString(message.Error())
	}
	return b.String()
}

func (code errorCode) abort(message error) {
	fmt.Println(code.fmt(message))
	if code == userInputError {
		flag.Usage()
	}
	os.Exit(int(code))
}
