package cli

import (
	"context"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/emaiax/bay/internal/bay"
)

// paint colors text on a terminal and gives it as it is elsewhere, so scripts read the same bytes.
type paint func(color, text string) string

// plain is paint off a terminal.
func plain(_, text string) string { return text }

// URLs gives the lines of bay print-urls: a heading with the branch and the host, then one line per published TCP port
// with the port of the container behind it. None when no port is published.
func URLs(ctx context.Context, stack bay.Stack, ink paint) ([]string, error) {
	links, err := stack.Links(ctx)
	if err != nil || len(links) == 0 {
		return nil, err
	}
	checkout := stack.Checkout
	return urlLines(checkout.Branch, checkout.Main(), stack.Host(), links, ink), nil
}

// urlLines gives the lines of URLs: dock: <branch>, host: <host>, the branch and the host strong, then each :port gray
// and each URL blue.
func urlLines(branch string, main bool, host string, links []bay.Link, ink paint) []string {
	if main {
		branch += " (main)"
	}
	lines := []string{ink(gray, "dock: ") + ink(bold, branch) + ink(gray, ", host: ") + ink(bold, host), ""}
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
			"  "+ink(blue, l.URL))
	}
	return lines
}
