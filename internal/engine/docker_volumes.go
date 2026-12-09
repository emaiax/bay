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

func (docker Docker) Volumes(ctx context.Context) ([]string, error) {
	out, err := docker.run(ctx, "", nil, "volume", "ls", "--format", "{{.Name}}")
	return strings.Fields(out), err
}

// VolumeSizes reads docker system df -v, the only command that reports the size of a volume.
func (docker Docker) VolumeSizes(ctx context.Context) (map[string]int64, error) {
	out, err := docker.run(ctx, "", nil, "system", "df", "-v", "--format", "json")
	if err != nil {
		return nil, err
	}
	var usage struct {
		Volumes []struct {
			Name string
			Size any
		}
	}
	if err := json.Unmarshal([]byte(out), &usage); err != nil {
		return nil, err
	}
	sizes := map[string]int64{}
	for _, volume := range usage.Volumes {
		sizes[volume.Name] = bytesOf(volume.Size)
	}
	return sizes, nil
}

// bytesOf reads a size such as 1.2GB. An unknown unit counts as bytes, and anything else as 0.
func bytesOf(value any) int64 {
	match := size.FindStringSubmatch(toString(value))
	if match == nil {
		return 0
	}
	number, err := strconv.ParseFloat(match[1], 64)
	if err != nil {
		return 0
	}
	unit, ok := units[match[2]]
	if !ok {
		unit = 1
	}
	return int64(math.Round(number * unit))
}

func toString(value any) string {
	switch typed := value.(type) {
	case nil:
		return ""
	case string:
		return typed
	case float64:
		return strconv.FormatFloat(typed, 'f', -1, 64)
	}
	return ""
}

func (docker Docker) ProjectVolumes(ctx context.Context, project string) ([]string, error) {
	out, err := docker.run(ctx, "", nil, "volume", "ls", "-q", "--filter", projectLabel(project))
	return strings.Fields(out), err
}

func (docker Docker) RemoveVolume(ctx context.Context, name string) (err error) {
	defer docker.did("volume rm", name)(&err)
	_, err = docker.run(ctx, "", nil, "volume", "rm", name)
	return err
}

// copyImage copies a volume: cp -a keeps owners, modes and links.
const copyImage = "busybox:1.36"

func (docker Docker) CreateVolume(ctx context.Context, name, project, key string) (err error) {
	defer docker.did("volume create", name)(&err)
	_, err = docker.run(ctx, "", nil, "volume", "create", "--label", "com.docker.compose.project="+project,
		"--label", "com.docker.compose.volume="+key, name)
	return err
}

func (docker Docker) CopyVolume(ctx context.Context, from, into string) (err error) {
	defer docker.did("volume copy", from+" to "+into)(&err)
	_, err = docker.run(ctx, "", nil, "run", "--rm", "-v", from+":/from:ro", "-v", into+":/to", copyImage, "cp", "-a",
		"/from/.", "/to/")
	return err
}
