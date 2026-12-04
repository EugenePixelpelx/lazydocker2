package gui

import (
	"testing"

	"github.com/jesseduffield/lazydocker/pkg/commands"
	"github.com/stretchr/testify/assert"
)

func TestContainerClaimingATakenServiceStaysVisible(t *testing.T) {
	shown := &commands.Container{ID: "aaa", ProjectName: "prod", ServiceName: "db"}
	other := &commands.Container{ID: "bbb", ProjectName: "prod", ServiceName: "db"}
	oneOff := &commands.Container{ID: "ccc", ProjectName: "prod", ServiceName: "db", OneOff: true}
	plain := &commands.Container{ID: "ddd"}
	services := []*commands.Service{{Name: "db", ProjectName: "prod", Container: shown}}

	assert.False(t, isStandaloneContainer(shown, services))
	assert.True(t, isStandaloneContainer(other, services))
	assert.True(t, isStandaloneContainer(oneOff, services))
	assert.True(t, isStandaloneContainer(plain, services))
}
