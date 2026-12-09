package cli

import (
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/charmbracelet/huh"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/bay/cargo"
)

// The description of a mode question names the kind, one in the singular, up to three names and a count of the rest,
// then the mode of the config
func TestDescribe(t *testing.T) {
	cases := []struct {
		item cargo.Item
		want string
	}{
		{cargo.Item{Kind: cargo.ServiceCargo, Names: []string{"db"}, Mode: "share"}, "service db · .bay.yaml says share"},
		{cargo.Item{Kind: cargo.VolumeCargo, Names: []string{"db_data", "s3_data"}, Mode: "copy"},
			"volumes db_data and s3_data · .bay.yaml says copy"},
		{cargo.Item{Kind: cargo.ServiceCargo, Names: []string{"terra", "proxima", "barnard"}, Mode: "fresh"},
			"services terra, proxima and barnard · .bay.yaml says fresh"},
		{cargo.Item{Kind: cargo.ServiceCargo, Names: []string{"terra", "proxima", "barnard", "sirius", "gliese"}, Mode: "share"},
			"services terra, proxima, barnard and 2 more · .bay.yaml says share"},
		{cargo.Item{Kind: cargo.FileCargo, Names: []string{".tool-versions"}, Mode: "share"},
			"file .tool-versions · .bay.yaml says share"},
	}
	for _, test := range cases {
		if got := describe(test.item); got != test.want {
			t.Errorf("describe(%v) = %q, want %q", test.item.Names, got, test.want)
		}
	}
}

// Each mode says what the dock gets, and a share from a dock names the dock that runs the containers, the end of
// its chain
func TestModeChoicesSayWhatTheDockGets(t *testing.T) {
	dbItem := cargo.Item{Kind: cargo.ServiceCargo, ID: "db", Names: []string{"db"}, Ask: []string{"share", "fresh", "skip"},
		Mode: "share"}
	api := bay.Dock{Path: "/shop/feat/api", Branch: "feat/api", Slot: 1, Modes: bay.Modes{{ID: "db", Mode: "fresh"}}}
	mega := bay.Dock{Path: "/shop/feat/megazord", Branch: "feat/megazord", Slot: 4, Modes: bay.Modes{{ID: "db", Mode: "share"}},
		Sources: bay.Sources{"db": {From: "feat/api"}}}
	list, _ := modeChoices(dbItem, []bay.Dock{api, mega}, nil)
	var got []string
	for _, choice := range list {
		got = append(got, choice.Value+": "+choice.Gives)
	}
	want := "share@: the containers of main, share@1: the containers of dock 1, share@4: the containers of dock 1, " +
		"fresh: containers of its own, skip: not at all"
	if strings.Join(got, ", ") != want {
		t.Errorf("gives\n  %s\nwant\n  %s", strings.Join(got, ", "), want)
	}
	volume := cargo.Item{Kind: cargo.VolumeCargo, ID: "data", Names: []string{"db_data"}, Ask: []string{"share", "copy", "fresh"}}
	list, _ = modeChoices(volume, nil, nil)
	got = nil
	for _, choice := range list {
		got = append(got, choice.Gives)
	}
	if want := "the volume of main, a copy of the data of main, an empty volume"; strings.Join(got, ", ") != want {
		t.Errorf("gives of a volume = %s, want %s", strings.Join(got, ", "), want)
	}
	file := cargo.Item{Kind: cargo.FileCargo, ID: "tools", Names: []string{".tool-versions"}, Ask: []string{"share", "copy"}}
	list, _ = modeChoices(file, nil, nil)
	got = nil
	for _, choice := range list {
		got = append(got, choice.Gives)
	}
	if want := "a symlink to the file of main, a copy of its own"; strings.Join(got, ", ") != want {
		t.Errorf("gives of a file = %s, want %s", strings.Join(got, ", "), want)
	}
}

// Ctrl-C ends a question with exit 130, naming what was asked. A reader that ends without an answer is left out: huh
// waits on it instead of returning io.EOF, and bay asks only on a terminal
func TestChooseOnCtrlC(t *testing.T) {
	options := []huh.Option[string]{huh.NewOption("share", "share"), huh.NewOption("fresh", "fresh")}
	_, err := choose(strings.NewReader("\x03"), io.Discard, "db", "db: how does this dock get it?", "", options, "share")
	var aborted abortedError
	if !errors.As(err, &aborted) || err.Error() != "db: no answer" {
		t.Errorf("Ctrl-C = %T %v, want abortedError db: no answer", err, err)
	}
}

// Enter alone takes the option the cursor starts on: no for a confirmation, so it never removes anything
func TestChooseTakesTheStartOnEnter(t *testing.T) {
	yes, err := confirm(strings.NewReader("\r"), io.Discard)("bay reset removes the containers of feat/x. Go on?")
	if err != nil || yes {
		t.Errorf("confirm = %v, %v, want false and no error", yes, err)
	}
	yes, err = confirm(strings.NewReader("\x1b[B\r"), io.Discard)("bay reset removes the containers of feat/x. Go on?")
	if err != nil || !yes {
		t.Errorf("confirm after down = %v, %v, want true and no error", yes, err)
	}
	mode, err := choose(strings.NewReader("\x1b[B\r"), io.Discard, "db", "db: how does this dock get it?", "",
		[]huh.Option[string]{huh.NewOption("share", "share"), huh.NewOption("fresh", "fresh")}, "share")
	if err != nil || mode != "fresh" {
		t.Errorf("choose after down = %q, %v, want fresh and no error", mode, err)
	}
}
