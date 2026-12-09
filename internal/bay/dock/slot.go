package dock

import (
	"fmt"
	"hash/crc32"
	"slices"
	"strconv"
)

// A dock numbers a worktree. With ports.offset hash, the offset of a worktree is a hash of the project and the name,
// the same on every machine; with step, it is dock times step. Main is dock 0, with offset 0.
const (
	MainSlot            = 0
	firstSlot, LastSlot = 1, 99
	MaxPort             = 65535
	// A hashed offset is from HashMin, and keeps every port of the worktree at Limit or below: the ephemeral ports
	// start at 32768 on Linux and at 49152 on macOS.
	HashMin = 1000
	Limit   = 32767
	tries   = 100
)

// SlotOffset is the offset of a slot by step.
func SlotOffset(slot, step int) int { return (slot - MainSlot) * step }

// SlotLabel names a slot in a sentence: "main dock", or "dock 2".
func SlotLabel(slot int) string {
	if slot == MainSlot {
		return "main dock"
	}
	return "dock " + strconv.Itoa(slot)
}

func freeSlots(used []int) []int {
	var slots []int
	for slot := firstSlot; slot <= LastSlot; slot++ {
		if !slices.Contains(used, slot) {
			slots = append(slots, slot)
		}
	}
	return slots
}

// SlotByStep gives the lowest unused slot whose offset leaves every port free, and that offset. Two ports of main step
// times n apart make slot n land on a port of main, so used, the offsets of the worktrees, matters as well.
func SlotByStep(published []string, usedSlots, used []int, step int, free func(int) bool) (slot, offset int, err error) {
	slots := freeSlots(usedSlots)
	offsets := make([]int, len(slots))
	for i, freeSlot := range slots {
		offsets[i] = SlotOffset(freeSlot, step)
	}
	index := firstFree(published, offsets, used, free)
	if index < 0 {
		return 0, 0, fmt.Errorf("no free dock from %d to %d", firstSlot, LastSlot)
	}
	return slots[index], offsets[index], nil
}

// SlotByHash gives the lowest slot that no worktree uses, which only names the worktree, and the hashed offset of key,
// a hash of the project and the name.
func SlotByHash(published []string, key string, usedSlots, used []int, free func(int) bool) (slot, offset int, err error) {
	slots := freeSlots(usedSlots)
	if len(slots) == 0 {
		return 0, 0, fmt.Errorf("no free dock from %d", firstSlot)
	}
	offset, err = hashed(published, key, used, free)
	return slots[0], offset, err
}

// hashed gives the offset of key, or of key#1, key#2 and so on while it collides. CRC32 IEEE: the
// offsets of TestSlotByHashGivesFixedOffsets come from it, and another hash moves the ports of every new worktree.
func hashed(published []string, key string, used []int, free func(int) bool) (int, error) {
	top := 0
	for _, entry := range published {
		for _, port := range numbers(entry) {
			top = max(top, port)
		}
	}
	span := Limit - top - HashMin
	if span < 1 {
		return 0, fmt.Errorf("port %d of main leaves no room for a worktree below %d", top, Limit)
	}
	candidates := make([]int, tries)
	for i := range tries {
		hashKey := key
		if i > 0 {
			hashKey = key + "#" + strconv.Itoa(i)
		}
		candidates[i] = HashMin + int(crc32.ChecksumIEEE([]byte(hashKey))%uint32(span))
	}
	index := firstFree(published, candidates, used, free)
	if index < 0 {
		return 0, fmt.Errorf("no free offset for %s in %d tries", key, tries)
	}
	return candidates[index], nil
}

// OffsetFree says whether every port of main moved by offset is valid, free on the host, and not a port of main or of
// an offset in used, as a dock bay reset keeps must be.
func OffsetFree(published []string, offset int, used []int, free func(int) bool) bool {
	return firstFree(published, []int{offset}, used, free) == 0
}

// firstFree gives the index of the first offset of candidates whose ports are all valid, free on the host, and not a
// port of main or of an offset in used, or -1.
func firstFree(published []string, candidates, used []int, free func(int) bool) int {
	portsAt := func(offset int) []int {
		var ports []int
		for _, entry := range published {
			ports = append(ports, numbers(shift(entry, offset))...)
		}
		return ports
	}
	taken := map[int]bool{}
	for _, offset := range append([]int{0}, used...) {
		for _, port := range portsAt(offset) {
			taken[port] = true
		}
	}
	for i, offset := range candidates {
		ok := true
		for _, port := range portsAt(offset) {
			if port > MaxPort || taken[port] || !free(port) {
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
