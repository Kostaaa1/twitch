package spinner

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	colorMuted = lipgloss.Color("#8B8B8B")
	mutedStyle = lipgloss.NewStyle().Foreground(colorMuted)
)

type Message struct {
	ID    string
	Label string
	Bytes int64
	Error error
	Done  bool
}

type Unit struct {
	ID    string
	Label string
	Err   error

	byteCount float64
	estimated time.Time
	startTime time.Time
	elapsed   time.Duration
	done      bool
}

type Model struct {
	ctx       context.Context
	cancel    context.CancelFunc
	spinner   spinner.Model
	width     int
	program   *tea.Program
	exiting   bool
	doneCount int
	channel   chan Message
	units     []*Unit
}

func (m *Model) Send(msg Message) {
	select {
	case m.channel <- msg:
	case <-m.ctx.Done():
	}
}

func (m *Model) markDone(u *Unit, err error) {
	if u.done {
		return
	}
	m.doneCount++
	u.done = true
	u.Err = err
}

type spinnerOpts func(m *Model)

func WithCancelFunc(cancel context.CancelFunc) spinnerOpts {
	return func(m *Model) {
		m.cancel = cancel
	}
}

func (m *Model) isDone() bool {
	return len(m.units) == m.doneCount
}

func New(ctx context.Context, units []*Unit, opts ...spinnerOpts) *Model {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))

	m := &Model{
		ctx:       ctx,
		spinner:   s,
		doneCount: 0,
		channel:   make(chan Message),
		units:     units,
	}

	for _, u := range units {
		if u.Err != nil {
			m.markDone(u, u.Err)
		}
	}

	for _, opt := range opts {
		opt(m)
	}

	return m
}

func (m Model) waitForMsg() tea.Cmd {
	return func() tea.Msg {
		return <-m.channel
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(m.spinner.Tick, m.waitForMsg())
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	for {
		select {
		case <-m.ctx.Done():
			return m.exit()
		default:
			switch msg := msg.(type) {
			case tea.QuitMsg:
				return m.exit()

			case tea.KeyMsg:
				switch msg.String() {
				case "q", "esc", "ctrl+c":
					return m.exit()
				default:
					return m, nil
				}

			case tea.WindowSizeMsg:
				m.width = msg.Width
				return m, nil

			case Message:
				m.updateModelUnit(msg)
				var cmd tea.Cmd
				m.spinner, cmd = m.spinner.Update(msg)
				if m.isDone() {
					return m.exit()
				}
				return m, tea.Batch(cmd, m.waitForMsg())

			default:
				m.updateTime()
				var cmd tea.Cmd
				m.spinner, cmd = m.spinner.Update(msg)
				return m, cmd
			}
		}
	}
}

func (m *Model) updateModelUnit(msg Message) {
	for i := 0; i < len(m.units); i++ {
		unit := m.units[i]
		if unit.ID == msg.ID {
			unit.Label = msg.Label
			unit.byteCount += float64(msg.Bytes)
			if unit.startTime.IsZero() {
				unit.startTime = time.Now()
			}
			unit.elapsed = time.Since(unit.startTime)
			if msg.Error != nil || msg.Done {
				m.markDone(unit, msg.Error)
			}
		}
	}
}

func (m Model) View() string {
	var str strings.Builder
	for _, Unit := range m.units {
		str.WriteString(m.displayUnit(Unit))
	}
	style := lipgloss.NewStyle()
	if m.width > 0 {
		style = style.Width(m.width)
	}
	return style.Render(str.String())
}

func (m *Model) Run() error {
	defer close(m.channel)
	m.program = tea.NewProgram(m)
	if _, err := m.program.Run(); err != nil {
		return err
	}
	return nil
}

func (m *Model) exit() (tea.Model, tea.Cmd) {
	if m.exiting {
		return m, nil
	}
	m.exiting = true
	m.cancel()
	return m, tea.Quit
}

func (m *Model) updateTime() {
	for _, unit := range m.units {
		if !unit.done && unit.byteCount > 0 {
			unit.elapsed = time.Since(unit.startTime)
		}
	}
}

func downloadSpeedMBs(bytes float64, elapsed time.Duration) float64 {
	elapsedSeconds := elapsed.Seconds()
	if elapsedSeconds < 1 {
		elapsedSeconds = 1
	}
	bytesPerSecond := bytes / elapsedSeconds
	kilobytesPerSecond := bytesPerSecond / (1024 * 1024)
	return kilobytesPerSecond
}

func progressMsg(total float64, elapsed time.Duration) string {
	totalConverted := total
	i := 0
	for totalConverted >= 1024 && i < len(sizeUnits)-1 {
		totalConverted /= 1024
		i++
	}
	return fmt.Sprintf(
		"%.2f %s . %.2f MB/s . %s",
		totalConverted,
		sizeUnits[i],
		downloadSpeedMBs(total, elapsed),
		elapsed.Round(time.Millisecond),
	)
}

func (m Model) displayUnit(u *Unit) string {
	if m.width == 0 {
		return ""
	}

	label := m.spinner.Style.Render(u.Label)

	var str strings.Builder
	if u.Err != nil {
		str.WriteString("❌ ")
		str.WriteString(label)
		str.WriteString("\n")
		str.WriteString(mutedStyle.PaddingLeft(3).Render(u.Err.Error()))
		str.WriteString("\n")
		return str.String()
	}

	progress := progressMsg(u.byteCount, u.elapsed)

	if u.done {
		str.WriteString("✅ ")
		str.WriteString(label)
		str.WriteString("\n")
		str.WriteString(mutedStyle.PaddingLeft(3).Render(progress))
		str.WriteString("\n")
	} else {
		str.WriteString(" ")
		str.WriteString(m.spinner.View())
		str.WriteString(label)
		str.WriteString("\n")
		str.WriteString(mutedStyle.PaddingLeft(3).Render(progress))
		str.WriteString("\n")
	}

	return str.String()
}
