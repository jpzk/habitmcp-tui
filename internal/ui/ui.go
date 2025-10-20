package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/jpzk/habitmcp-tui/internal/api"
	"github.com/jpzk/habitmcp-tui/internal/auth"
	"github.com/jpzk/habitmcp-tui/internal/config"
	"github.com/jpzk/habitmcp-tui/internal/models"
)

type view int

const (
	loginView view = iota
	habitsListView
	habitDetailView
	addHabitView
	editHabitView
	dateSelectionView
	deleteConfirmView
)

type dateItem struct {
	date        time.Time
	dateStr     string
	dayStr      string
	isCompleted bool
	habit       *models.Habit
}

func (i dateItem) Title() string {
	status := " "
	if i.isCompleted {
		checkStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#04B575"))
		status = checkStyle.Render("✅")
	}
	dateDisplay := i.date.Format("2006-01-02")
	dayDisplay := i.date.Format("Monday")

	if i.date.Format("2006-01-02") == time.Now().Format("2006-01-02") {
		dayDisplay += " (Today)"
	}

	return fmt.Sprintf("%s %s - %s", status, dateDisplay, dayDisplay)
}

func (i dateItem) Description() string {
	return ""
}

func (i dateItem) FilterValue() string {
	return i.dateStr
}

type habitItem struct {
	habit models.Habit
}

func (i habitItem) Title() string {
	status := " "
	habitName := i.habit.Name
	icon := i.habit.Icon

	if i.habit.IsCompletedToday() {
		checkStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#04B575"))
		status = checkStyle.Render("✅")
		dimStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#666666"))
		habitName = dimStyle.Render(i.habit.Name)
		icon = dimStyle.Render(i.habit.Icon)
	}
	return fmt.Sprintf("%s %s %s", status, icon, habitName)
}

func (i habitItem) Description() string {
	var parts []string

	if i.habit.Description != nil && *i.habit.Description != "" {
		parts = append(parts, *i.habit.Description)
	}

	currentStreak := 0
	longestStreak := 0
	completionRate := 0.0

	if i.habit.Stats != nil {
		currentStreak = i.habit.Stats.CurrentStreak
		longestStreak = i.habit.Stats.LongestStreak
		completionRate = i.habit.Stats.CompletionRate
	}

	streakInfo := fmt.Sprintf("🔥 Streak: %d", currentStreak)
	bestInfo := fmt.Sprintf("Best: %d", longestStreak)
	rateInfo := fmt.Sprintf("30D: %.0f%%", completionRate)

	statsLine := fmt.Sprintf("%s  │  %s  │  %s", streakInfo, bestInfo, rateInfo)
	parts = append(parts, statsLine)

	if len(parts) == 1 {
		return parts[0]
	}

	return parts[0] + " · " + parts[1]
}

func (i habitItem) FilterValue() string {
	return i.habit.Name
}

type model struct {
	currentView view
	config      *config.Config
	authManager *auth.Manager
	apiClient   *api.Client

	habits       []models.Habit
	selectedIdx  int
	list         list.Model
	dateList     list.Model
	progress     progress.Model
	err          error
	message      string
	messageTimer *time.Timer

	usernameInput textinput.Model
	passwordInput textinput.Model
	focusIndex    int
	isRegistering bool

	nameInput        textinput.Model
	descriptionInput textinput.Model
	addFocusIndex    int
	editingHabit     *models.Habit

	selectedHabit    *models.Habit
	selectedDate     time.Time
	dateOffset       int
	dateScrollOffset int
	habitToDelete    *models.Habit

	username string

	width  int
	height int
	ready  bool
}

type errMsg struct{ err error }

func (e errMsg) Error() string { return e.err.Error() }

type habitsLoadedMsg struct {
	habits []models.Habit
}

type habitCompletedMsg struct {
	habitID int
}

type successMsg struct {
	message string
}

