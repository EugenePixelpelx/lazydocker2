package config

import (
	"fmt"
	"reflect"
	"runtime"
	"strings"

	"github.com/jesseduffield/lazydocker/pkg/utils"
)

func validateCommandTemplates(config *UserConfig) error {
	templates := reflect.ValueOf(config.CommandTemplates)
	for i := 0; i < templates.NumField(); i++ {
		if err := utils.ValidateCommandTemplate(templates.Field(i).String()); err != nil {
			return fmt.Errorf("commandTemplates.%s: %w", templates.Type().Field(i).Name, err)
		}
	}
	for _, commands := range []CustomCommands{config.CustomCommands, config.BulkCommands} {
		for _, group := range [][]CustomCommand{commands.Containers, commands.Services, commands.Images, commands.Volumes, commands.Networks} {
			for _, command := range group {
				if runtime.GOOS == "windows" && command.Shell && strings.Contains(command.Command, "{{") {
					return fmt.Errorf("custom command %q: templated shell commands require POSIX shell; use shell: false on Windows", command.Name)
				}
				if err := utils.ValidateCommandTemplate(command.Command); err != nil {
					return fmt.Errorf("custom command %q: %w", command.Name, err)
				}
			}
		}
	}
	return nil
}
