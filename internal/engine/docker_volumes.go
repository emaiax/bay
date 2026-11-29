package engine

import (
	"context"
	"encoding/json"
	"math"
	"regexp"
	"strconv"
	"strings"
)

var (
	units = map[string]float64{"B": 1, "kB": 1e3, "KB": 1e3, "MB": 1e6, "GB": 1e9, "TB": 1e12}
	size  = regexp.MustCompile(`^([\d.]+)\s*([A-Za-z]+)$`)
)

func (d Docker) Volumes(ctx context.Context) ([]string, error) {
	out, err := d.run(ctx, "", nil, "volume", "ls", "--format", "{{.Name}}")
	return strings.Fields(out), err
}

// VolumeSizes reads docker system df -v, the only command that reports the size of a volume.
func (d Docker) VolumeSizes(ctx context.Context) (map[string]int64, error) {
	out, err := d.run(ctx, "", nil, "system", "df", "-v", "--format", "json")
	if err != nil {
		return nil, err
	}
	var df struct {
		Volumes []struct {
			Name string
			Size any
		}
	}
	if err := json.Unmarshal([]byte(out), &df); err != nil {
		return nil, err
	}
	sizes := map[string]int64{}
	for _, v := range df.Volumes {
		sizes[v.Name] = bytesOf(v.Size)
	}
	return sizes, nil
}

// bytesOf reads a size such as 1.2GB. An unknown unit counts as bytes, and anything else as 0.
func bytesOf(v any) int64 {
	m := size.FindStringSubmatch(toString(v))
	if m == nil {
		return 0
	}
	n, err := strconv.ParseFloat(m[1], 64)
	if err != nil {
		return 0
	}
	unit, ok := units[m[2]]
	if !ok {
		unit = 1
	}
	return int64(math.Round(n * unit))
}

func toString(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	}
	return ""
}
