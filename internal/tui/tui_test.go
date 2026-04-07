package tui

import (
	"context"
	"testing"
	"time"

	"github.com/Cyberwex/portctl/internal/killer"
	"github.com/Cyberwex/portctl/internal/scanner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- Mock scanner ---

type mockScanner struct {
	err     error
	entries []scanner.PortEntry
}

func (m *mockScanner) ScanListeningPorts(_ context.Context) ([]scanner.PortEntry, error) {
	return m.entries, m.err
}

func sampleEntries() []scanner.PortEntry {
	return []scanner.PortEntry{
		{Port: 8080, Proto: "tcp", PID: 123, ProcessName: "node", User: "faridh", LocalAddr: "127.0.0.1", State: "LISTEN", StartTime: time.Now().Add(-2 * time.Hour)},
		{Port: 3000, Proto: "tcp", PID: 456, ProcessName: "java", User: "root", LocalAddr: "0.0.0.0", State: "LISTEN", Docker: "webapp"},
		{Port: 22, Proto: "tcp", PID: 0, State: "LISTEN", LocalAddr: "0.0.0.0"},
		{Port: 5432, Proto: "tcp", PID: 789, ProcessName: "postgres", User: "postgres", LocalAddr: "127.0.0.1", State: "LISTEN"},
	}
}

func newTestModel() Model {
	s := &mockScanner{entries: sampleEntries()}
	k := killer.NewProcessKiller(s)
	m := NewModel(s, k, Config{Interval: time.Second})
	m.width = 120
	m.height = 30
	m.entries = sampleEntries()
	m.applyFilterAndSort()
	return m
}

// --- Table tests ---

// modelFromUpdate extracts Model from tea.Model which may be *Model or Model
// depending on whether handleKey (pointer receiver) or Update (value receiver) ran.
func modelFromUpdate(tm tea.Model) Model {
	switch v := tm.(type) {
	case *Model:
		return *v
	case Model:
		return v
	default:
		panic("unexpected type from Update")
	}
}

func TestRenderTableHeader(t *testing.T) {
	h := RenderTableHeader(120)
	assert.Contains(t, h, "PORT")
	assert.Contains(t, h, "PROCESS")
	assert.Contains(t, h, "DOCKER")
}

func TestRenderTableRow_Normal(t *testing.T) {
	e := &scanner.PortEntry{Port: 3000, Proto: "tcp", PID: 123, ProcessName: "node", User: "faridh", LocalAddr: "127.0.0.1", State: "LISTEN"}
	row := RenderTableRow(e, 120, false)
	assert.Contains(t, row, "3000")
	assert.Contains(t, row, "node")
	assert.Contains(t, row, "127.0.0.1")
}

func TestRenderTableRow_Selected(t *testing.T) {
	e := &scanner.PortEntry{Port: 3000, Proto: "tcp", PID: 123, ProcessName: "node"}
	row := RenderTableRow(e, 120, true)
	assert.Contains(t, row, "3000")
}

func TestRenderTableRow_SystemProcess(t *testing.T) {
	e := &scanner.PortEntry{Port: 22, Proto: "tcp", PID: 0, State: "LISTEN"}
	row := RenderTableRow(e, 120, false)
	assert.Contains(t, row, "[system]")
}

func TestRenderTableRow_DockerProcess(t *testing.T) {
	e := &scanner.PortEntry{Port: 8080, Proto: "tcp", PID: 1, ProcessName: "proxy", Docker: "webapp"}
	row := RenderTableRow(e, 120, false)
	assert.Contains(t, row, "webapp")
}

func TestRenderTableRow_EmptyLocalAddr(t *testing.T) {
	e := &scanner.PortEntry{Port: 80, Proto: "tcp"}
	row := RenderTableRow(e, 120, false)
	assert.Contains(t, row, "*")
}

// --- Sort tests ---

func TestSortColumn_String(t *testing.T) {
	assert.Equal(t, "PORT", SortPort.String())
	assert.Equal(t, "PID", SortPID.String())
	assert.Equal(t, "PROCESS", SortProcess.String())
	assert.Equal(t, "USER", SortUser.String())
	assert.Equal(t, "UPTIME", SortUptime.String())
}

func TestNextSortColumn(t *testing.T) {
	assert.Equal(t, SortPID, NextSortColumn(SortPort))
	assert.Equal(t, SortPort, NextSortColumn(SortUptime))
}

func TestSortEntries_ByPort(t *testing.T) {
	entries := sampleEntries()
	SortEntries(entries, SortPort)
	assert.Equal(t, uint16(22), entries[0].Port)
	assert.Equal(t, uint16(3000), entries[1].Port)
}

func TestSortEntries_ByPID(t *testing.T) {
	entries := sampleEntries()
	SortEntries(entries, SortPID)
	assert.Equal(t, 0, entries[0].PID)
}

func TestSortEntries_ByProcess(t *testing.T) {
	entries := sampleEntries()
	SortEntries(entries, SortProcess)
	// [system] < java < node < postgres
	assert.Equal(t, "[system]", entries[0].DisplayName())
}

func TestSortEntries_ByUser(t *testing.T) {
	entries := sampleEntries()
	SortEntries(entries, SortUser)
	// "" < "faridh" < "postgres" < "root"
	assert.Equal(t, "", entries[0].User)
}

// --- Filter tests ---

func TestFilterModel_Apply_Empty(t *testing.T) {
	f := FilterModel{}
	entries := sampleEntries()
	result := f.Apply(entries)
	assert.Equal(t, entries, result)
}

func TestFilterModel_Apply_ByPort(t *testing.T) {
	f := FilterModel{Input: "80", Active: true}
	entries := sampleEntries()
	result := f.Apply(entries)
	require.Len(t, result, 1)
	assert.Equal(t, uint16(8080), result[0].Port)
}

func TestFilterModel_Apply_ByProcess(t *testing.T) {
	f := FilterModel{Input: "node", Active: true}
	entries := sampleEntries()
	result := f.Apply(entries)
	require.Len(t, result, 1)
	assert.Equal(t, "node", result[0].ProcessName)
}

func TestFilterModel_Apply_ByDocker(t *testing.T) {
	f := FilterModel{Input: "webapp", Active: true}
	entries := sampleEntries()
	result := f.Apply(entries)
	require.Len(t, result, 1)
	assert.Equal(t, "webapp", result[0].Docker)
}

func TestFilterModel_Apply_CaseInsensitive(t *testing.T) {
	f := FilterModel{Input: "NODE", Active: true}
	entries := sampleEntries()
	result := f.Apply(entries)
	require.Len(t, result, 1)
}

func TestFilterModel_Apply_NoMatch(t *testing.T) {
	f := FilterModel{Input: "xyz", Active: true}
	entries := sampleEntries()
	result := f.Apply(entries)
	assert.Empty(t, result)
}

func TestFilterModel_View_Active(t *testing.T) {
	f := FilterModel{Input: "node", Active: true}
	v := f.View(10, 1)
	assert.Contains(t, v, "/")
	assert.Contains(t, v, "node")
	assert.Contains(t, v, "1/10")
}

func TestFilterModel_View_Inactive(t *testing.T) {
	f := FilterModel{Input: "node", Active: false}
	v := f.View(10, 1)
	assert.Empty(t, v)
}

// --- Detail tests ---

func TestDetailModel_View_Hidden(t *testing.T) {
	d := DetailModel{Visible: false}
	assert.Empty(t, d.View(20))
}

func TestDetailModel_View_NilEntry(t *testing.T) {
	d := DetailModel{Visible: true, Entry: nil}
	assert.Empty(t, d.View(20))
}

func TestDetailModel_View_Normal(t *testing.T) {
	e := &scanner.PortEntry{Port: 3000, Proto: "tcp", PID: 123, ProcessName: "node", User: "faridh", LocalAddr: "127.0.0.1", State: "LISTEN"}
	d := DetailModel{Visible: true, Entry: e}
	v := d.View(20)
	assert.Contains(t, v, "3000")
	assert.Contains(t, v, "node")
	assert.Contains(t, v, "127.0.0.1:3000")
	assert.Contains(t, v, "faridh")
}

func TestDetailModel_View_Docker(t *testing.T) {
	e := &scanner.PortEntry{Port: 8080, Docker: "webapp", ProcessName: "proxy"}
	d := DetailModel{Visible: true, Entry: e}
	v := d.View(20)
	assert.Contains(t, v, "Docker Container")
	assert.Contains(t, v, "webapp")
}

func TestDisplayAddr(t *testing.T) {
	assert.Equal(t, "127.0.0.1:3000", displayAddr("127.0.0.1", 3000))
	assert.Equal(t, "*:80", displayAddr("", 80))
}

// --- Keys tests ---

func TestDefaultKeyMap(t *testing.T) {
	km := DefaultKeyMap()
	assert.NotEmpty(t, km.Up.Keys())
	assert.NotEmpty(t, km.Down.Keys())
	assert.NotEmpty(t, km.Quit.Keys())
	assert.NotEmpty(t, km.Kill.Keys())
}

func TestHelpEntries(t *testing.T) {
	entries := HelpEntries()
	assert.Greater(t, len(entries), 5)
	// Check that quit entry exists.
	var found bool
	for _, e := range entries {
		if e.Key == "q" {
			found = true
		}
	}
	assert.True(t, found)
}

// --- App model tests ---

func TestNewModel_Defaults(t *testing.T) {
	s := &mockScanner{}
	k := killer.NewProcessKiller(s)
	m := NewModel(s, k, Config{})
	assert.Equal(t, time.Second, m.config.Interval)
	assert.Equal(t, SortPort, m.sortCol)
}

func TestModel_View_TooSmall(t *testing.T) {
	m := newTestModel()
	m.width = 30
	m.height = 5
	v := m.View()
	assert.Contains(t, v, "Terminal too small")
}

func TestModel_View_Help(t *testing.T) {
	m := newTestModel()
	m.showHelp = true
	v := m.View()
	assert.Contains(t, v, "Keyboard Shortcuts")
	assert.Contains(t, v, "Quit")
	// All keybinding entries should be present.
	for _, e := range HelpEntries() {
		assert.Contains(t, v, e.Desc, "help should contain description: %s", e.Desc)
	}
}

func TestHelpRowAlignment(t *testing.T) {
	// Verify that helpKeyStyle produces fixed-width output regardless of key length.
	short := lipgloss.Width(helpKeyStyle.Render("/"))
	long := lipgloss.Width(helpKeyStyle.Render("enter"))
	assert.Equal(t, short, long, "key column should have fixed width")
}

func TestModel_View_Normal(t *testing.T) {
	m := newTestModel()
	v := m.View()
	assert.Contains(t, v, "portctl watch")
	assert.Contains(t, v, "PORT")
	// Entries are sorted by port, so 22 should appear.
	assert.Contains(t, v, "22")
}

func TestModel_View_EmptyState(t *testing.T) {
	s := &mockScanner{entries: nil}
	k := killer.NewProcessKiller(s)
	m := NewModel(s, k, Config{})
	m.width = 120
	m.height = 30
	m.applyFilterAndSort()
	v := m.View()
	assert.Contains(t, v, "No listening ports found")
}

func TestModel_View_WithFilter(t *testing.T) {
	m := newTestModel()
	m.filter.Active = true
	m.filter.Input = "node"
	m.applyFilterAndSort()
	v := m.View()
	assert.Contains(t, v, "node")
	assert.Contains(t, v, "/")
}

func TestModel_View_WithDetail(t *testing.T) {
	m := newTestModel()
	m.detail.Visible = true
	m.detail.Entry = &m.filtered[0]
	v := m.View()
	assert.Contains(t, v, "Process Details")
}

func TestModel_View_ConfirmKill(t *testing.T) {
	m := newTestModel()
	m.confirmKill = true
	v := m.View()
	assert.Contains(t, v, "Kill PID")
	assert.Contains(t, v, "[y/n]")
}

func TestModel_Update_WindowSize(t *testing.T) {
	m := newTestModel()
	updated, _ := m.Update(tea.WindowSizeMsg{Width: 200, Height: 50})
	model := modelFromUpdate(updated)
	assert.Equal(t, 200, model.width)
	assert.Equal(t, 50, model.height)
}

func TestModel_Update_ScanResult(t *testing.T) {
	m := newTestModel()
	entries := []scanner.PortEntry{
		{Port: 9999, Proto: "tcp", PID: 1, ProcessName: "test"},
	}
	updated, _ := m.Update(scanResultMsg{entries: entries})
	model := modelFromUpdate(updated)
	assert.Len(t, model.entries, 1)
	assert.Equal(t, uint16(9999), model.entries[0].Port)
}

func TestModel_Update_ScanError(t *testing.T) {
	m := newTestModel()
	updated, _ := m.Update(scanResultMsg{err: assert.AnError})
	model := modelFromUpdate(updated)
	assert.Error(t, model.err)
}

func TestModel_Update_ClearStatus(t *testing.T) {
	m := newTestModel()
	m.statusMsg = "something"
	updated, _ := m.Update(clearStatusMsg{})
	model := modelFromUpdate(updated)
	assert.Empty(t, model.statusMsg)
}

func TestModel_Navigation(t *testing.T) {
	m := newTestModel()
	assert.Equal(t, 0, m.cursor)

	// Move down.
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	model := modelFromUpdate(updated)
	assert.Equal(t, 1, model.cursor)

	// Move up.
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}})
	model = modelFromUpdate(updated)
	assert.Equal(t, 0, model.cursor)

	// Can't go above 0.
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}})
	model = modelFromUpdate(updated)
	assert.Equal(t, 0, model.cursor)
}