func Start() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	authMgr := auth.NewManager()
	username := ""
	if cfg.CurrentUsername != nil {
		authMgr.SetCurrentUsername(*cfg.CurrentUsername)
		username = *cfg.CurrentUsername
	}

	apiClient := api.NewClient(authMgr, cfg)

	usernameInput := textinput.New()
	usernameInput.Placeholder = "Username"
	usernameInput.Focus()
	usernameInput.CharLimit = 50
	usernameInput.Width = 30

	passwordInput := textinput.New()
	passwordInput.Placeholder = "Password"
	passwordInput.EchoMode = textinput.EchoPassword
	passwordInput.EchoCharacter = '•'
	passwordInput.CharLimit = 100
	passwordInput.Width = 30

	nameInput := textinput.New()
	nameInput.Placeholder = "Habit name (e.g., Morning Run)"
	nameInput.Focus()
	nameInput.CharLimit = 100
	nameInput.Width = 50

	descriptionInput := textinput.New()
	descriptionInput.Placeholder = "Description (optional)"
	descriptionInput.CharLimit = 200
	descriptionInput.Width = 50

	habitDelegate := list.NewDefaultDelegate()
	habitDelegate.ShowDescription = true
	habitDelegate.SetHeight(2)

	// Use default styles and customize colors
	styles := list.NewDefaultItemStyles()
	styles.SelectedTitle = styles.SelectedTitle.
		Foreground(lipgloss.Color("#FAFAFA")).
		Bold(true)
	styles.SelectedDesc = styles.SelectedDesc.
		Foreground(lipgloss.Color("#FAFAFA"))
	styles.NormalTitle = styles.NormalTitle.
		Foreground(lipgloss.Color("#FAFAFA"))
	styles.NormalDesc = styles.NormalDesc.
		Foreground(lipgloss.Color("#888888"))

	habitDelegate.Styles = styles

	habitsList := list.New([]list.Item{}, habitDelegate, 0, 0)
	habitsList.Title = "My Habits"
	habitsList.SetShowStatusBar(false)
	habitsList.SetFilteringEnabled(true)
	habitsList.Styles.Title = lipgloss.NewStyle().
		Background(lipgloss.Color("#7D56F4")).
		Foreground(lipgloss.Color("#FAFAFA")).
		Padding(0, 1).
		Bold(true)

	prog := progress.New(progress.WithDefaultGradient())
	prog.Width = 40

	dateDelegate := list.NewDefaultDelegate()
	dateDelegate.ShowDescription = false
	dateDelegate.SetHeight(1)

	// Use default styles and customize colors
	dateStyles := list.NewDefaultItemStyles()
	dateStyles.SelectedTitle = dateStyles.SelectedTitle.
		Foreground(lipgloss.Color("#7D56F4")).
		Bold(true)
	dateStyles.NormalTitle = dateStyles.NormalTitle.
		Foreground(lipgloss.Color("#FAFAFA"))

	dateDelegate.Styles = dateStyles

	datesList := list.New([]list.Item{}, dateDelegate, 0, 0)
	datesList.Title = "Completion History"
	datesList.SetShowStatusBar(false)
	datesList.SetFilteringEnabled(false)
	datesList.Styles.Title = lipgloss.NewStyle().
		Background(lipgloss.Color("#7D56F4")).
		Foreground(lipgloss.Color("#FAFAFA")).
		Padding(0, 1).
		Bold(true)

	m := model{
		currentView:      loginView,
		config:           cfg,
		authManager:      authMgr,
		apiClient:        apiClient,
		usernameInput:    usernameInput,
		passwordInput:    passwordInput,
		nameInput:        nameInput,
		descriptionInput: descriptionInput,
		list:             habitsList,
		dateList:         datesList,
		progress:         prog,
		username:         username,
	}

	if authMgr.IsAuthenticated() {
		m.currentView = habitsListView
		return tea.NewProgram(&m, tea.WithAltScreen()).Start()
	}

	return tea.NewProgram(&m, tea.WithAltScreen()).Start()
}

