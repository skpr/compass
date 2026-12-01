package app

import (
	tea "github.com/charmbracelet/bubbletea"
)

// updateKeyClear empties the list on the page which is showing.
//
// Only the page on screen: clearing the traces to get a clean run of requests
// should not also throw away the logs which explain why one of them failed.
// The trace pages have nothing of their own to clear, so the key does nothing
// there rather than reaching behind the open trace.
func (m *Model) updateKeyClear() (tea.Model, tea.Cmd) {
	switch m.PageSelected {
	case PageSearch:
		m.traces.clear()
		m.tracesBytes = 0
		m.visible = nil

		if m.search != nil {
			m.searchSetRows()
			m.search.GotoTop()
		}

	case PageLogs:
		m.logs.clear()
		m.logEntries.clear()

		if m.logsTable != nil {
			m.logsSetRows()
			m.logsTable.GotoTop()
		}
	}

	return m, nil
}
