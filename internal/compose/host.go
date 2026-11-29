package compose

import (
	"context"
	"errors"
	"net"
	"strconv"
	"syscall"
)

// Free binds port with SO_REUSEADDR as Docker does, so TIME_WAIT counts as free. macOS then lets 0.0.0.0 take a port
// 127.0.0.1 holds, hence a bind on 0.0.0.0, 127.0.0.1 and :: (v6-only), to see each listener.
func Free(port int) bool {
	for _, a := range []struct{ network, host string }{{"tcp4", "0.0.0.0"}, {"tcp4", "127.0.0.1"}, {"tcp6", "::"}} {
		if !bindable(a.network, a.host, port) {
			return false
		}
	}
	return true
}

func bindable(network, host string, port int) bool {
	lc := net.ListenConfig{Control: func(_, _ string, c syscall.RawConn) error {
		var opt error
		err := c.Control(func(fd uintptr) {
			opt = syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_REUSEADDR, 1)
			if opt == nil && network == "tcp6" {
				opt = syscall.SetsockoptInt(int(fd), syscall.IPPROTO_IPV6, syscall.IPV6_V6ONLY, 1)
			}
		})
		return errors.Join(err, opt)
	}}
	l, err := lc.Listen(context.Background(), network, net.JoinHostPort(host, strconv.Itoa(port)))
	if err != nil {
		// No IPv6 on this host, so nothing can hold the port there.
		return errors.Is(err, syscall.EAFNOSUPPORT) || errors.Is(err, syscall.EPROTONOSUPPORT)
	}
	return l.Close() == nil
}