func (m *model) Init() tea.Cmd {
	if m.authManager.IsAuthenticated() {
		return m.loadHabits
	}
	return nil
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		h := msg.Height - 8
		if h < 10 {
			h = 10
		}
		w := msg.Width - 4
		if w < 40 {
			w = 40
		}

		m.list.SetSize(w, h)
		m.dateList.SetSize(w, h)

		if !m.ready {
			m.ready = true
		}
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "q":
			if m.currentView == habitsListView {
				return m, tea.Quit
			} else if m.currentView == dateSelectionView {
				m.currentView = habitsListView
				m.selectedHabit = nil
				return m, nil
			}
		case "esc":
			if m.currentView == habitDetailView || m.currentView == addHabitView || m.currentView == editHabitView || m.currentView == dateSelectionView || m.currentView == deleteConfirmView {
				m.currentView = habitsListView
				m.selectedHabit = nil
				m.editingHabit = nil
				m.habitToDelete = nil
				return m, nil
			}
		}

		switch m.currentView {
		case loginView:
			return m.updateLogin(msg)
		case habitsListView:
			return m.updateHabitsList(msg)
		case addHabitView:
			return m.updateAddHabit(msg)
		case editHabitView:
			return m.updateEditHabit(msg)
		case dateSelectionView:
			return m.updateDateSelection(msg)
		case deleteConfirmView:
			return m.updateDeleteConfirm(msg)
		}

	case habitsLoadedMsg:
		m.habits = msg.habits

		// Sort habits: incomplete first, then completed
		incompleteHabits := []models.Habit{}
		completedHabits := []models.Habit{}

		for _, h := range m.habits {
			if h.IsCompletedToday() {
				completedHabits = append(completedHabits, h)
			} else {
				incompleteHabits = append(incompleteHabits, h)
			}
		}

		sortedHabits := append(incompleteHabits, completedHabits...)
		m.habits = sortedHabits

		items := make([]list.Item, len(sortedHabits))
		for i, h := range sortedHabits {
			items[i] = habitItem{habit: h}
		}
		m.list.SetItems(items)
		return m, nil

	case habitCompletedMsg:
		return m, m.loadHabits

	case successMsg:
		m.message = msg.message
		if m.messageTimer != nil {
			m.messageTimer.Stop()
		}
		m.messageTimer = time.AfterFunc(3*time.Second, func() {
			m.message = ""
		})
		return m, nil

	case errMsg:
		m.err = msg.err
		return m, nil
	}

	if m.currentView == habitsListView {
		m.list, cmd = m.list.Update(msg)
		return m, cmd
	} else if m.currentView == dateSelectionView {
		m.dateList, cmd = m.dateList.Update(msg)
		return m, cmd
	}

	return m, nil
}

func (m *model) statusBar() string {
	left := "HabitMCP"
	middle := ""
	right := ""

	if (m.currentView == habitsListView || m.currentView == dateSelectionView) && len(m.habits) > 0 {
		totalCompletions := 0
		activeStreaks := 0
		longestStreak := 0

		for _, h := range m.habits {
			if h.Stats != nil {
				totalCompletions += h.Stats.TotalCompletions
				if h.Stats.CurrentStreak > 0 {
					activeStreaks++
				}
				if h.Stats.LongestStreak > longestStreak {
					longestStreak = h.Stats.LongestStreak
				}
			}
		}

		middle = fmt.Sprintf("Total: %d  │  Active Streaks: %d  │  Best Streak: %d days", totalCompletions, activeStreaks, longestStreak)
	}

	if m.username != "" {
		right = "👤 " + m.username
	}

	leftStyle := lipgloss.NewStyle().
		Background(lipgloss.Color("#04B575")).
		Foreground(lipgloss.Color("#FAFAFA")).
		Bold(true)

	middleStyle := lipgloss.NewStyle().
		Background(lipgloss.Color("#7D56F4")).
		Foreground(lipgloss.Color("#FAFAFA")).
		Bold(true)

	rightStyle := lipgloss.NewStyle().
		Background(lipgloss.Color("#EC4899")).
		Foreground(lipgloss.Color("#FAFAFA")).
		Bold(true)

	leftSection := leftStyle.Render(" " + left + " ")
	middleSection := ""
	if middle != "" {
		availableWidth := m.width - lipgloss.Width(" "+left+" ") - lipgloss.Width(" "+right+" ")
		if availableWidth > lipgloss.Width(middle)+4 {
			padding := (availableWidth - lipgloss.Width(middle)) / 2
			middleSection = middleStyle.Render(strings.Repeat(" ", padding) + middle + strings.Repeat(" ", availableWidth-lipgloss.Width(middle)-padding))
		}
	}
	rightSection := rightStyle.Render(" " + right + " ")

	if middleSection == "" {
		gapWidth := m.width - lipgloss.Width(leftSection) - lipgloss.Width(rightSection)
		if gapWidth < 0 {
			gapWidth = 0
		}
		gapStyle := lipgloss.NewStyle().Background(lipgloss.Color("#000000"))
		gap := gapStyle.Render(strings.Repeat(" ", gapWidth))
		return leftSection + gap + rightSection
	}

	return leftSection + middleSection + rightSection
}

