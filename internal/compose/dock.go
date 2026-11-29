package compose

import (
	"fmt"
	"hash/crc32"
	"slices"
	"strconv"
)

// A dock numbers a checkout. With ports.offset hash, the offset of a worktree is a hash of the project and the name,
// the same on every machine; with step, it is dock times step. Main is dock 0, with offset 0.
const (
	MainDock            = 0
	firstDock, LastDock = 1, 99
	MaxPort             = 65535
	// A hashed offset is from HashMin, and keeps every port of the worktree at Limit or below: the ephemeral ports
	// start at 32768 on Linux and at 49152 on macOS.
	HashMin = 1000
	Limit   = 32767
	tries   = 100
)

// DockOffset is the offset of a dock by step.
func DockOffset(dock, step int) int { return (dock - MainDock) * step }

// DockLabel names a dock in a sentence: "main dock", or "dock 2".
func DockLabel(dock int) string {
	if dock == MainDock {
		return "main dock"
	}
	return "dock " + strconv.Itoa(dock)
}

func freeDocks(used []int) []int {
	var docks []int
	for d := firstDock; d <= LastDock; d++ {
		if !slices.Contains(used, d) {
			docks = append(docks, d)
		}
	}
	return docks
}

// DockByStep gives the lowest unused dock whose offset leaves every port free, and that offset. Two ports of main step
// times n apart make dock n land on a port of main, so used, the offsets of the worktrees, matters as well.
func DockByStep(published []string, usedDocks, used []int, step int, free func(int) bool) (dock, offset int, err error) {
	docks := freeDocks(usedDocks)
	offsets := make([]int, len(docks))
	for i, d := range docks {
		offsets[i] = DockOffset(d, step)
	}
	i := firstFree(published, offsets, used, free)
	if i < 0 {
		return 0, 0, fmt.Errorf("no free dock from %d to %d", firstDock, LastDock)
	}
	return docks[i], offsets[i], nil
}

// DockByHash gives the lowest dock that no worktree uses, which only names the worktree, and the hashed offset of key,
// a hash of the project and the name.
func DockByHash(published []string, key string, usedDocks, used []int, free func(int) bool) (dock, offset int, err error) {
	docks := freeDocks(usedDocks)
	if len(docks) == 0 {
		return 0, 0, fmt.Errorf("no free dock from %d", firstDock)
	}
	offset, err = hashed(published, key, used, free)
	return docks[0], offset, err
}

// hashed gives the offset of key, or of key#1, key#2 and so on while it collides. CRC32 IEEE: the
// offsets of TestDockByHashGivesFixedOffsets come from it, and another hash moves the ports of every new worktree.
func hashed(published []string, key string, used []int, free func(int) bool) (int, error) {
	top := 0
	for _, p := range published {
		for _, n := range Numbers(p) {
			top = max(top, n)
		}
	}
	span := Limit - top - HashMin
	if span < 1 {
		return 0, fmt.Errorf("port %d of main leaves no room for a worktree below %d", top, Limit)
	}
	candidates := make([]int, tries)
	for i := range tries {
		k := key
		if i > 0 {
			k = key + "#" + strconv.Itoa(i)
		}
		candidates[i] = HashMin + int(crc32.ChecksumIEEE([]byte(k))%uint32(span))
	}
	i := firstFree(published, candidates, used, free)
	if i < 0 {
		return 0, fmt.Errorf("no free offset for %s in %d tries", key, tries)
	}
	return candidates[i], nil
}

// OffsetFree says whether every port of main moved by offset is valid, free on the host, and not a port of main or of
// an offset in used, as a dock bay reset keeps must be.
func OffsetFree(published []string, offset int, used []int, free func(int) bool) bool {
	return firstFree(published, []int{offset}, used, free) == 0
}

// firstFree gives the index of the first offset of candidates whose ports are all valid, free on the host, and not a
// port of main or of an offset in used, or -1.
func firstFree(published []string, candidates, used []int, free func(int) bool) int {
	at := func(offset int) []int {
		var ports []int
		for _, p := range published {
			ports = append(ports, Numbers(Shift(p, offset))...)
		}
		return ports
	}
	var taken []int
	for _, offset := range append([]int{0}, used...) {
		taken = append(taken, at(offset)...)
	}
	for i, offset := range candidates {
		ok := true
		for _, port := range at(offset) {
			if port > MaxPort || slices.Contains(taken, port) || !free(port) {
				ok = false
				break
			}
		}
		if ok {
			return i
		}
	}
	return -1
}
