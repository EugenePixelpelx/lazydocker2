package commands

import (
	"context"

	"github.com/moby/moby/api/types/network"
	"github.com/moby/moby/client"
	"github.com/sirupsen/logrus"
)

// Network : A docker Network
type Network struct {
	Name          string
	Network       network.Summary
	Client        *client.Client
	OSCommand     *OSCommand
	Log           *logrus.Entry
	DockerCommand LimitedDockerCommand
}

// RefreshNetworks gets the networks and stores them
func (c *DockerCommand) RefreshNetworks() ([]*Network, error) {
	result, err := c.Client.NetworkList(context.Background(), client.NetworkListOptions{})
	if err != nil {
		return nil, err
	}

	ownNetworks := make([]*Network, len(result.Items))

	for i, nw := range result.Items {
		ownNetworks[i] = &Network{
			Name:          nw.Name,
			Network:       nw,
			Client:        c.Client,
			OSCommand:     c.OSCommand,
			Log:           c.Log,
			DockerCommand: c,
		}
	}

	return ownNetworks, nil
}

// PruneNetworks prunes networks
func (c *DockerCommand) PruneNetworks() error {
	_, err := c.Client.NetworkPrune(context.Background(), client.NetworkPruneOptions{})
	return err
}

// Remove removes the network. The daemon resolves an argument as an ID before
// it tries names, so a network named after another network's ID would
// otherwise get that one removed.
func (v *Network) Remove() error {
	_, err := v.Client.NetworkRemove(context.Background(), v.Network.ID, client.NetworkRemoveOptions{})
	return err
}
