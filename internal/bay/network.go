package bay

import (
	"context"
	"maps"
	"slices"
	"strings"
)

// MissingNetwork is a bay network that no longer exists, with the containers of a project that still name it. Docker
// refuses to start them until they leave it:
//
//	MissingNetwork{Name: "shop-feat-x_bay", Containers: ["shop-db-1"]}
type MissingNetwork struct {
	Name       string
	Containers []string
}

// MissingNetworks returns the bay networks that the containers of project name but that no longer exist, sorted by
// name. Other networks are not bay's to touch, so they never show
func (hangar *Hangar) MissingNetworks(ctx context.Context, project string) ([]MissingNetwork, error) {
	missing, err := hangar.Engine.MissingNetworks(ctx, project)
	if err != nil {
		return nil, err
	}

	var list []MissingNetwork
	for _, name := range slices.Sorted(maps.Keys(missing)) {
		if strings.HasSuffix(name, networkOf("")) {
			list = append(list, MissingNetwork{Name: name, Containers: missing[name]})
		}
	}

	return list, nil
}

// leaveMissing takes each container of network off it, so Docker starts them again
func (hangar *Hangar) leaveMissing(ctx context.Context, network MissingNetwork) error {
	for _, container := range network.Containers {
		if err := hangar.Engine.Disconnect(ctx, network.Name, container); err != nil {
			return err
		}
	}

	return nil
}

// DisconnectMissing takes the containers of project off each bay network that no longer exists, before an up: Docker
// refuses to start a container that names a removed network. It calls left once each network is done, so the line of
// the log follows the disconnect calls of that network, and returns how many it left
func (hangar *Hangar) DisconnectMissing(ctx context.Context, project string, left func(MissingNetwork)) (int, error) {
	missing, err := hangar.MissingNetworks(ctx, project)
	if err != nil {
		return 0, err
	}

	for count, network := range missing {
		if err := hangar.leaveMissing(ctx, network); err != nil {
			return count, err
		}

		left(network)
	}

	return len(missing), nil
}

// RemoveNetwork takes the containers left on network off it, then removes it, and says whether it existed
func (hangar *Hangar) RemoveNetwork(ctx context.Context, network string) (bool, error) {
	left, err := hangar.Engine.NetworkContainers(ctx, network)
	if err != nil {
		return false, err
	}

	for _, container := range left {
		if err := hangar.Engine.Disconnect(ctx, network, container); err != nil {
			return false, err
		}
	}

	return hangar.Engine.RemoveNetwork(ctx, network)
}