func TestModel_ToggleHelp(t *testing.T) {
	m := newTestModel()
	assert.False(t, m.showHelp)

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
	model := modelFromUpdate(updated)
	assert.True(t, model.showHelp)

	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
	model = modelFromUpdate(updated)
	assert.False(t, model.showHelp)
}

func TestModel_EscClosesHelp(t *testing.T) {
	m := newTestModel()
	m.showHelp = true

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEscape})
	model := modelFromUpdate(updated)
	assert.False(t, model.showHelp)
}

func TestModel_EscClosesDetail(t *testing.T) {
	m := newTestModel()
	m.detail.Visible = true
	m.detail.Entry = &m.filtered[0]

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEscape})
	model := modelFromUpdate(updated)
	assert.False(t, model.detail.Visible)
}

func TestModel_EnterOpensDetail(t *testing.T) {
	m := newTestModel()

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model := modelFromUpdate(updated)
	assert.True(t, model.detail.Visible)
	assert.NotNil(t, model.detail.Entry)
}

func TestModel_FilterMode(t *testing.T) {
	m := newTestModel()

	// Enter filter mode.
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	model := modelFromUpdate(updated)
	assert.True(t, model.filter.Active)

	// Type "node".
	for _, r := range "node" {
		updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		model = modelFromUpdate(updated)
	}
	assert.Equal(t, "node", model.filter.Input)
	assert.Len(t, model.filtered, 1)

	// Backspace.
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyBackspace})
	model = modelFromUpdate(updated)
	assert.Equal(t, "nod", model.filter.Input)

	// Escape clears filter.
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyEscape})
	model = modelFromUpdate(updated)
	assert.False(t, model.filter.Active)
	assert.Empty(t, model.filter.Input)
	assert.Len(t, model.filtered, 4)
}

