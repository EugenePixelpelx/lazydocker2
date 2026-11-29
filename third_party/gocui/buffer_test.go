package gocui

import (
	"fmt"
	"strings"
	"testing"
)

func TestStreamingBufferLimitsAndSearch(t *testing.T) {
	v := newView("main", 0, 0, 14, 8, OutputNormal)
	v.Wrap = true
	v.MaxBufferCells = 200
	v.MaxBufferLines = 10
	v.MaxLineCells = 40
	v.SetOnSelectItem(func(int, int, int) error { return nil })
	for i := 0; i < 1000; i++ {
		_, err := fmt.Fprintf(v, "line %04d some text\n", i)
		if err != nil {
			t.Fatal(err)
		}
		cells := 0
		for _, line := range v.lines {
			cells += len(line)
		}
		if cells > 200 || len(v.lines) > 10 {
			t.Fatalf("unbounded history: %d cells, %d lines", cells, len(v.lines))
		}
		v.refreshViewLines(13)
	}
	if err := v.Search("0999"); err != nil {
		t.Fatal(err)
	}
	if len(v.searcher.searchPositions) != 1 {
		t.Fatal("recent log must remain searchable")
	}
	if err := v.Search("0001"); err != nil {
		t.Fatal(err)
	}
	if len(v.searcher.searchPositions) != 0 {
		t.Fatal("discarded log remains in search")
	}
	v.SetContent(strings.Repeat("x", 100000))
	if len(v.lines) != 1 || len(v.lines[0]) > 40 {
		t.Fatal("newline-free output exceeded bound")
	}
	v.WriteString("\nnew\n")
	if !strings.Contains(v.Buffer(), "new") {
		t.Fatal("writer did not recover after long line")
	}
	v.Clear()
	if len(v.lines) != 0 || len(v.viewLines) != 0 {
		t.Fatal("clear retained content")
	}
}
func TestStreamingBufferCountsEmptyLines(t *testing.T) {
	v := newView("main", 0, 0, 14, 8, OutputNormal)
	v.MaxBufferLines = 10
	v.MaxBufferCells = 100
	v.MaxLineCells = 10
	v.WriteString(strings.Repeat("\n", 10000))
	if len(v.lines) > 10 {
		t.Fatal("empty lines exceed bound")
	}
}
