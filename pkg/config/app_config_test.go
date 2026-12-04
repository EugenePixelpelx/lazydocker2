package config

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"gopkg.in/yaml.v2"
)

func TestDockerComposeCommandNoFiles(t *testing.T) {
	t.Setenv("CONFIG_DIR", t.TempDir())
	composeFiles := []string{}
	conf, err := NewAppConfig("name", "version", "commit", "date", "buildSource", false, composeFiles, "projectDir", "")
	if err != nil {
		t.Fatalf("Unexpected error: %s", err)
	}

	actual := conf.UserConfig.CommandTemplates.DockerCompose
	expected := "docker compose"
	if actual != expected {
		t.Fatalf("Expected %s but got %s", expected, actual)
	}
}

func TestDockerComposeCommandSingleFile(t *testing.T) {
	t.Setenv("CONFIG_DIR", t.TempDir())
	composeFiles := []string{"one.yml"}
	conf, err := NewAppConfig("name", "version", "commit", "date", "buildSource", false, composeFiles, "projectDir", "")
	if err != nil {
		t.Fatalf("Unexpected error: %s", err)
	}

	actual := conf.UserConfig.CommandTemplates.DockerCompose
	expected := "docker compose -f \"one.yml\""
	if actual != expected {
		t.Fatalf("Expected %s but got %s", expected, actual)
	}
}

func TestDockerComposeCommandMultipleFiles(t *testing.T) {
	t.Setenv("CONFIG_DIR", t.TempDir())
	composeFiles := []string{"one.yml", "two.yml", "three.yml"}
	conf, err := NewAppConfig("name", "version", "commit", "date", "buildSource", false, composeFiles, "projectDir", "")
	if err != nil {
		t.Fatalf("Unexpected error: %s", err)
	}

	actual := conf.UserConfig.CommandTemplates.DockerCompose
	expected := "docker compose -f \"one.yml\" -f \"two.yml\" -f \"three.yml\""
	if actual != expected {
		t.Fatalf("Expected %s but got %s", expected, actual)
	}
}

func TestWritingToConfigFile(t *testing.T) {
	t.Setenv("CONFIG_DIR", t.TempDir())
	// init the AppConfig
	emptyComposeFiles := []string{}
	conf, err := NewAppConfig("name", "version", "commit", "date", "buildSource", false, emptyComposeFiles, "projectDir", "")
	if err != nil {
		t.Fatalf("Unexpected error: %s", err)
	}

	testFn := func(t *testing.T, ac *AppConfig, newValue bool) {
		t.Helper()
		updateFn := func(uc *UserConfig) error {
			uc.ConfirmOnQuit = newValue
			return nil
		}

		err = ac.WriteToUserConfig(updateFn)
		if err != nil {
			t.Fatalf("Unexpected error: %s", err)
		}

		file, err := os.OpenFile(ac.ConfigFilename(), os.O_RDONLY, 0o660)
		if err != nil {
			t.Fatalf("Unexpected error: %s", err)
		}

		sampleUC := UserConfig{}
		err = yaml.NewDecoder(file).Decode(&sampleUC)
		if err != nil {
			t.Fatalf("Unexpected error: %s", err)
		}

		err = file.Close()
		if err != nil {
			t.Fatalf("Unexpected error: %s", err)
		}

		if sampleUC.ConfirmOnQuit != newValue {
			t.Fatalf("Got %v, Expected %v\n", sampleUC.ConfirmOnQuit, newValue)
		}
	}

	// insert value into an empty file
	testFn(t, conf, true)

	// modifying an existing file that already has 'ConfirmOnQuit'
	testFn(t, conf, false)
}

func TestWritingShorterConfigurationDoesNotRetainOldData(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/config.yml"
	if err := os.WriteFile(path, []byte("confirmOnQuit: true\ncustomCommands:\n  containers:\n    - name: old\n      command: old-command\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	config := &AppConfig{ConfigDir: dir}
	if err := config.WriteToUserConfig(func(c *UserConfig) error { *c = UserConfig{}; return nil }); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "{}\n" {
		t.Fatalf("unexpected remaining config: %q", content)
	}
}

func TestEncodeAllFieldsIncludesEmptyValues(t *testing.T) {
	userConfig := GetDefaultConfig()
	userConfig.CustomCommands.Containers = []CustomCommand{{Name: "shell", Command: "sh"}}

	var plain, all bytes.Buffer
	if err := yaml.NewEncoder(&plain).Encode(userConfig); err != nil {
		t.Fatal(err)
	}
	if err := EncodeAllFields(&all, &userConfig); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(plain.String(), "confirmOnQuit") || strings.Contains(plain.String(), "interactive") {
		t.Fatalf("the plain encoder is expected to leave out empty fields:\n%s", plain.String())
	}
	for _, line := range []string{"confirmOnQuit: false", "  scrollPastBottom: false", "  tail: \"\"", "    interactive: false", "  maxDuration: 3m0s"} {
		if !strings.Contains(all.String(), line+"\n") {
			t.Fatalf("missing %q in:\n%s", line, all.String())
		}
	}

	var decoded UserConfig
	if err := yaml.Unmarshal(all.Bytes(), &decoded); err != nil {
		t.Fatal(err)
	}
	var again bytes.Buffer
	if err := EncodeAllFields(&again, &decoded); err != nil {
		t.Fatal(err)
	}
	if again.String() != all.String() {
		t.Fatalf("encoding does not survive a round trip:\n%s", again.String())
	}
}

func TestDefaultConfigDirectoryMustBeAbsolute(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, name := range []string{"CONFIG_DIR", "HOME", "XDG_CONFIG_HOME", "APPDATA", "LOCALAPPDATA"} {
		t.Setenv(name, "")
	}
	if _, err := NewAppConfig("lazydocker", "version", "commit", "date", "buildSource", false, nil, "projectDir", ""); err == nil {
		t.Fatal("configuration was read from a path relative to the working directory")
	}
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("configuration directory was created in the working directory: %v", entries)
	}

	t.Setenv("CONFIG_DIR", "relative")
	appConfig, err := NewAppConfig("lazydocker", "version", "commit", "date", "buildSource", false, nil, "projectDir", "")
	if err != nil {
		t.Fatal(err)
	}
	if appConfig.ConfigDir == "relative" {
		t.Fatal("an explicit relative CONFIG_DIR was not made absolute")
	}
}
