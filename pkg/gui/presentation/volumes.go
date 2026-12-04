package presentation

import (
	"github.com/jesseduffield/lazydocker/pkg/commands"
	"github.com/jesseduffield/lazydocker/pkg/utils"
)

func GetVolumeDisplayStrings(volume *commands.Volume) []string {
	return []string{utils.PrintableLine(volume.Volume.Driver), utils.PrintableLine(volume.Name)}
}
