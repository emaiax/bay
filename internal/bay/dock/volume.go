package dock

import (
	"github.com/emaiax/bay/internal/bay/config"
	"github.com/emaiax/bay/internal/engine/compose/parser"
)

// VolumeName gives the Docker name of a volume key of compose, or a config error when compose has no such volume
func VolumeName(compose parser.Compose, key string) (string, error) {
	if name, ok := compose.VolumeName(key); ok {
		return name, nil
	}
	return "", config.Error{Message: "no volume " + key + " in docker compose config"}
}