func (m *model) View() string {
	if !m.ready {
		return "Loading..."
	}

	var content string
	switch m.currentView {
	case loginView:
		content = m.viewLogin()
	case habitsListView:
		content = m.viewHabitsList()
	case addHabitView:
		content = m.viewAddHabit()
	case editHabitView:
		content = m.viewEditHabit()
	case dateSelectionView:
		content = m.viewDateSelection()
	case deleteConfirmView:
		content = m.viewDeleteConfirm()
	default:
		content = "Unknown view"
	}

	statusBar := m.statusBar()
	separator := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#444444")).
		Render(strings.Repeat("─", m.width))

	return content + "\n" + separator + "\n" + statusBar
}

func (m *model) updateLogin(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg.String() {
	case "enter":
		username := m.usernameInput.Value()
		password := m.passwordInput.Value()

		if username == "" || password == "" {
			m.err = fmt.Errorf("username and password required")
			return m, nil
		}

		if m.isRegistering {
			return m, m.register(username, password)
		}
		return m, m.login(username, password)

	case "tab", "shift+tab":
		if m.focusIndex == 0 {
			m.focusIndex = 1
			m.usernameInput.Blur()
			m.passwordInput.Focus()
		} else {
			m.focusIndex = 0
			m.passwordInput.Blur()
			m.usernameInput.Focus()
		}
		return m, nil

	case "ctrl+r":
		m.isRegistering = !m.isRegistering
		m.err = nil
		return m, nil
	}

	if m.focusIndex == 0 {
		m.usernameInput, cmd = m.usernameInput.Update(msg)
	} else {
		m.passwordInput, cmd = m.passwordInput.Update(msg)
	}
	return m, cmd
}

