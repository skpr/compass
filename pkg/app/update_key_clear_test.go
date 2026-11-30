package app

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/skpr/compass/pkg/app/events"
	"github.com/skpr/compass/pkg/trace"
)

func clearTestModel(t *testing.T) *Model {
	t.Helper()

	m := NewModel("", Options{MaxTraces: 3, MaxLogs: 3})
	m.Init()

	for _, id := range []string{"a", "b", "c", "d"} {
		m.updateTrace(events.Trace{Trace: trace.Trace{Metadata: trace.Metadata{ID: id}}})
	}

	m.updateLog(testLog(0, "info", "A"))
	m.updateLog(testLog(1, "info", "B"))

	return m
}

var keyClear = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("c")}

func TestUpdateKeyClear_Search(t *testing.T) {
	m := clearTestModel(t)

	m.Update(keyClear)

	assert.Zero(t, m.traces.len())
	assert.Zero(t, m.tracesBytes)
	assert.Zero(t, m.search.Len())

	// The logs are on another page and are left alone.
	assert.Equal(t, 2, m.logs.len())
	assert.Equal(t, 2, m.logsTable.Len())

	// What arrives afterwards is collected as before.
	m.updateTrace(events.Trace{Trace: trace.Trace{Metadata: trace.Metadata{ID: "e"}}})
	require.Equal(t, 1, m.search.Len())

	selected, ok := m.selectedTrace()
	require.True(t, ok)
	assert.Equal(t, "e", selected.Metadata.ID)
}

func TestUpdateKeyClear_Logs(t *testing.T) {
	m := clearTestModel(t)
	m.PageSelected = PageLogs

	m.Update(keyClear)

	assert.Zero(t, m.logs.len())
	assert.Zero(t, m.logEntries.len())
	assert.Zero(t, m.logsTable.Len())
	assert.Equal(t, 3, m.traces.len())

	m.updateLog(testLog(2, "info", "C"))
	assert.Equal(t, []string{"C"}, logMessages(m))
}

// Clearing a filtered page clears what is behind the filter too, and the
// filter stays in force for what arrives next.
func TestUpdateKeyClear_Filtered(t *testing.T) {
	m := clearTestModel(t)
	m.filter.SetValue("d")
	m.searchSetRows()
	require.Equal(t, 1, m.search.Len())

	m.Update(keyClear)

	assert.Zero(t, m.traces.len())
	assert.Zero(t, m.search.Len())
	assert.Equal(t, "d", m.filterValue(PageSearch))
}

// An open trace is not a list of anything to clear, and it must not reach back
// and empty the list it was opened from.
func TestUpdateKeyClear_InTrace(t *testing.T) {
	m := openedTrace(t)

	m.Update(keyClear)

	assert.Equal(t, 1, m.traces.len())
	assert.True(t, m.inTrace())
}

// While typing a filter the key is text.
func TestUpdateKeyClear_WhileFiltering(t *testing.T) {
	m := clearTestModel(t)
	m.startFilter()

	m.Update(keyClear)

	assert.Equal(t, 3, m.traces.len())
	assert.Equal(t, "c", m.filter.Value())
}
