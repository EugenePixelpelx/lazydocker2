package presentation

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/jesseduffield/lazydocker/pkg/commands"
	"github.com/jesseduffield/lazydocker/pkg/config"
)

func TestRenderStatsWithNonFiniteValues(t *testing.T) {
	for _, value := range []float64{math.Inf(1), math.Inf(-1), math.NaN()} {
		container := &commands.Container{}
		for _, v := range []float64{1, value, 3} {
			container.StatHistory = append(container.StatHistory, &commands.RecordedStats{
				DerivedStats: commands.DerivedStats{CPUPercentage: v, MemoryPercentage: v},
				RecordedAt:   time.Now(),
			})
		}
		userConfig := config.GetDefaultConfig()
		for _, spec := range userConfig.Stats.Graphs {
			graph, err := plotGraph(container, spec, 70)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(graph, "NaN") || strings.Contains(graph, "Inf") {
				t.Fatalf("non-finite value %v reached the graph:\n%s", value, graph)
			}
		}
	}
}