func (m *model) updateHabitsList(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter":
		if len(m.habits) > 0 {
			idx := m.list.Index()
			if idx < len(m.habits) {
				m.selectedHabit = &m.habits[idx]
				m.selectedDate = time.Now()
				m.dateOffset = 0
				m.currentView = dateSelectionView

				createdAt := m.selectedHabit.CreatedAt.Time
				daysAgo := int(time.Since(createdAt).Hours() / 24)

				items := make([]list.Item, 0)
				for i := 0; i <= daysAgo; i++ {
					date := time.Now().AddDate(0, 0, -i)
					dateStr := date.Format("2006-01-02")
					isCompleted := m.selectedHabit.IsCompletedOn(dateStr)

					items = append(items, dateItem{
						date:        date,
						dateStr:     dateStr,
						dayStr:      date.Format("Monday"),
						isCompleted: isCompleted,
						habit:       m.selectedHabit,
					})
				}

				m.dateList.SetItems(items)
				m.dateList.Title = fmt.Sprintf("Completion History: %s %s", m.selectedHabit.Icon, m.selectedHabit.Name)
			}
		}
		return m, nil

	case " ":
		if len(m.habits) > 0 {
			idx := m.list.Index()
			if idx < len(m.habits) {
				return m, m.toggleHabitDate(m.habits[idx].ID, time.Now())
			}
		}
		return m, nil

	case "a":
		m.currentView = addHabitView
		m.editingHabit = nil
		m.nameInput.SetValue("")
		m.descriptionInput.SetValue("")
		m.nameInput.Focus()
		m.addFocusIndex = 0
		return m, nil

	case "e":
		if len(m.habits) > 0 {
			idx := m.list.Index()
			if idx < len(m.habits) {
				m.editingHabit = &m.habits[idx]
				m.currentView = editHabitView
				m.nameInput.SetValue(m.editingHabit.Name)
				if m.editingHabit.Description != nil {
					m.descriptionInput.SetValue(*m.editingHabit.Description)
				} else {
					m.descriptionInput.SetValue("")
				}
				m.nameInput.Focus()
				m.addFocusIndex = 0
			}
		}
		return m, nil

	case "d":
		if len(m.habits) > 0 {
			idx := m.list.Index()
			if idx < len(m.habits) {
				m.habitToDelete = &m.habits[idx]
				m.currentView = deleteConfirmView
			}
		}
		return m, nil

	case "r":
		return m, m.loadHabits

	case "l":
		return m, m.logout()
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m *model) updateAddHabit(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter":
		if m.addFocusIndex == 1 {
			name := m.nameInput.Value()
			if name == "" {
				m.err = fmt.Errorf("habit name required")
				return m, nil
			}

			var description *string
			if m.descriptionInput.Value() != "" {
				desc := m.descriptionInput.Value()
				description = &desc
			}

			habit := &models.HabitCreate{
				Name:        name,
				Description: description,
			}

			return m, m.createHabit(habit)
		}

		m.addFocusIndex++
		m.updateAddHabitFocus()
		return m, nil

	case "tab":
		m.addFocusIndex = (m.addFocusIndex + 1) % 2
		m.updateAddHabitFocus()
		return m, nil

	case "shift+tab":
		m.addFocusIndex--
		if m.addFocusIndex < 0 {
			m.addFocusIndex = 1
		}
		m.updateAddHabitFocus()
		return m, nil
	}

	var cmd tea.Cmd
	switch m.addFocusIndex {
	case 0:
		m.nameInput, cmd = m.nameInput.Update(msg)
	case 1:
		m.descriptionInput, cmd = m.descriptionInput.Update(msg)
	}
	return m, cmd
}

func (m *model) updateAddHabitFocus() {
	m.nameInput.Blur()
	m.descriptionInput.Blur()

	switch m.addFocusIndex {
	case 0:
		m.nameInput.Focus()
	case 1:
		m.descriptionInput.Focus()
	}
}

func (m *model) viewLogin() string {
	title := "Login to HabitMCP"
	if m.isRegistering {
		title = "Register for HabitMCP"
	}

	s := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#7D56F4")).
		Render(title) + "\n\n"

	s += m.usernameInput.View() + "\n"
	s += m.passwordInput.View() + "\n\n"

	if m.isRegistering {
		s += lipgloss.NewStyle().Faint(true).Render("Press Enter to register · Ctrl+R to switch to login · Ctrl+C to quit")
	} else {
		s += lipgloss.NewStyle().Faint(true).Render("Press Enter to login · Ctrl+R to switch to register · Ctrl+C to quit")
	}

	if m.err != nil {
		s += "\n\n" + lipgloss.NewStyle().Foreground(lipgloss.Color("#FF0000")).Render("Error: "+m.err.Error())
	}

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, s)
}

