package wm

import (
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

// DefaultAppName returns the name an App gives its windows when no
// AppName option is set: the base name of the executable, as Tk takes
// its application name from argv0.
func DefaultAppName() string {
	name := os.Args[0]
	if name == "" {
		if exe, err := os.Executable(); err == nil {
			name = exe
		}
	}
	if base := filepath.Base(name); base != "" && base != "." && base != string(filepath.Separator) {
		return base
	}
	return "takigo"
}

// DefaultAppClass returns the WM_CLASS res_class for appName: Tk's
// default class is the application name in title case (Tcl_UtfToTitle).
func DefaultAppClass(appName string) string {
	if appName == "" {
		return "Takigo"
	}
	r, size := utf8.DecodeRuneInString(appName)
	if r == utf8.RuneError && size <= 1 {
		return strings.ToLower(appName)
	}
	return string(unicode.ToTitle(r)) + strings.ToLower(appName[size:])
}
