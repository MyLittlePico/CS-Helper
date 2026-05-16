package popup

import (
	tea "charm.land/bubbletea/v2"

)



type ExitPopup struct{}

type model struct {
	msg     string
}

func NewPopup(msg string) model{
	return model{msg: msg,}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg.(type) {
	case tea.KeyPressMsg:
		return m, func() tea.Msg {
			return ExitPopup{}
		}
	default:
		return m, nil
	}
}

func (m model) View() tea.View {
	return tea.NewView("\n"+m.msg +"\n\nPress any key")
}