func TestModel_FilterEnterConfirms(t *testing.T) {
	m := newTestModel()
	m.filter.Active = true
	m.filter.Input = "node"
	m.applyFilterAndSort()

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model := modelFromUpdate(updated)
	assert.False(t, model.filter.Active)
	assert.Equal(t, "node", model.filter.Input)
}

func TestModel_SortCycle(t *testing.T) {
	m := newTestModel()
	assert.Equal(t, SortPort, m.sortCol)

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	model := modelFromUpdate(updated)
	assert.Equal(t, SortPID, model.sortCol)
	assert.Contains(t, model.statusMsg, "Sort: PID")
}

func TestModel_KillSystemProcess(t *testing.T) {
	m := newTestModel()
	// Navigate to PID 0 entry (first after sort by port = port 22).
	assert.Equal(t, 0, m.filtered[0].PID)

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'K'}})
	model := modelFromUpdate(updated)
	assert.False(t, model.confirmKill, "should not enter confirm mode for PID 0")
	assert.Contains(t, model.statusMsg, "Cannot kill system process")
}

func TestModel_KillConfirmCancel(t *testing.T) {
	m := newTestModel()
	// Move to a process with a real PID (port 3000, PID 456).
	m.cursor = 1

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'K'}})
	model := modelFromUpdate(updated)
	assert.True(t, model.confirmKill)

	// Press 'n' to cancel.
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}})
	model = modelFromUpdate(updated)
	assert.False(t, model.confirmKill)
	assert.Contains(t, model.statusMsg, "canceled")
}

