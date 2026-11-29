package cli

import (
	"context"
	"strconv"
	"unicode/utf8"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/compose"
)

// URLs gives the lines of bay print-urls: a heading with the branch, the dock and the host, then one line per
// published TCP port with the port of the container behind it. None when no port is published.
func URLs(ctx context.Context, stack bay.Stack) ([]string, error) {
	links, err := stack.Links(ctx)
	if err != nil || len(links) == 0 {
		return nil, err
	}
	checkout := stack.Checkout
	name := checkout.Branch
	if checkout.Main() {
		name += " (main)"
	}
	lines := []string{name + ", " + compose.DockLabel(checkout.Dock) + ", " + stack.Host(), ""}
	width := 0
	for _, l := range links {
		width = max(width, utf8.RuneCountInString(l.Service))
	}
	// The name of a service on its first port only.
	for i, l := range links {
		service := l.Service
		if i > 0 && links[i-1].Service == l.Service {
			service = ""
		}
		lines = append(lines, "  "+ljust(service, width)+"  "+ljust(":"+strconv.Itoa(l.Target), 6)+"  "+l.URL)
	}
	return lines, nil
}
