package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
)


type model struct {
    choices []string
    cursor int
    selected map[int]struct{}
}

func (m model) Init() tea.Cmd {
    return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd){

    switch msg:= msg.(type) {
    case tea.KeyPressMsg:
    switch msg.String() {
        case "ctrl+c", "q":
            return m, tea.Quit
        
        case "up", "k":
            if m.cursor > 0 {
                m.cursor--
            }

        case "down", "j":
            if m.cursor < len(m.choices) - 1{
                m.cursor++
            }
        
        case "space", "enter":
            // with m.selected[m.cursor], we are checking if the item is already selected or not
            // the delete() function will remove the item from model.selected if the item was already selected
            // meaning already present in the selected field
            // if the item was not already selected, we add struct{}{} to selected field.

            // struct{}{} is used to store the selection data without using any bytes in memory
            _,ok := m.selected[m.cursor]
            if ok{
                delete(m.selected, m.cursor)
            }else {
                m.selected[m.cursor] = struct{}{}
            }
        }
    }

    return m, nil
}

func (m model) View() tea.View {
    s := "\nWhat should we buy at the market\n"

    for i, choice := range m.choices {
        cursor := " " // no cursor
        if m.cursor == i {
            cursor = ">"
        }

        // is this choice selected?
        checked := " " // initially not selected 
        if _,ok := m.selected[i]; ok {
            checked = "x"
        }

        s += fmt.Sprintf("\n%s [%s] %s\n", cursor, checked, choice)
    }

    s += "\npress ctrl + c or q to quit.\n"

    return tea.NewView(s)
}

func initialModel() model{
    return model{
        choices: []string{"Buy Carrots","Buy Celery"},

        selected: make(map[int]struct{}), 
    }
}

func main(){
    p:= tea.NewProgram(initialModel())
    if _, err :=p.Run(); err != nil{
        fmt.Printf("err : %v", err)
        os.Exit(1)
    }
}
