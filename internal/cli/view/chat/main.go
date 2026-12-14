package chat

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/Kostaaa1/twitch/internal/cli/view/components"
	"github.com/Kostaaa1/twitch/internal/config"
	"github.com/Kostaaa1/twitch/pkg/twitch/chat"
	"github.com/Kostaaa1/twitch/pkg/twitch/helix/auth"
	"github.com/Kostaaa1/twitch/pkg/twitch/usher"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	maxMessagesLimit    = 50
	maxOpenedChatsLimit = 5
)

type Chat struct {
	IsActive bool
	Channel  string
	Messages []string
	Room     chat.Room
}

type errMsg string

type model struct {
	irc             *chat.TwitchIRC
	conf            *config.Config
	viewport        viewport.Model
	labelBox        BoxWithLabel
	width           int
	height          int
	chats           []*Chat
	showHelpMenu    bool
	helperMenuWidth int
	footer          footer
	usher           *usher.Client
	errMsg          errMsg
}

func DefaultScopes() []auth.Scope {
	return []auth.Scope{auth.ChatEdit, auth.ChatRead}
}

// TODO:
// responsive - wrap messages based on window width
// display livestream info - online/ofline, viewers
// display chat history from past 15 min
func Open(ctx context.Context, cfg *config.Config, usher *usher.Client) error {
	vp := viewport.New(0, 0)
	vp.MouseWheelEnabled = true
	vp.MouseWheelDelta = 3
	vp.SetContent("")

	accessToken := cfg.OAuthCreds.UserToken.AccessToken
	login := cfg.User.Login
	opened := cfg.CommandLineChat.OpenedChats

	irc, err := chat.DialIRC(login, accessToken, opened)
	if err != nil {
		return err
	}

	if err := irc.Connect(accessToken, login, opened); err != nil {
		log.Fatal(err)
	}

	go func() {
		if err := irc.Listen(ctx); err != nil {
			log.Fatal(err)
		}
	}()

	var chats []*Chat
	for i, channel := range opened {
		chats = append(chats, createNewChat(channel, i == 0))
	}

	m := model{
		chats:           chats,
		conf:            cfg,
		irc:             irc,
		errMsg:          "",
		width:           0,
		height:          0,
		labelBox:        newBoxWithLabel(cfg.CommandLineChat.Colors.Primary),
		viewport:        vp,
		showHelpMenu:    false,
		helperMenuWidth: 32,
		footer:          newFooter(2),
		usher:           usher,
	}

	if _, err := tea.NewProgram(
		m,
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	).Run(); err != nil {
		return nil
	}

	return nil
}

func (m model) Init() tea.Cmd {
	return m.waitForMsg()
}

type ircMessage struct {
	Data interface{}
}

func (m *model) waitForMsg() tea.Cmd {
	return func() tea.Msg {
		msg := <-m.irc.C
		return ircMessage{Data: msg}
		// switch msg.(type) {
		// case errMsg:
		// 	if errTimer != nil {
		// 		errTimer.Stop()
		// 	}
		// 	errTimer = time.AfterFunc(time.Second*2, func() {
		// 		fmt.Println("RAN AFTER FUNC")
		// 		m.errMsg = ""
		// 	})
		// 	return msg
		// default:
		// }
	}
}

func (m *model) showNoActiveChatsMessage() {
	msg := "No active chats. Use '/add <channel_name>' to join channel."
	m.viewport.SetContent(lipgloss.NewStyle().Faint(true).Render(msg))
}

