package presentation

import (
	"github.com/jesseduffield/lazydocker/pkg/commands"
	"github.com/jesseduffield/lazydocker/pkg/utils"
)

func GetNetworkDisplayStrings(network *commands.Network) []string {
	return []string{utils.PrintableLine(network.Network.Driver), utils.PrintableLine(network.Name)}
}
