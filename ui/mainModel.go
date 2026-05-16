package ui

import (

	"log"
	"os"
	"strconv"
	"database/sql"

	tea "charm.land/bubbletea/v2"

	"github.com/MyLittlePico/cs-helper/internal/database"

	"github.com/MyLittlePico/cs-helper/ui/modelHome"
	"github.com/MyLittlePico/cs-helper/ui/modelTradeUp"
	"github.com/MyLittlePico/cs-helper/ui/modelUpdateInv"
	"github.com/MyLittlePico/cs-helper/ui/mycmds"


)
	



type MainModel struct {
	state			mycmds.SessionState
	width       	int
	height      	int
	steamID			int64
	db				*database.Queries

	homeModel		tea.Model
	updateInvModel	tea.Model
	tradeupModel	tea.Model
}


func NewMainModel() MainModel {

	steamIdStr := os.Getenv("STEAMID")
	steamID, err := strconv.ParseInt(steamIdStr, 10, 64)
	if err != nil{
		log.Printf("There's been an error:%s", err)
	}

	dbURL := os.Getenv("DB_URL")
	db, err := sql.Open("postgres", dbURL)
	if err != nil{
		log.Printf("There's been an error:%s", err)
	}

	dbQuery := database.New(db)

	homeModel := modelHome.New(steamID)
	updateInvModel := modelUpdateInv.New(dbQuery, steamID)
	tradeupModel := modelTradeUp.New(dbQuery, steamID)

	return MainModel{
		state:		mycmds.HomeView,
		homeModel:	homeModel,
		updateInvModel: updateInvModel,
		tradeupModel : tradeupModel,
	}
}

func (m MainModel) Init() tea.Cmd {
	log.Println("Program Started")
	return nil
}

func (m MainModel) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := message.(type) {
	case tea.WindowSizeMsg:
		m.height = msg.Height
		m.width = msg.Width

	case mycmds.NavigateToPageMsg:
		m.state = msg.State
	}

	switch m.state{
		case mycmds.HomeView:
			m.homeModel,cmd = m.homeModel.Update(message)
		case mycmds.UpdateInvView:
			m.updateInvModel,cmd = m.updateInvModel.Update(message)
		case mycmds.TradeUpView:
			m.tradeupModel, cmd = m.tradeupModel.Update(message)
		}

	return m, cmd 
}

func (m MainModel) View() tea.View {
	switch m.state {
	case mycmds.HomeView:
		return m.homeModel.View()
	case mycmds.UpdateInvView:
		return m.updateInvModel.View()
	case mycmds.TradeUpView:
		return m.tradeupModel.View()
	default:
		return tea.NewView("Under Construction")
	}
}



