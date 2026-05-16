package modelHome

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"charm.land/bubbles/v2/list"

	"github.com/MyLittlePico/cs-helper/ui/mycmds"
	"github.com/MyLittlePico/cs-helper/ui/simpleList"
	"github.com/MyLittlePico/cs-helper/ui/popup"
)

type model struct {
	poping bool
	exiting bool
	list tea.Model
	popup tea.Model
	
}

func New(steamID int64) tea.Model{
	var homeModel model
	
	ele := simpleList.Elements{}
	ele.Title = fmt.Sprintf("Current SteamID : %v", steamID)
	ele.Items = []list.Item{
		simpleList.Item("Inventory"),
		simpleList.Item("Trade Up"),
		simpleList.Item("Update Inenvtory"),
		simpleList.Item("Quit"),
	}

	homeModel.poping = true
	homeModel.exiting = false
	homeModel.list = simpleList.InitialModel(ele)
	homeModel.popup = popup.NewPopup(fmt.Sprintf("Logged in as %v",steamID))
	
	return homeModel 
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := message.(type) {

	case popup.ExitPopup:
		m.poping = false
		return m, cmd

	case simpleList.SelectedMsg:
		switch msg.Msg{
		case "Inventory":
			cmd = mycmds.NavigateToPage(mycmds.InvView)
		case "Trade Up":
			cmd = mycmds.NavigateToPage(mycmds.TradeUpView)
		case "Update Inenvtory":
			cmd = mycmds.NavigateToPage(mycmds.UpdateInvView)
		case "Quit":
			cmd = tea.Quit
		}
		return m, cmd
		
	case tea.KeyPressMsg:
		if m.poping{
			m.popup,cmd = m.popup.Update(message)
			return m, cmd
		}
	}

	m.list, cmd = m.list.Update(message)
	return m, cmd
}

func (m model) View() tea.View {
	if m.poping{
		return m.popup.View()
	}
	return m.list.View()
}
