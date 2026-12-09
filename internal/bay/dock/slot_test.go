package dock

import (
	"net"
	"slices"
	"strconv"
	"testing"
)

func always(int) bool { return true }

func byStep(t *testing.T, published []string, used []int, step int, free func(int) bool) (int, int, error) {
	t.Helper()
	offsets := make([]int, len(used))
	for i, slot := range used {
		offsets[i] = SlotOffset(slot, step)
	}
	return SlotByStep(published, used, offsets, step, free)
}

func TestSlotByStep(t *testing.T) {
	t.Parallel()
	upTo := func(count int) []int {
		var docks []int
		for slot := 1; slot <= count; slot++ {
			docks = append(docks, slot)
		}
		return docks
	}
	busy := func(ports ...int) func(int) bool { return func(port int) bool { return !slices.Contains(ports, port) } }
	cases := []struct {
		name         string
		published    []string
		used         []int
		step         int
		free         func(int) bool
		dock, offset int
		err          string
	}{
		{"takes the lowest dock no worktree uses", []string{"13000"}, []int{1, 2, 4}, 10, always, 3, 30, ""},
		{"skips a dock whose port is taken on the host", []string{"13000"}, nil, 10, busy(13010, 8012, 8021), 2, 20, ""},
		{"skips a dock where a port of a range is taken", []string{"8000-8002"}, nil, 10, busy(13010, 8012, 8021), 3, 30, ""},
		{"skips a dock that lands on a port of main", []string{"17000", "17100"}, upTo(9), 10, always, 20, 200, ""},
		{"skips a dock that lands on a port of a used dock", []string{"17000", "17100"}, append(upTo(9), 20), 10, always, 21, 210, ""},
		{"moves by the step of the config", []string{"13000"}, nil, 100, always, 1, 100, ""},
		{"skips a dock a pair of ports one step apart lands on", []string{"9201", "9301"}, nil, 100, always, 2, 200, ""},
		{"never picks a port above 65535", []string{"65530"}, nil, 10, always, 0, 0, "no free dock from 1 to 99"},
		{"fails when every dock is taken", []string{"13000"}, upTo(99), 10, always, 0, 0, "no free dock from 1 to 99"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			dock, offset, err := byStep(t, test.published, test.used, test.step, test.free)
			got := ""
			if err != nil {
				got = err.Error()
			}
			if dock != test.dock || offset != test.offset || got != test.err {
				t.Errorf("= %d, %d, %q; want %d, %d, %q", dock, offset, got, test.dock, test.offset, test.err)
			}
		})
	}
}

// The offsets CRC32 IEEE gives for these ports and keys. Another hash changes them, and fails this test.
func TestSlotByHashGivesFixedOffsets(t *testing.T) {
	t.Parallel()
	published := []string{"3000", "9201", "9301", "9302"}
	cases := []struct {
		key          string
		usedSlots    []int
		used         []int
		dock, offset int
	}{
		{"orbit/feat-warp-drive", nil, nil, 1, 14738},
		{"orbit/feat-colony-ship", nil, nil, 1, 3394},
		{"orbit/feat-warp-drive", []int{1, 3}, []int{14738}, 2, 19160},
	}
	for _, test := range cases {
		dock, offset, err := SlotByHash(published, test.key, test.usedSlots, test.used, always)
		if err != nil || dock != test.dock || offset != test.offset {
			t.Errorf("%s = %d, %d, %v; want %d, %d", test.key, dock, offset, err, test.dock, test.offset)
		}
	}
}

func TestSlotByHashTriesTheNextKeyWhileTheHostIsBusy(t *testing.T) {
	published := []string{"3000", "9201", "9301", "9302"}
	_, second, _ := SlotByHash(published, "orbit/feat-warp-drive", nil, []int{14738}, always)
	busy := func(port int) bool { return port != 3000+second }
	_, third, err := SlotByHash(published, "orbit/feat-warp-drive", nil, []int{14738}, busy)
	if err != nil || third == second || third == 14738 {
		t.Errorf("third offset = %d, %v", third, err)
	}
	if third < HashMin || third > Limit-9302 {
		t.Errorf("offset %d leaves the range", third)
	}
}

func TestSlotByHashWithNoRoom(t *testing.T) {
	_, _, err := SlotByHash([]string{"32000"}, "feat/x", nil, nil, always)
	if err == nil || err.Error() != "port 32000 of main leaves no room for a worktree below 32767" {
		t.Errorf("err = %v", err)
	}
}

func TestSlotLabel(t *testing.T) {
	if SlotLabel(0) != "main dock" || SlotLabel(2) != "dock 2" {
		t.Errorf("labels = %q, %q", SlotLabel(0), SlotLabel(2))
	}
}

func TestFree(t *testing.T) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close() //nolint:errcheck // the listener only holds the port for the test
	port, _ := strconv.Atoi(listener.Addr().(*net.TCPAddr).AddrPort().String()[len("127.0.0.1:"):])
	if Free(port) {
		t.Errorf("port %d held on 127.0.0.1 counts as free", port)
	}
}

func TestOffsetFree(t *testing.T) {
	published := []string{"3000", "8080"}
	if !OffsetFree(published, 10, []int{20}, always) {
		t.Error("offset 10 is free")
	}
	if OffsetFree(published, 10, []int{5090}, always) {
		t.Error("3010 + 5080 lands on 8090 of offset 10, of another worktree")
	}
	if OffsetFree(published, 10, nil, func(port int) bool { return port != 8090 }) {
		t.Error("8090 is taken on the host")
	}
}
