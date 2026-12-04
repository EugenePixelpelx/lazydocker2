package gocui

// trimBuffer runs under writeMutex. Discard references to removed cells in both
// the source and rendered buffers so the garbage collector can reclaim them.
func (v *View) trimBuffer() {
	if v.MaxBufferCells <= 0 && v.MaxBufferLines <= 0 {
		return
	}
	total := 0
	for _, line := range v.lines {
		total += len(line)
	}
	if !(v.MaxBufferCells > 0 && total > v.MaxBufferCells) && !(v.MaxBufferLines > 0 && len(v.lines) > v.MaxBufferLines) {
		return
	}
	// Trimming copies the remaining lines and forces a full re-wrap. Going
	// down to 90% of the limits pays that cost once per many streamed lines
	// instead of once per line.
	targetCells := v.MaxBufferCells - v.MaxBufferCells/10
	targetLines := v.MaxBufferLines - v.MaxBufferLines/10
	drop := 0
	for drop < len(v.lines)-1 && ((v.MaxBufferCells > 0 && total > targetCells) || (v.MaxBufferLines > 0 && len(v.lines)-drop > targetLines)) {
		total -= len(v.lines[drop])
		drop++
	}
	if drop == 0 {
		return
	}
	rows := 0
	width, _ := v.Size()
	if !v.Wrap {
		width = 0
	}
	for _, line := range v.lines[:drop] {
		rows += len(lineWrap(line, width))
	}
	remaining := make([][]cell, len(v.lines)-drop)
	copy(remaining, v.lines[drop:])
	v.lines = remaining
	v.wy = max(0, v.wy-drop)
	if v.ry < drop {
		v.rx = 0
		v.readBuffer = nil
	}
	v.ry = max(0, v.ry-drop)
	v.oy = max(0, v.oy-rows)
	if v.rangeSelectStartY >= 0 {
		v.rangeSelectStartY = -1
	}
	v.searcher.searchPositions = nil
	v.searcher.currentSearchIndex = 0
	v.clearViewLines()
}