// func (m *model) openWithVLC(ctx context.Context) error {
// 	chat := m.getActiveChat()
// 	master, err := m.usher.StreamMasterPlaylist(ctx, chat.Channel)
// 	if err != nil {
// 		return err
// 	}
// 	variant, err := master.VariantPlaylistByQuality("1080")
// 	if err != nil {
// 		return err
// 	}
// 	return exec.Command("open", "-a", "VLC", variant.Source).Start()
// }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var (
		tiCmd, vpCmd tea.Cmd
	)

	m.footer.textarea, tiCmd = m.footer.textarea.Update(msg)

	switch msg := msg.(type) {
	case tea.MouseMsg:
		m.viewport, vpCmd = m.viewport.Update(msg)
		return m, tea.Batch(tiCmd, vpCmd)

	case tea.WindowSizeMsg:
		w := msg.Width - 2
		h := msg.Height - 8
		m.labelBox.SetWidth(w)
		m.viewport.Width = w
		m.width = w
		m.height = h
		m.viewport.Height = h - m.footer.height
		m.footer.textarea.SetWidth(w)
		m.viewport.Style = lipgloss.
			NewStyle().
			Width(m.viewport.Width).
			Height(m.viewport.Height)

		if len(m.chats) > 0 && m.chats[0].IsActive {
			m.updateChatViewport(m.chats[0])
		} else if len(m.chats) == 0 {
			m.showNoActiveChatsMessage()
		}

	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyEsc, tea.KeyCtrlC:
			return m, tea.Quit
		case tea.KeyEnter:
			m.sendMessage()
		case tea.KeyCtrlRight, tea.KeyTab:
			m.nextTab()
		case tea.KeyCtrlLeft, tea.KeyShiftTab:
			m.prevTab()
		case tea.KeyCtrlShiftRight:
			m.moveTabForward()
		case tea.KeyCtrlShiftLeft:
			m.moveTabBack()
		case tea.KeyCtrlW:
			m.removeActiveChatAndDisconnect()
		case tea.KeyCtrlO:
			// if err := m.openWithVLC(context.Background()); err != nil {
			// 	m.errMsg = errMsg(err.Error())
			// }
		case tea.KeyCtrlG:
			m.showHelpMenu = !m.showHelpMenu
			if m.showHelpMenu {
				newWidth := m.width - m.helperMenuWidth
				m.viewport.Width = newWidth
			} else {
				m.viewport.Width = m.width
			}
		}

	case errMsg:
		return m, m.waitForMsg()

	case ircMessage:
		switch chanMsg := msg.Data.(type) {
		case chat.Room:
			m.addRoomToChat(chanMsg)
		case chat.Message:
			chat := m.getChat(chanMsg.Metadata.RoomID)
			if chat != nil {
				m.appendMessage(chat, m.FormatMessage(chanMsg, m.width))
			}
		case chat.SubNotice:
			chat := m.getChat(chanMsg.Metadata.RoomID)
			if chat != nil {
				m.appendMessage(chat, m.FormatSubMessage(chanMsg, m.width))
			}
		case chat.Notice:
			if chanMsg.Err != nil {
				// m.irc.C <- errMsg(chanMsg.SystemMsg)
				// m.irc.C <- errMsg(chanMsg.Err.Error())
				if err := m.irc.Close(); err != nil {
					fmt.Println(err)
				}
			}
			chat := m.getChat(chanMsg.DisplayName)
			if chat != nil {
				m.appendMessage(chat, chanMsg.SystemMsg)
			}
		}
		return m, m.waitForMsg()
	}

	return m, tea.Batch(tiCmd)
}

func (m model) View() string {
	if m.width == 0 {
		return ""
	}

	mainContentWidth := m.width
	if m.showHelpMenu {
		mainContentWidth -= m.helperMenuWidth
	}
	m.viewport.Width = mainContentWidth

	main := m.labelBox.SetWidth(m.viewport.Width).RenderBoxWithTabs(m.chats, m.viewport.View())

	mainArea := strings.Builder{}
	mainArea.WriteString(main)
	mainArea.WriteString(m.footer.Render(m))
	mainArea.WriteString(m.renderError())

	if !m.showHelpMenu {
		return mainArea.String()
	}

	helpMenu := components.RenderHelperMenu(m.helperMenuWidth, m.viewport.Height+m.footer.height+4)
	fullView := lipgloss.JoinHorizontal(
		lipgloss.Position(1),
		mainArea.String(),
		helpMenu,
	)

	return fullView
}

func (m *model) renderError() string {
	if m.errMsg != "" {
		return faintStyle.Render(fmt.Sprintf("\n[ERROR] - %s", m.errMsg))
	}
	return ""
}

