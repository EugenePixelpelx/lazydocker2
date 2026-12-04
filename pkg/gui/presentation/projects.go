package presentation

import (
	"github.com/jesseduffield/lazydocker/pkg/commands"
	"github.com/jesseduffield/lazydocker/pkg/utils"
)

func GetProjectDisplayStrings(project *commands.Project) []string {
	return []string{utils.PrintableLine(project.Name)}
}
