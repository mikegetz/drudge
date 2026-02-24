package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/mikegetz/godrudge"
	"golang.org/x/term"
)

func printDrudgeTopHeadlines(c godrudge.Client, terminalWidth int) {
	for _, headline := range c.Page.TopHeadlines {
		fmt.Print(headline.Style.Width(terminalWidth).Align(lipgloss.Left).Render(headline.Title))
	}
	fmt.Print(strings.Repeat("\n", 2))
}

func printDrudgeMainHeadlines(c godrudge.Client, terminalWidth int) {
	fmt.Println(horizontalRule(terminalWidth, 1))
	fmt.Print(strings.Repeat("\n", 1))
	for _, headline := range c.Page.MainHeadlines {
		fmt.Print(headline.Style.Width(terminalWidth).Align(lipgloss.Center).Render(headline.Title))
	}
	fmt.Print(strings.Repeat("\n", 2))
	fmt.Println(horizontalRule(terminalWidth, 1))
}

func printDrudgeBody(c godrudge.Client, terminalWidth int) {
	const cs = "  "
	numColumns := len(c.Page.HeadlineColumns)

	colWidth := (terminalWidth - len(cs)*(numColumns-1)) / numColumns

	// Determine the maximum column size
	maxColumnSize := determineMaximumColumnSize(c.Page.HeadlineColumns)

	var body string
	for row := 0; row < maxColumnSize; row++ {
		for colIndex, column := range c.Page.HeadlineColumns {
			if row < len(column) {
				currentHeadline := column[row]
				if len(column[row].Title) > colWidth {
					body += currentHeadline.Style.Width(colWidth).Render(currentHeadline.Title[:colWidth-3] + "...")
				} else {
					body += currentHeadline.Style.Width(colWidth).Render(currentHeadline.Title)
				}
			} else {
				body += strings.Repeat(" ", colWidth)
			}
			if colIndex < len(c.Page.HeadlineColumns)-1 {
				body += cs // Add space between columns
			}

		}
		body += "\n" // New line after each row
	}
	fmt.Print(body)
}

func horizontalRule(terminalWidth int, columns int) string {
	if columns < 1 {
		columns = 1
	}

	// Return horizontal rule
	return strings.Repeat("-", (terminalWidth / columns))
}

func getTerminalWidth() (int, error) {
	width, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		return 120, err
	}
	return width, nil
}