func TestPadCell(t *testing.T) {
	assert.Equal(t, "  hi", padCell("hi", 4, true))
	assert.Equal(t, "hi  ", padCell("hi", 4, false))
	assert.Equal(t, "hell", padCell("hello", 4, false))
}

// --- Helpers for checking View doesn't panic ---

func TestModel_View_AllStates(t *testing.T) {
	states := []struct {
		modify func(*Model)
		name   string
	}{
		{name: "default", modify: func(_ *Model) {}},
		{name: "help", modify: func(m *Model) { m.showHelp = true }},
		{name: "filter active", modify: func(m *Model) { m.filter.Active = true; m.filter.Input = "test" }},
		{name: "detail visible", modify: func(m *Model) {
			m.detail.Visible = true
			m.detail.Entry = &m.filtered[0]
		}},
		{name: "confirm kill", modify: func(m *Model) { m.confirmKill = true }},
		{name: "error state", modify: func(m *Model) { m.err = assert.AnError }},
		{name: "narrow terminal", modify: func(m *Model) { m.width = 70 }},
	}

	for _, tt := range states {
		t.Run(tt.name, func(t *testing.T) {
			m := newTestModel()
			tt.modify(&m)
			v := m.View()
			assert.NotEmpty(t, v)
			assert.NotContains(t, v, "panic")
		})
	}
}

func TestModel_View_StatusBar(t *testing.T) {
	m := newTestModel()
	m.lastRefresh = time.Now()
	m.filter.Input = "test"
	m.statusMsg = "hello"
	v := m.View()
	assert.Contains(t, v, "filter")
	assert.Contains(t, v, "sort: PORT")
	assert.Contains(t, v, "hello")
}

func TestModel_Init(t *testing.T) {
	s := &mockScanner{entries: sampleEntries()}
	k := killer.NewProcessKiller(s)
	m := NewModel(s, k, Config{Interval: time.Second})
	cmd := m.Init()
	assert.NotNil(t, cmd)
}