func (m *model) viewHabitsList() string {
	totalHabits := len(m.habits)
	completedToday := 0

	today := time.Now().Format("2006-01-02")
	for _, h := range m.habits {
		if h.IsCompletedOn(today) {
			completedToday++
		}
	}

	completionRate := 0.0
	if totalHabits > 0 {
		completionRate = float64(completedToday) / float64(totalHabits)
	}

	progressWidth := m.width - 8
	if progressWidth < 20 {
		progressWidth = 20
	}
	m.progress.Width = progressWidth

	progressBar := m.progress.ViewAs(completionRate)

	progressLabelStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#888888"))

	progressValueStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FFFFFF")).
		Bold(true).
		Margin(0, 1, 0, 0)

	progressSection := progressLabelStyle.Render("Today's Progress:") +
		progressValueStyle.Render(fmt.Sprintf("%d/%d", completedToday, totalHabits)) + "\n" +
		progressBar

	helpStyle := lipgloss.NewStyle().Faint(true).Margin(1, 0)
	helpText := "a: add habit · e: edit habit · d: delete habit · space: quick toggle today\n" +
		"enter: select date · r: refresh · l: logout · q: quit"
	help := helpStyle.Render(helpText)

	messageStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#00FF00")).
		Bold(true).
		Margin(1, 0)

	listWithMargin := lipgloss.NewStyle().Margin(1, 0, 0, 0).Render(m.list.View())

	s := progressSection + "\n" + listWithMargin + help

	if m.message != "" {
		s += "\n" + messageStyle.Render(m.message)
	}

	if m.err != nil {
		errStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#FF0000")).Margin(1, 0)
		s += "\n" + errStyle.Render("Error: "+m.err.Error())
	}

	return s
}

func (m *model) viewAddHabit() string {
	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#7D56F4")).
		Render("Add New Habit") + "\n\n"

	s := title
	s += m.nameInput.View() + "\n"
	s += m.descriptionInput.View() + "\n\n"

	helpStyle := lipgloss.NewStyle().Faint(true)
	s += helpStyle.Render("Tab: next field · Enter: create · Esc: cancel")
	s += "\n" + lipgloss.NewStyle().Faint(true).Render("(Emoji icon will be auto-generated)")

	if m.err != nil {
		s += "\n\n" + lipgloss.NewStyle().Foreground(lipgloss.Color("#FF0000")).Render("Error: "+m.err.Error())
	}

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, s)
}

func (m *model) login(username, password string) tea.Cmd {
	return func() tea.Msg {
		_, err := m.apiClient.Login(username, password)
		if err != nil {
			return errMsg{err}
		}

		m.config.CurrentUsername = &username
		if err := m.config.Save(); err != nil {
			return errMsg{err}
		}

		m.username = username
		m.currentView = habitsListView
		return m.loadHabits()
	}
}

func (m *model) register(username, password string) tea.Cmd {
	return func() tea.Msg {
		_, err := m.apiClient.Register(username, password)
		if err != nil {
			return errMsg{err}
		}

		return successMsg{message: "Registration successful! Please login."}
	}
}

func (m *model) loadHabits() tea.Msg {
	habits, err := m.apiClient.GetHabits()
	if err != nil {
		return errMsg{err}
	}

	return habitsLoadedMsg{habits: habits}
}

func (m *model) toggleHabitDate(habitID int, date time.Time) tea.Cmd {
	return func() tea.Msg {
		dateStr := date.Format("2006-01-02")

		var habit *models.Habit
		for _, h := range m.habits {
			if h.ID == habitID {
				habit = &h
				break
			}
		}

		if habit == nil {
			return errMsg{fmt.Errorf("habit not found")}
		}

		var err error
		if habit.IsCompletedOn(dateStr) {
			err = m.apiClient.UncompleteHabit(habitID, dateStr)
		} else {
			err = m.apiClient.CompleteHabit(habitID, dateStr)
		}

		if err != nil {
			return errMsg{err}
		}

		return habitCompletedMsg{habitID: habitID}
	}
}

