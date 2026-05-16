package mycmds

import(
	tea "charm.land/bubbletea/v2"

)

type SessionState int

const (
	HomeView SessionState = iota
	InvView
	TradeUpView
	UpdateInvView
)

type NavigateToPageMsg struct {
	State SessionState
}

func NavigateToPage(state SessionState) tea.Cmd {
	return func() tea.Msg {
		return NavigateToPageMsg{State: state}
	}
}
