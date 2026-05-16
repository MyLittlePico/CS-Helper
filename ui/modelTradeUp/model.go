package modelTradeUp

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
	categortList tea.Model
	qualityList  tea.Model
	collectionList tea.Model

	popup tea.Model
	db *database.Queries
	steamID int64
	
}

func eleForHome() simpleList.Elements{
	return simpleList.Elements{
	Title : "Update Inventory",
	Items : []list.Item{
		simpleList.Item("New Formula"),
		simpleList.Item("Stored Formula"),
		simpleList.Item("Back"),
		},
	}
}
func eleForCate() simpleList.Elements{
	return simpleList.Elements{
	Title : "Update Inventory",
	Items : []list.Item{
		simpleList.Item("Consumer Grade"),
		simpleList.Item("Industrial Grade"),
		simpleList.Item("Mil-Spec Grade"),
		simpleList.Item("Restricted"),
		simpleList.Item("Classified"),
		simpleList.Item("Covert"),
		},
	}
}
func eleForQuil() simpleList.Elements{
	return simpleList.Elements{
	Title : "Update Inventory",
	Items : []list.Item{
		simpleList.Item("Normal"),
		simpleList.Item("StatTrak™"),
		},
	}
}


func New(db *database.Queries, steamID int64) tea.Model{
	var homeModel model

	homeModel.poping = false
	homeModel.list = simpleList.InitialModel(eleForHome())
	homeModel.categortList = simpleList.InitialModel(eleForCate())
	homeModel.qualityList = simpleList.InitialModel(eleForQuil())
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

	case simpleList.SelectedMsg:
		switch msg.Msg{

		case "New Formula":
			m.popup = popup.NewPopup("Under Construction")
			m.poping = true
		case "Stored Formula":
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
