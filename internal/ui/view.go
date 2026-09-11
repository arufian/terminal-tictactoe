package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"tictactoe/internal/ai"
	"tictactoe/internal/game"
)

var (
	titleStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205")).MarginBottom(1)
	selectedStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205"))
	normalStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("250"))
	boardStyle    = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(1, 2)
	statusStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("244")).MarginBottom(1)
	winStyle      = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("46"))
	loseStyle     = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("196"))
	drawStyle     = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("214"))
	hintStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("240")).MarginTop(1)
	cursorStyle   = lipgloss.NewStyle().Background(lipgloss.Color("237"))
	winCellStyle  = lipgloss.NewStyle().Bold(true).Background(lipgloss.Color("22")).Foreground(lipgloss.Color("46"))
)

var menuItems = []string{"Easy", "Medium", "Hard", "Quit"}

var diffNames = map[ai.Difficulty]string{
	ai.Easy:   "Easy",
	ai.Medium: "Medium",
	ai.Hard:   "Hard",
}

func renderMenu(m Model) string {
	var b strings.Builder
	b.WriteString(titleStyle.Render("TIC-TAC-TOE") + "\n")
	b.WriteString(statusStyle.Render("Play against the computer") + "\n\n")
	for i, item := range menuItems {
		cursor := "  "
		style := normalStyle
		if i == m.menuIdx {
			cursor = "> "
			style = selectedStyle
		}
		b.WriteString(style.Render(cursor+item) + "\n")
	}
	b.WriteString(hintStyle.Render("\n↑/↓ move · Enter select · q quit"))
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, b.String())
}

func renderBoard(m Model) string {
	var b strings.Builder
	b.WriteString(titleStyle.Render("TIC-TAC-TOE") + "\n")
	b.WriteString(statusStyle.Render(fmt.Sprintf("You: X · AI: O · %s", diffNames[m.diff])) + "\n")

	b.WriteString("\n")
	grid := renderGrid(m)
	b.WriteString(boardStyle.Render(grid) + "\n")

	if m.screen == screenGameOver {
		var msg string
		switch {
		case m.winner == nil:
			msg = drawStyle.Render("Draw!")
		case *m.winner == game.Human:
			msg = winStyle.Render("You win!")
		default:
			msg = loseStyle.Render("AI wins!")
		}
		b.WriteString("\n" + msg + "\n")
		b.WriteString(hintStyle.Render("r rematch · m menu · q quit"))
	} else {
		if m.aiThinking {
			b.WriteString(hintStyle.Render("AI thinking..."))
		} else {
			b.WriteString(hintStyle.Render("arrows move · Enter place · q quit"))
		}
	}
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, b.String())
}

func renderGrid(m Model) string {
	var rows []string
	for r := 0; r < 3; r++ {
		var cells []string
		for c := 0; c < 3; c++ {
			idx := r*3 + c
			cell := m.board[idx].String()
			switch {
			case m.over && m.winLine != nil && inLine(idx, *m.winLine):
				cells = append(cells, winCellStyle.Render(" "+cell+" "))
			case idx == m.cursor && !m.over:
				cells = append(cells, cursorStyle.Render(" "+cell+" "))
			default:
				cells = append(cells, " "+cell+" ")
			}
		}
		rows = append(rows, strings.Join(cells, "│"))
	}
	sep := "───┼───┼───"
	return strings.Join(rows, "\n"+sep+"\n")
}

func inLine(idx int, line [3]int) bool {
	for _, l := range line {
		if l == idx {
			return true
		}
	}
	return false
}
