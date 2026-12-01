package tui

import (
	"fmt"
	"net"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/xhos/yawn/internal/greetd"
)

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		return m, nil

	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c":
			m.cancelAndClose()
			return m, tea.Quit

		case "esc":
			if m.editingCommand {
				return m, m.setEditingCommand(false)
			}
			m.cancelAndClose()
			return m, tea.Quit

		case "f2":
			if m.waitingForPAM {
				return m, nil
			}
			return m, m.setEditingCommand(!m.editingCommand)

		case "tab", "shift+tab":
			if m.waitingForPAM || m.editingCommand {
				return m, nil
			}
			m.focused = (m.focused + 1) % 2
			return m, m.updateFocus()

		case "enter":
			m.errorMsg = ""

			switch {
			case m.editingCommand:
				return m, m.setEditingCommand(false)
			case m.waitingForPAM:
				return m, nil
			case m.preauthWaiting:
				m.preauthWaiting = false
				answer := m.password.Value()
				return m, m.respond(&answer)
			case m.username.Value() == "":
				m.focused = focusUsername
				return m, m.updateFocus()
			case m.password.Value() == "":
				m.focused = focusPassword
				return m, m.updateFocus()
			case m.command.Value() == "":
				return m, m.setError("command not set (press F2 to edit)")
			}
			return m, m.startAuth()
		}

	case greetdResponseMsg:
		m.waitingForPAM = false
		if msg.err != nil {
			return m, m.fail(fmt.Sprintf("connection error: %s", msg.err))
		}
		return m, m.handleResponse(msg.resp)

	case clearErrorMsg:
		if msg.id == m.errorID {
			m.errorMsg = ""
		}
		return m, nil
	}

	var cmd tea.Cmd
	switch m.focused {
	case focusUsername:
		m.username, cmd = m.username.Update(msg)
	case focusPassword:
		m.password, cmd = m.password.Update(msg)
	case focusCommand:
		m.command, cmd = m.command.Update(msg)
	}
	return m, cmd
}

func (m *Model) handleResponse(resp *greetd.Response) tea.Cmd {
	switch resp.Type {
	case "success":
		if m.starting {
			return tea.Quit
		}
		m.starting = true
		req := &greetd.Request{
			Type: "start_session",
			Cmd:  []string{m.command.Value()},
			Env:  []string{},
		}
		return m.send(req, "failed to start session")

	case "error":
		if resp.ErrorType == "auth_error" {
			return m.fail("login incorrect")
		}
		return m.fail(fmt.Sprintf("error: %s", resp.Description))

	case "auth_message":
		switch resp.AuthMessageType {
		case "secret", "visible":
			answer := m.password.Value()
			if m.preauthWaiting && answer == "" {
				return nil
			}
			m.preauthWaiting = false
			return m.respond(&answer)

		case "info", "error":
			cmd := m.respond(nil)
			if resp.AuthMessageType == "error" && m.conn != nil {
				cmd = tea.Batch(cmd, m.setError(resp.AuthMessage))
			}
			return cmd

		default:
			return m.fail(fmt.Sprintf("unknown auth message type: %s", resp.AuthMessageType))
		}

	default:
		return m.fail(fmt.Sprintf("unexpected response: %s", resp.Type))
	}
}

func (m *Model) respond(answer *string) tea.Cmd {
	req := &greetd.Request{
		Type:     "post_auth_message_response",
		Response: answer,
	}
	return m.send(req, "failed to respond")
}

func (m *Model) send(req *greetd.Request, errPrefix string) tea.Cmd {
	if err := req.Encode(m.conn); err != nil {
		return m.fail(fmt.Sprintf("%s: %s", errPrefix, err))
	}
	m.waitingForPAM = true
	return m.waitForResponse()
}

func (m *Model) fail(msg string) tea.Cmd {
	m.cancelAndClose()
	m.waitingForPAM = false
	m.starting = false
	m.preauthWaiting = false
	m.password.SetValue("")
	return m.setError(msg)
}

func (m *Model) setEditingCommand(on bool) tea.Cmd {
	m.editingCommand = on
	if on {
		m.focused = focusCommand
	} else {
		m.focused = focusPassword
	}
	return m.updateFocus()
}

func (m *Model) updateFocus() tea.Cmd {
	m.username.Blur()
	m.password.Blur()
	m.command.Blur()

	switch m.focused {
	case focusUsername:
		return m.username.Focus()
	case focusPassword:
		return m.password.Focus()
	case focusCommand:
		return m.command.Focus()
	}
	return nil
}

func (m *Model) waitForResponse() tea.Cmd {
	conn := m.conn
	return func() tea.Msg {
		resp, err := greetd.DecodeResponse(conn)
		return greetdResponseMsg{resp: resp, err: err}
	}
}

func (m *Model) cancelAndClose() {
	if m.conn != nil {
		req := &greetd.Request{Type: "cancel_session"}
		req.Encode(m.conn)
		m.conn.Close()
		m.conn = nil
	}
}

func (m *Model) setError(msg string) tea.Cmd {
	m.errorMsg = msg
	m.errorID++
	errorID := m.errorID
	return tea.Tick(5*time.Second, func(time.Time) tea.Msg {
		return clearErrorMsg{id: errorID}
	})
}

func (m *Model) startAuth() tea.Cmd {
	if m.conn != nil {
		m.conn.Close()
		m.conn = nil
	}

	conn, err := net.Dial("unix", m.sockPath)
	if err != nil {
		return m.setError(fmt.Sprintf("failed to connect: %s", err))
	}
	m.conn = conn
	m.starting = false
	m.preauthWaiting = m.preauth

	req := &greetd.Request{
		Type:     "create_session",
		Username: m.username.Value(),
	}
	if err := req.Encode(m.conn); err != nil {
		m.preauthWaiting = false
		m.conn.Close()
		m.conn = nil
		return m.setError(fmt.Sprintf("failed to create session: %s", err))
	}
	m.waitingForPAM = true
	return m.waitForResponse()
}
