package cli

import (
	"context"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/compose"
)

// paint colors text on a terminal and gives it as it is elsewhere, so scripts read the same bytes.
type paint func(color, text string) string

// plain is paint off a terminal.
func plain(_, text string) string { return text }

// URLs gives the lines of bay print-urls: a heading with the branch, the dock and the host, then one line per
// published TCP port with the port of the container behind it. None when no port is published.
func URLs(ctx context.Context, stack bay.Stack, ink paint) ([]string, error) {
	links, err := stack.Links(ctx)
	if err != nil || len(links) == 0 {
		return nil, err
	}
	checkout := stack.Checkout
	return urlLines(checkout.Branch, checkout.Main(), compose.DockLabel(checkout.Dock), stack.Host(), links, ink), nil
}

// urlLines gives the lines of URLs: the branch bold, the dock, the host and each :port gray, each URL cyan.
func urlLines(branch string, main bool, dock, host string, links []bay.Link, ink paint) []string {
	rest := ", " + dock + ", " + host
	if main {
		rest = " (main)" + rest
	}
	lines := []string{ink(bold, branch) + ink(gray, rest), ""}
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
		port := ":" + strconv.Itoa(l.Target)
		lines = append(lines, "  "+ljust(service, width)+"  "+ink(gray, port)+strings.Repeat(" ", max(0, 6-len(port)))+
			"  "+ink(cyan, l.URL))
	}
	return lines
}
