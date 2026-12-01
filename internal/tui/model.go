package tui

import (
	"net"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/xhos/yawn/internal/greetd"
)

type greetdResponseMsg struct {
	resp *greetd.Response
	err  error
}

type clearErrorMsg struct {
	id int
}

type focus int

const (
	focusUsername focus = iota
	focusPassword
	focusCommand
)

type Model struct {
	sockPath string
	conn     net.Conn

	username textinput.Model
	password textinput.Model
	command  textinput.Model

	focused        focus
	editingCommand bool
	waitingForPAM  bool
	starting       bool
	preauth        bool
	preauthWaiting bool
	minimal        bool

	errorMsg string
	errorID  int
	w, h     int
}

func (m *Model) Init() tea.Cmd {
	focusCmd := m.updateFocus()
	if m.preauth && m.username.Value() != "" && m.command.Value() != "" {
		return tea.Batch(focusCmd, m.startAuth())
	}
	return focusCmd
}

func newInput(placeholder, value string, width int, accent lipgloss.Style) textinput.Model {
	ti := textinput.New()
	ti.Placeholder = placeholder
	ti.Prompt = ""
	ti.SetWidth(width)
	ti.SetValue(value)

	s := ti.Styles()
	s.Focused.Text = accent
	s.Blurred.Text = accent
	ti.SetStyles(s)

	return ti
}

func InitialModel(sockPath, cmd, username string, inputWidth int, preauth bool, accentColor string, minimal bool) *Model {
	accent := lipgloss.NewStyle().Foreground(lipgloss.Color("#" + accentColor))

	password := newInput("password", "", inputWidth, accent)
	password.EchoMode = textinput.EchoPassword
	password.EchoCharacter = '•'

	const cmdPlaceholder = "session command"

	m := &Model{
		sockPath: sockPath,
		username: newInput("username", username, inputWidth, accent),
		password: password,
		command:  newInput(cmdPlaceholder, cmd, lipgloss.Width(cmdPlaceholder), accent),
		focused:  focusUsername,
		preauth:  preauth,
		minimal:  minimal,
	}

	if username != "" {
		m.focused = focusPassword
	}

	return m
}