func (m *model) newMessage(newChat *Chat) chat.Message {
	newMessage := chat.Message{
		Message: m.footer.textarea.Value(),
		Metadata: chat.MessageMetadata{
			RoomID: newChat.Room.RoomID,
			Metadata: chat.Metadata{
				Color:        newChat.Room.Metadata.Color,
				DisplayName:  newChat.Room.Metadata.DisplayName,
				IsMod:        newChat.Room.Metadata.IsMod,
				IsSubscriber: newChat.Room.Metadata.IsSubscriber,
				UserType:     newChat.Room.Metadata.UserType,
			},
		},
	}
	return newMessage
}

func (m *model) sendMessage() {
	if m.footer.textarea.Value() == "" {
		return
	}

	input := m.footer.textarea.Value()

	if !strings.HasPrefix(input, "/") {
		chat := m.getActiveChat()
		if chat != nil {
			m.irc.FormatIRCMsgAndSend("PRIVMSG", chat.Channel, input)
			chat.Messages = append(chat.Messages, m.FormatMessage(m.newMessage(chat), m.width))
			m.updateChatViewport(chat)
		}
	} else {
		m.handleInputCommand(input)
	}

	m.footer.textarea.Reset()
}

func (m *model) handleInputCommand(cmd string) {
	parts := strings.Split(cmd, " ")
	if len(parts) > 2 || len(parts) < 2 {
		return
	}

	switch parts[0] {
	case "/add":
		if len(parts[1]) >= 25 {
			// m.irc.C <- errMsg("Channel name is too long. Limit is 25 characters.")
			return
		}
		channelName := strings.TrimSpace(parts[1])
		m.addChat(channelName, false)
	case "/info":
		fmt.Println(parts[1])
	default:
		// m.irc.C <- errMsg(fmt.Sprintf("invalid command: %s", cmd))
	}
}

func createNewChat(channel string, active bool) *Chat {
	return &Chat{
		IsActive: active,
		Channel:  channel,
		Room:     chat.Room{},
		Messages: []string{
			faintStyle.Render(fmt.Sprintf("Welcome to %s channel", channel)),
		},
	}
}

func (m *model) addChat(channel string, active bool) {
	for _, chat := range m.chats {
		if chat.Channel == channel {
			return
		}
	}

	m.irc.ConnectToChannel(channel)

	c := createNewChat(channel, active)
	m.conf.CommandLineChat.OpenedChats = append(m.conf.CommandLineChat.OpenedChats, channel)
	m.chats = append(m.chats, c)
	m.updateChatViewport(c)
}

func (m *model) removeActiveChatAndDisconnect() {
	openedChats := m.conf.CommandLineChat.OpenedChats
	var chats []*Chat
	newActiveId := -1

	for i, chat := range m.chats {
		if !chat.IsActive {
			chats = append(chats, chat)
		} else {
			openedChats = append(openedChats[:i], openedChats[i+1:]...)
			m.irc.LeaveChannel(chat.Channel)
			newActiveId = i
			if i == len(m.chats)-1 {
				newActiveId--
			}
		}
	}

	if newActiveId > -1 {
		chats[newActiveId].IsActive = true
		chat := chats[newActiveId]
		m.updateChatViewport(chat)
	} else {
		m.showNoActiveChatsMessage()
	}

	m.conf.CommandLineChat.OpenedChats = openedChats
	m.chats = chats
}

func (m *model) appendMessage(chat *Chat, message string) {
	chat.Messages = append(chat.Messages, message)
	if chat.IsActive {
		m.updateChatViewport(chat)
	}
}

func (m *model) updateChatViewport(chat *Chat) {
	if m.viewport.AtBottom() {
		if len(chat.Messages) >= maxMessagesLimit {
			chat.Messages = chat.Messages[len(chat.Messages)-maxMessagesLimit:]
		}
		m.viewport.SetContent(strings.Join(chat.Messages, "\n"))
		m.viewport.GotoBottom()
	}
}

func (m model) getActiveChat() *Chat {
	for i := range m.chats {
		if (m.chats)[i].IsActive {
			return m.chats[i]
		}
	}
	return nil
}

func (m model) getChat(roomID string) *Chat {
	for i := range m.chats {
		if (m.chats)[i].Room.RoomID == roomID || (m.chats)[i].Channel == roomID {
			return m.chats[i]
		}
	}
	return nil
}
