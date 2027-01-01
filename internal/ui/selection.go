package ui

func (m Model) isSelected(path string) bool {
	_, ok := m.selected[path]
	return ok
}

func (m *Model) toggleSelection() {
	index, ok := m.highlightedIndex()
	if !ok {
		return
	}
	path := m.repositories[index].Path

	if m.isSelected(path) {
		delete(m.selected, path)
		if m.rangeAnchor == index {
			m.rangeAnchor = -1
			for i := len(m.repositories) - 1; i >= 0; i-- {
				if m.isSelected(m.repositories[i].Path) {
					m.rangeAnchor = i
					break
				}
			}
		}
	} else {
		m.selected[path] = struct{}{}
		m.rangeAnchor = index
	}
	m.refreshTable()
}

func (m *Model) selectRange() {
	index, ok := m.highlightedIndex()
	if !ok {
		return
	}

	anchorPosition := -1
	for position, visibleIndex := range m.visible {
		if visibleIndex == m.rangeAnchor {
			anchorPosition = position
			break
		}
	}
	if anchorPosition == -1 {
		m.rangeAnchor = index
		anchorPosition = m.table.Cursor()
	}

	start := min(anchorPosition, m.table.Cursor())
	end := max(anchorPosition, m.table.Cursor())
	for _, visibleIndex := range m.visible[start : end+1] {
		m.selected[m.repositories[visibleIndex].Path] = struct{}{}
	}
	m.refreshTable()
}

func (m *Model) clearSelection() {
	clear(m.selected)
	m.rangeAnchor = -1
	m.refreshTable()
}

func (m Model) fetchTargetIndexes() []int {
	if len(m.selected) == 0 {
		if index, ok := m.highlightedIndex(); ok {
			return []int{index}
		}
		return nil
	}

	targets := make([]int, 0, len(m.selected))
	for index, repo := range m.repositories {
		if m.isSelected(repo.Path) {
			targets = append(targets, index)
		}
	}
	return targets
}
