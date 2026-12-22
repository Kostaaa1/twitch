package spinner

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	colorMuted         = lipgloss.Color("#8B8B8B")
	mutedStyle         = lipgloss.NewStyle().Foreground(colorMuted)
	redForegroundStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("9")).Bold(true)
	progressStyle      = lipgloss.NewStyle().PaddingLeft(3)
	progressSep        = " . "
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

	byteCount      float64
	estimatedTotal float64
	startTime      time.Time
	elapsed        time.Duration
	done           bool
}

type Model struct {
	spinner   spinner.Model
	width     int
	program   *tea.Program
	exiting   bool
	doneCount int
	channel   chan Message
	units     []*Unit
}

func (m *Model) SendDone(id, label string, err error) {
	m.program.Send(Message{
		ID:    id,
		Label: label,
		Bytes: 0,
		Done:  true,
		Error: err,
	})
}

func (m *Model) SendProgress(id, label string, n int64) {
	m.program.Send(Message{
		ID:    id,
		Label: label,
		Bytes: n,
		Error: nil,
		Done:  false,
	})
}

func (m *Model) Stop() { m.program.Quit() }

func (m *Model) markDone(u *Unit, err error) {
	if u.done {
		return
	}
	m.doneCount++
	u.done = true
	u.Err = err
}

type spinnerOpts func(m *Model)

func (m *Model) isDone() bool {
	return len(m.units) == m.doneCount
}

func New(units []*Unit, opts ...spinnerOpts) *Model {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))

	m := &Model{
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

func (m *Model) Run(ctx context.Context) error {
	defer close(m.channel)
	m.program = tea.NewProgram(m, tea.WithContext(ctx))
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

// TODO: finish progress view
//  ⣾ 2958519273 · xqc
//    45% · 267.9 MB / ~595 MB · 5.2 MB/s · 0:51 · 1:02 left

//  ⣾ xqc · clip
//    80% · 12.1 / 15.2 MB · 4.8 MB/s · 0:03

//  ⣾ xqc · ● LIVE
//    1.2 GB · 3.1 MB/s · 1:05:22

//  ✅ 2958519273 · ohnepixel
//    595.2 MB in 1:53 · 5.3 MB/s

//  ❌ 2958519274 · ohnepixel
//    file already exists: videos/ohnepixel/vods/...

func progressMsg(estimatedTotal, total float64, elapsed time.Duration) string {
	totalConverted := total
	i := 0
	for totalConverted >= 1000 && i < len(sizeUnits)-1 {
		totalConverted /= 1000
		i++
	}
	prefix := ""
	if estimatedTotal == 0 {
		prefix += redForegroundStyle.Render("● LIVE")
	} else {
		// progress percentile
	}
	totalsize := strconv.FormatFloat(totalConverted, 'f', 2, 64) + " " + sizeUnits[i]
	speedmbs := strconv.FormatFloat(downloadSpeedMBs(total, elapsed), 'f', 2, 64) + " " + "MB/s"
	elapsedf := elapsed.Round(time.Millisecond).String()
	s := []string{totalsize, speedmbs, elapsedf}
	return prefix + mutedStyle.Render(progressSep, strings.Join(s, progressSep))
}

func (m Model) displayUnit(u *Unit) string {
	if m.width == 0 {
		return ""
	}

	label := m.spinner.Style.Render(u.Label)

	var icon, detail string
	switch {
	case u.Err != nil:
		icon, detail = "❌ ", u.Err.Error()
	case u.done:
		icon, detail = "✅ ", progressMsg(u.estimatedTotal, u.byteCount, u.elapsed)
	default:
		icon, detail = " "+m.spinner.View(), progressMsg(u.estimatedTotal, u.byteCount, u.elapsed)
	}

	return icon + label + "\n" + progressStyle.Render(detail) + "\n"
}
