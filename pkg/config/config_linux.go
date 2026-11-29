package config

// GetPlatformDefaultConfig gets the defaults for the platform
func GetPlatformDefaultConfig() OSConfig {
	return OSConfig{
		OpenCommand:     `xdg-open {{filename}}`,
		OpenLinkCommand: `xdg-open {{link}}`,
	}
}