func (m *model) createHabit(habit *models.HabitCreate) tea.Cmd {
	return func() tea.Msg {
		_, err := m.apiClient.CreateHabit(habit)
		if err != nil {
			return errMsg{err}
		}

		m.currentView = habitsListView
		m.nameInput.SetValue("")
		m.descriptionInput.SetValue("")

		habits, err := m.apiClient.GetHabits()
		if err != nil {
			return errMsg{err}
		}

		return habitsLoadedMsg{habits: habits}
	}
}

func (m *model) updateEditHabit(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter":
		if m.addFocusIndex == 1 {
			name := m.nameInput.Value()
			if name == "" {
				m.err = fmt.Errorf("habit name required")
				return m, nil
			}

			var description *string
			if m.descriptionInput.Value() != "" {
				desc := m.descriptionInput.Value()
				description = &desc
			}

			habitUpdate := &models.HabitUpdate{
				Name:        &name,
				Description: description,
			}

			return m, m.updateHabit(m.editingHabit.ID, habitUpdate)
		}

		m.addFocusIndex++
		m.updateAddHabitFocus()
		return m, nil

	case "tab":
		m.addFocusIndex = (m.addFocusIndex + 1) % 2
		m.updateAddHabitFocus()
		return m, nil

	case "shift+tab":
		m.addFocusIndex--
		if m.addFocusIndex < 0 {
			m.addFocusIndex = 1
		}
		m.updateAddHabitFocus()
		return m, nil
	}

	var cmd tea.Cmd
	switch m.addFocusIndex {
	case 0:
		m.nameInput, cmd = m.nameInput.Update(msg)
	case 1:
		m.descriptionInput, cmd = m.descriptionInput.Update(msg)
	}
	return m, cmd
}

func (m *model) viewEditHabit() string {
	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#7D56F4")).
		Render("Edit Habit") + "\n\n"

	s := title
	s += m.nameInput.View() + "\n"
	s += m.descriptionInput.View() + "\n\n"

	helpStyle := lipgloss.NewStyle().Faint(true)
	s += helpStyle.Render("Tab: next field · Enter: save · Esc: cancel")

	if m.err != nil {
		s += "\n\n" + lipgloss.NewStyle().Foreground(lipgloss.Color("#FF0000")).Render("Error: "+m.err.Error())
	}

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, s)
}

func (m *model) updateHabit(habitID int, habitUpdate *models.HabitUpdate) tea.Cmd {
	return func() tea.Msg {
		_, err := m.apiClient.UpdateHabit(habitID, habitUpdate)
		if err != nil {
			return errMsg{err}
		}

		m.currentView = habitsListView
		m.editingHabit = nil
		m.nameInput.SetValue("")
		m.descriptionInput.SetValue("")

		habits, err := m.apiClient.GetHabits()
		if err != nil {
			return errMsg{err}
		}

		return habitsLoadedMsg{habits: habits}
	}
}

func (m *model) updateDateSelection(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.selectedHabit == nil {
		return m, nil
	}

	switch msg.String() {
	case "enter", " ":
		idx := m.dateList.Index()
		if idx >= 0 && idx < len(m.dateList.Items()) {
			item := m.dateList.Items()[idx].(dateItem)

			dateStr := item.date.Format("2006-01-02")

			var err error
			if item.isCompleted {
				err = m.apiClient.UncompleteHabit(m.selectedHabit.ID, dateStr)
			} else {
				err = m.apiClient.CompleteHabit(m.selectedHabit.ID, dateStr)
			}

			if err != nil {
				m.err = err
				return m, nil
			}

			habits, err := m.apiClient.GetHabits()
			if err != nil {
				m.err = err
				return m, nil
			}

			m.habits = habits

			for _, h := range habits {
				if h.ID == m.selectedHabit.ID {
					m.selectedHabit = &h
					break
				}
			}

			createdAt := m.selectedHabit.CreatedAt.Time
			daysAgo := int(time.Since(createdAt).Hours() / 24)

			items := make([]list.Item, 0)
			for i := 0; i <= daysAgo; i++ {
				date := time.Now().AddDate(0, 0, -i)
				dateStr := date.Format("2006-01-02")
				isCompleted := m.selectedHabit.IsCompletedOn(dateStr)

				items = append(items, dateItem{
					date:        date,
					dateStr:     dateStr,
					dayStr:      date.Format("Monday"),
					isCompleted: isCompleted,
					habit:       m.selectedHabit,
				})
			}

			m.dateList.SetItems(items)

			return m, nil
		}
		return m, nil
	}

	var cmd tea.Cmd
	m.dateList, cmd = m.dateList.Update(msg)
	return m, cmd
}

