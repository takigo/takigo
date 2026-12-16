package wm

import (
	"testing"

	"github.com/takigo/takigo/platform"
	"github.com/takigo/takigo/window"
)

func TestDefaultAppClass(t *testing.T) {
	for name, want := range map[string]string{
		"telesapr": "Telesapr",
		"TeleSAPR": "Telesapr",
		"my-app":   "My-app",
		"":         "Takigo",
		"éxample":  "Éxample",
	} {
		if got := DefaultAppClass(name); got != want {
			t.Errorf("DefaultAppClass(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestClassHintDefaultsFromDisplay(t *testing.T) {
	s := newFake()
	d := &window.Display{Server: s, Windows: map[platform.WindowID]*window.Window{}}
	w := &window.Window{Display: d, PlatformID: 7, Name: "dialog"}
	Init(w)
	appName := DefaultAppName()
	want := [2]string{appName, DefaultAppClass(appName)}
	if s.class != want {
		t.Errorf("class hint = %v, want %v", s.class, want)
	}
}

func TestToplevelsShareAppClass(t *testing.T) {
	s := newFake()
	d := &window.Display{Server: s, Windows: map[platform.WindowID]*window.Window{},
		AppName: "telesapr", AppClass: "TeleSAPR"}
	for i, name := range []string{"", "about"} {
		w := &window.Window{Display: d, PlatformID: platform.WindowID(7 + i), Name: name}
		info := Init(w)
		if s.class != [2]string{"telesapr", "TeleSAPR"} {
			t.Errorf("%q: class hint = %v, want [telesapr TeleSAPR]", name, s.class)
		}
		if info.Class != "TeleSAPR" {
			t.Errorf("%q: Class = %q, want TeleSAPR", name, info.Class)
		}
	}
}
