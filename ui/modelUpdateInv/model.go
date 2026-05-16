package modelUpdateInv

import (


	tea "charm.land/bubbletea/v2"
	"charm.land/bubbles/v2/list"

	"github.com/MyLittlePico/cs-helper/ui/mycmds"
	"github.com/MyLittlePico/cs-helper/ui/simpleList"
	"github.com/MyLittlePico/cs-helper/ui/popup"
	"github.com/MyLittlePico/cs-helper/internal/database"
)

type model struct {
	poping bool
	list tea.Model
	popup tea.Model
	db *database.Queries
	steamID int64
	
}


func New(db *database.Queries, steamID int64) tea.Model{
	var homeModel model
	
	ele := simpleList.Elements{}
	ele.Title = "Update Inventory"
	ele.Items = []list.Item{
		simpleList.Item("Initial Fetch"),
		simpleList.Item("fetch to update"),
		simpleList.Item("diff to remove"),
		simpleList.Item("diff to storage"),
		simpleList.Item("Back"),
	}

	homeModel.poping = false
	homeModel.list = simpleList.InitialModel(ele)
	homeModel.db = db
	homeModel.steamID = steamID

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

	case mycmds.FetchSteamInvMsg:{
		m.popup = popup.NewPopup(msg.Msg)
		m.poping = true
		return m, cmd
	}
	case simpleList.Quit:
		cmd = mycmds.NavigateToPage(mycmds.HomeView)
		return m, cmd

	case simpleList.SelectedMsg:
		switch msg.Msg{
		case "Initial Fetch":
			cmd = func()tea.Msg{
			return mycmds.FetchSteamInv(m.db, m.steamID)
			}
		case "fetch to update":
			m.popup = popup.NewPopup("Under Construction")
			m.poping = true
			
		case "diff to remove":
			m.popup = popup.NewPopup("Under Construction")
			m.poping = true
			
		case "diff to storage":
			m.popup = popup.NewPopup("Under Construction")
			m.poping = true
			
		case "Back":
			cmd = mycmds.NavigateToPage(mycmds.HomeView)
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