func (m *model) logout() tea.Cmd {
	return func() tea.Msg {
		username := m.authManager.GetCurrentUsername()
		if err := m.authManager.DeleteToken(username); err != nil {
			return errMsg{err}
		}

		m.config.CurrentUsername = nil
		if err := m.config.Save(); err != nil {
			return errMsg{err}
		}

		m.authManager.Clear()
		m.habits = nil
		m.username = ""
		m.usernameInput.SetValue("")
		m.passwordInput.SetValue("")
		m.currentView = loginView
		m.err = nil

		return successMsg{message: "Logged out successfully"}
	}
}

func (m *model) viewDateSelection() string {
	if m.selectedHabit == nil {
		return "No habit selected"
	}

	createdAt := m.selectedHabit.CreatedAt.Time
	daysAgo := int(time.Since(createdAt).Hours() / 24)
	totalDays := daysAgo + 1
	completedDays := 0

	for i := 0; i <= daysAgo; i++ {
		date := time.Now().AddDate(0, 0, -i)
		dateStr := date.Format("2006-01-02")
		if m.selectedHabit.IsCompletedOn(dateStr) {
			completedDays++
		}
	}

	completionRate := 0.0
	if totalDays > 0 {
		completionRate = float64(completedDays) / float64(totalDays) * 100
	}

	statsStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#888888")).
		Margin(1, 2)

	statsText := fmt.Sprintf("Total: %d/%d days (%.1f%%) · Created: %s",
		completedDays, totalDays, completionRate, createdAt.Format("2006-01-02"))
	stats := statsStyle.Render(statsText)

	helpStyle := lipgloss.NewStyle().Faint(true).Margin(1, 0)
	help := helpStyle.Render("↑/↓ or j/k: navigate · space/enter: toggle · q/esc: back")

	return stats + "\n" + m.dateList.View() + "\n" + help
}

func (m *model) updateDeleteConfirm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "y", "Y":
		if m.habitToDelete != nil {
			return m, m.deleteHabit(m.habitToDelete.ID)
		}
		return m, nil
	case "n", "N", "q":
		m.currentView = habitsListView
		m.habitToDelete = nil
		return m, nil
	}
	return m, nil
}

func (m *model) viewDeleteConfirm() string {
	if m.habitToDelete == nil {
		return "No habit selected"
	}

	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#EC4899")).
		Render("⚠️  Delete Habit?") + "\n\n"

	habitInfo := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FAFAFA")).
		Bold(true).
		Render(fmt.Sprintf("%s %s", m.habitToDelete.Icon, m.habitToDelete.Name))

	warning := "\n\n" + lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FF6B6B")).
		Render("This action cannot be undone. All completion history will be lost.")

	prompt := "\n\n" + lipgloss.NewStyle().
		Faint(true).
		Render("Press Y to confirm · N/Q/Esc to cancel")

	content := title + habitInfo + warning + prompt

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, content)
}

func (m *model) deleteHabit(habitID int) tea.Cmd {
	return func() tea.Msg {
		err := m.apiClient.DeleteHabit(habitID)
		if err != nil {
			return errMsg{err}
		}

		m.currentView = habitsListView
		m.habitToDelete = nil

		habits, err := m.apiClient.GetHabits()
		if err != nil {
			return errMsg{err}
		}

		return habitsLoadedMsg{habits: habits}
	}
}
