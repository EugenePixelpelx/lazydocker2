package presentation

import (
	"github.com/jesseduffield/lazydocker/pkg/commands"
	"github.com/jesseduffield/lazydocker/pkg/utils"
)

func GetImageDisplayStrings(image *commands.Image) []string {
	return []string{
		utils.PrintableLine(image.Name),
		utils.PrintableLine(image.Tag),
		utils.FormatDecimalBytes(int(image.Image.Size)),
	}
}
