package main

import(
	"log"

	"os"

	"github.com/MyLittlePico/cs-helper/ui"
	
	"github.com/joho/godotenv"
	tea "charm.land/bubbletea/v2"
	
	_ "github.com/lib/pq"
)

func main () {
	godotenv.Load()
	
	f, err := tea.LogToFile("debug.log", "debug")
	if err != nil {
		log.Println("fatal:", err)
		os.Exit(1)
	}
	defer f.Close()

	if _, err := tea.NewProgram(ui.NewMainModel()).Run(); err != nil {
		log.Println("Error running program:", err)
		os.Exit(1)
	}
}

