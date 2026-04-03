package app

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type ChatBrowserScreen struct {
	server             *Server
	categories         []Category
	cursor             int
	expandedCategories map[int]bool
	selectedChannelID  string
	channelSelected    bool
	flatList           []browserItem // Flattened list of categories and channels for cursor navigation
}

type browserItem struct {
	itemType    string // "category" or "channel"
	categoryIdx int
	channelIdx  int
	category    *Category
	channel     *Channel
}

func NewChatBrowserScreen(server *Server) ChatBrowserScreen {
	// Mock categories and channels
	categories := []Category{
		{
			ID:   "cat1",
			Name: "ANNOUNCEMENTS",
			Channels: []Channel{
				{ID: "ch1", Name: "📢 announcements"},
				{ID: "ch2", Name: "📰 news"},
				{ID: "ch3", Name: "📅 events"},
			},
		},
		{
			ID:   "cat2",
			Name: "TEXT CHANNELS",
			Channels: []Channel{
				{ID: "ch4", Name: "💬 general"},
				{ID: "ch5", Name: "🎮 gaming"},
				{ID: "ch6", Name: "🎨 creative"},
				{ID: "ch7", Name: "🎵 music"},
			},
		},
		{
			ID:   "cat3",
			Name: "DEVELOPMENT",
			Channels: []Channel{
				{ID: "ch8", Name: "💻 code"},
				{ID: "ch9", Name: "🐛 bugs"},
				{ID: "ch10", Name: "💡 ideas"},
			},
		},
	}

	cb := ChatBrowserScreen{
		server:             server,
		categories:         categories,
		cursor:             0,
		expandedCategories: make(map[int]bool),
	}

	// Expand all categories by default
	for i := range categories {
		cb.expandedCategories[i] = true
	}

	cb.rebuildFlatList()
	return cb
}

func (c *ChatBrowserScreen) rebuildFlatList() {
	c.flatList = []browserItem{}

	for catIdx, cat := range c.categories {
		// Add category item
		c.flatList = append(c.flatList, browserItem{
			itemType:    "category",
			categoryIdx: catIdx,
			category:    &cat,
		})

		// Add channels if expanded
		if c.expandedCategories[catIdx] {
			for chIdx, ch := range cat.Channels {
				channel := ch // Create a copy
				c.flatList = append(c.flatList, browserItem{
					itemType:    "channel",
					categoryIdx: catIdx,
					channelIdx:  chIdx,
					channel:     &channel,
				})
			}
		}
	}
}

func (c ChatBrowserScreen) Update(msg tea.Msg) (ChatBrowserScreen, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if c.cursor > 0 {
				c.cursor--
			}
		case "down", "j":
			if c.cursor < len(c.flatList)-1 {
				c.cursor++
			}
		case "enter", " ":
			if c.cursor < len(c.flatList) {
				item := c.flatList[c.cursor]
				if item.itemType == "category" {
					// Toggle category expansion
					c.expandedCategories[item.categoryIdx] = !c.expandedCategories[item.categoryIdx]
					c.rebuildFlatList()
					// Adjust cursor if needed
					if c.cursor >= len(c.flatList) {
						c.cursor = len(c.flatList) - 1
					}
				} else if item.itemType == "channel" {
					// Select channel
					c.selectedChannelID = item.channel.ID
					c.channelSelected = true
				}
			}
		case "esc", "backspace":
			// Go back to server selection
			c.channelSelected = false
			c.selectedChannelID = ""
		}
	}
	return c, nil
}

func (c ChatBrowserScreen) View() string {
	var b strings.Builder

	if c.server != nil {
		b.WriteString(titleStyle.Render(fmt.Sprintf("🏠 %s", c.server.Name)))
	} else {
		b.WriteString(titleStyle.Render("🏠 Server"))
	}
	b.WriteString("\n\n")

	for i, item := range c.flatList {
		cursor := "  "
		if c.cursor == i {
			cursor = cursorStyle.Render("▶ ")
		}

		if item.itemType == "category" {
			// Render category
			expandIcon := "▼"
			if !c.expandedCategories[item.categoryIdx] {
				expandIcon = "▶"
			}

			categoryText := fmt.Sprintf("%s %s", expandIcon, item.category.Name)
			if c.cursor == i {
				categoryText = selectedStyle.Render(categoryText)
			} else {
				categoryText = normalStyle.Bold(true).Render(categoryText)
			}

			b.WriteString(fmt.Sprintf("%s%s\n", cursor, categoryText))
		} else if item.itemType == "channel" {
			// Render channel (indented)
			channelText := "    " + item.channel.Name
			if c.cursor == i {
				channelText = selectedStyle.Render(channelText)
			} else {
				channelText = normalStyle.Render(channelText)
			}

			b.WriteString(fmt.Sprintf("%s%s\n", cursor, channelText))
		}
	}

	b.WriteString("\n")
	b.WriteString(helpStyle.Render("↑/k ↓/j: navigate • enter/space: select • esc: back • ctrl+c: quit"))

	return lipgloss.NewStyle().Padding(2, 4).Render(b.String())
}

func (c ChatBrowserScreen) GetSelectedChannel() *Channel {
	if !c.channelSelected {
		return nil
	}

	for _, cat := range c.categories {
		for _, ch := range cat.Channels {
			if ch.ID == c.selectedChannelID {
				return &ch
			}
		}
	}
	return nil
}
