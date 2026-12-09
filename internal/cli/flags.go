package cli

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/emaiax/bay/internal/bay/config"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// options holds the flags of the command that runs.
type options struct {
	bools   map[string]bool
	strings map[string][]string
}

// on says whether a switch that is on by default stays on: only its --no- or --skip- form, or a false value, turns it
// off. The other switches are off until given.
func on(opts *options, name string) bool {
	value, given := opts.bools[name]
	return !given || value
}

// addOption adds a flag and, for a boolean, its --no- and --skip- forms, which set it to false. The last one given wins.
func addOption(flags *pflag.FlagSet, opt option, opts *options) {
	if opt.banner != "" {
		if opts.strings == nil {
			opts.strings = map[string][]string{}
		}
		flags.Var(&stringsValue{opts.strings, opt.name}, opt.name, opt.desc)
		return
	}
	if opts.bools == nil {
		opts.bools = map[string]bool{}
	}
	shown := opt.forms
	switch {
	case opt.hidden:
		shown = []string{}
	case shown != nil:
	case opt.defaultOn:
		shown = []string{"skip-" + opt.name}
	default:
		shown = []string{opt.name}
	}
	for name, value := range map[string]bool{opt.name: true, "no-" + opt.name: false, "skip-" + opt.name: false} {
		flags.Var(&switchValue{opts.bools, opt.name, value}, name, opt.desc)
		flag := flags.Lookup(name)
		// The shell completes only the shown forms: bay help prints its own list, so Hidden changes nothing else.
		flag.NoOptDefVal, flag.Hidden = noValue, !slices.Contains(shown, name)
	}
}

// noValue is what Cobra passes for a switch given with no value.
const noValue = "\x00"

// switchValue sets one boolean option: on for --name, off for --no-name and --skip-name. A value takes over in either
// form, so --no-yes=true is yes, and only the words of boolWords are values.
type switchValue struct {
	values map[string]bool
	name   string
	on     bool
}

func (flagValue *switchValue) Set(text string) error {
	switch {
	case text == noValue:
		flagValue.values[flagValue.name] = flagValue.on
	case slices.Contains(boolWords[:4], text):
		flagValue.values[flagValue.name] = true
	case slices.Contains(boolWords[4:], text):
		flagValue.values[flagValue.name] = false
	default:
		return errors.New("not true or false")
	}
	return nil
}

func (flagValue *switchValue) String() string { return "" }

func (flagValue *switchValue) Type() string { return "bool" }

func (flagValue *switchValue) IsBoolFlag() bool { return true }

// stringsValue collects each value of a string option, without splitting at commas.
type stringsValue struct {
	values map[string][]string
	name   string
}

func (flagValue *stringsValue) Set(text string) error {
	flagValue.values[flagValue.name] = append(flagValue.values[flagValue.name], text)
	return nil
}

func (flagValue *stringsValue) String() string { return "" }

func (flagValue *stringsValue) Type() string { return "string" }

// flagError gives the usage error of a flag Cobra could not parse. An unknown one lists every unknown switch.
func (runner *runner) flagError(cmd *cobra.Command, err error) error {
	if _, ok := errors.AsType[*pflag.NotExistError](err); !ok {
		if noValue, ok := errors.AsType[*pflag.ValueRequiredError](err); ok {
			return usageError{fmt.Sprintf("No value provided for option '--%s'", noValue.GetFlag().Name)}
		}
		if badValue, ok := errors.AsType[*pflag.InvalidValueError](err); ok {
			return usageError{fmt.Sprintf("Expected true or false for option '--%s', got %q", badValue.GetFlag().Name, badValue.GetValue())}
		}
		return usageError{err.Error()}
	}
	var unknown []string
	for _, arg := range runner.args {
		name, _, _ := strings.Cut(arg, "=")
		if !strings.HasPrefix(name, "-") || name == "-" {
			continue
		}
		long := strings.TrimLeft(name, "-")
		if strings.HasPrefix(name, "--") && cmd.Flags().Lookup(long) != nil {
			continue
		}
		unknown = append(unknown, config.Quote(name))
	}
	return usageError{"Unknown switches " + strings.Join(unknown, ", ")}
}
