package app

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"thibmaek/metaset/internal/ai"
	"thibmaek/metaset/internal/audio"
	"thibmaek/metaset/internal/config"
	"thibmaek/metaset/internal/domain"
	"thibmaek/metaset/internal/tagger"
)

// UI styles (reusable across panes)
var (
	styleHeader = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("212"))

	styleMuted = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241"))

	styleSelectedRow = lipgloss.NewStyle().
				Foreground(lipgloss.Color("229")).
				Background(lipgloss.Color("57")).
				Bold(true)

	styleRowDim = lipgloss.NewStyle().
			Foreground(lipgloss.Color("245"))

	styleRowComplete      = lipgloss.NewStyle().Strikethrough(true).Foreground(lipgloss.Color("79"))
	styleSelectedComplete = lipgloss.NewStyle().
				Strikethrough(true).
				Foreground(lipgloss.Color("79")).
				Background(lipgloss.Color("57")).
				Bold(true)

	styleStatusSuccess = lipgloss.NewStyle().
				Foreground(lipgloss.Color("79"))
	styleStatusError = lipgloss.NewStyle().
				Foreground(lipgloss.Color("196"))
	styleStatusInfo    = lipgloss.NewStyle().Foreground(lipgloss.Color("39"))
	styleStatusNeutral = lipgloss.NewStyle().
				Foreground(lipgloss.Color("245"))
)

type aiFileDoneMsg struct {
	Index int
	Meta  domain.Metadata
	Err   error
}

type saveDoneMsg struct {
	Index int
	Err   error
}

type webLookupDoneMsg struct {
	Index      int
	Suggestion string
	Year       string
	Err        error
}

// Scan-phase messages (startup loading screen).
type scanStartedMsg struct {
	Ch chan tea.Msg
}

type scanProgressMsg struct {
	Current  int
	Total    int
	FileName string
}

type scanDoneMsg struct {
	Files []domain.FileItem
}

type scanErrorMsg struct {
	Err error
}

type Model struct {
	cfg     config.Config
	ai      *ai.Client
	files   []domain.FileItem
	scanDir string

	// Scan phase (startup): when true, View shows loading screen until scanCh receives scanDoneMsg/scanErrorMsg.
	scanning     bool
	scanCh       chan tea.Msg
	scanCurrent  int
	scanTotal    int
	scanFileName string
	scanErr      error

	cursor int
	width  int
	height int

	spin spinner.Model

	input     textinput.Model
	editField string

	genrePicker bool
	genreCursor int
	genreFilter string

	aiLoading map[int]bool
	aiLoaded  map[int]bool
	aiSkipped map[int]bool
	dirty     map[int]bool

	webLookupLoading map[int]bool

	saveStatus map[int]string
}

func NewModel(cfg config.Config, scanDir string) (Model, error) {
	sp := spinner.New()
	sp.Spinner = spinner.Dot

	ti := textinput.New()
	ti.Placeholder = "type value..."
	ti.CharLimit = 200
	ti.Width = 50

	m := Model{
		cfg:              cfg,
		ai:               ai.New(cfg.OpenAIBaseURL, cfg.OpenAIAPIKey, cfg.Model),
		files:            nil,
		scanDir:          scanDir,
		scanning:         true,
		spin:             sp,
		input:            ti,
		aiLoading:        make(map[int]bool),
		aiLoaded:         make(map[int]bool),
		aiSkipped:        make(map[int]bool),
		dirty:            make(map[int]bool),
		webLookupLoading: make(map[int]bool),
		saveStatus:       make(map[int]string),
	}

	return m, nil
}

func (m Model) Init() tea.Cmd {
	if m.scanning {
		return tea.Batch(m.spin.Tick, startScanCmd(m.scanDir))
	}
	if len(m.files) == 0 {
		return nil
	}
	return m.startAIIfNeededCmd(m.cursor)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var spinCmd tea.Cmd
	if m.scanning || m.hasLoadingAI() || m.hasLoadingWebLookup() || m.hasSavingFile() {
		m.spin, spinCmd = m.spin.Update(msg)
	}

	switch v := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = v.Width
		m.height = v.Height
		return m, spinCmd
	case scanStartedMsg:
		m.scanCh = v.Ch
		return m, waitForScanCmd(m.scanCh)
	case scanProgressMsg:
		m.scanCurrent = v.Current
		m.scanTotal = v.Total
		m.scanFileName = v.FileName
		return m, waitForScanCmd(m.scanCh)
	case scanDoneMsg:
		m.scanning = false
		m.scanCh = nil
		m.files = v.Files
		m.aiLoading = make(map[int]bool, len(m.files))
		m.aiLoaded = make(map[int]bool, len(m.files))
		m.aiSkipped = make(map[int]bool, len(m.files))
		m.dirty = make(map[int]bool, len(m.files))
		m.webLookupLoading = make(map[int]bool, len(m.files))
		m.saveStatus = make(map[int]string, len(m.files))
		if len(m.files) == 0 {
			return m, spinCmd
		}
		return m, tea.Batch(spinCmd, m.startAIIfNeededCmd(m.cursor))
	case scanErrorMsg:
		m.scanning = false
		m.scanCh = nil
		m.scanErr = v.Err
		return m, spinCmd
	case aiFileDoneMsg:
		if v.Index >= 0 && v.Index < len(m.files) {
			m.aiLoading[v.Index] = false
			m.aiLoaded[v.Index] = true
			if v.Err != nil {
				m.files[v.Index].AIError = v.Err.Error()
			} else {
				// Do not overwrite manual edits done while inference was in flight.
				if !m.dirty[v.Index] {
					m.files[v.Index].Meta = v.Meta
				}
				m.files[v.Index].Suggested = true
				m.files[v.Index].AIError = ""
			}
		}
		return m, spinCmd
	case saveDoneMsg:
		if v.Index >= 0 && v.Index < len(m.files) {
			if v.Err != nil {
				m.saveStatus[v.Index] = fmt.Sprintf("Save failed: %v", v.Err)
			} else {
				m.saveStatus[v.Index] = "Saved."
				m.dirty[v.Index] = false
			}
		}
		return m, spinCmd
	case webLookupDoneMsg:
		if v.Index >= 0 && v.Index < len(m.files) {
			m.webLookupLoading[v.Index] = false
			m.files[v.Index].WebLookupTried = true
			if v.Err != nil {
				m.files[v.Index].WebLookupError = v.Err.Error()
				m.files[v.Index].WebSuggestion = ""
				m.files[v.Index].WebSuggestionYear = ""
			} else {
				m.files[v.Index].WebSuggestion = v.Suggestion
				m.files[v.Index].WebSuggestionYear = v.Year
				m.files[v.Index].WebLookupError = ""
			}
		}
		return m, spinCmd
	}

	if len(m.files) == 0 && !m.scanning {
		if _, ok := msg.(tea.KeyMsg); ok {
			return m, tea.Quit
		}
		return m, spinCmd
	}

	if m.editField != "" {
		return m.updateTextEdit(msg, spinCmd)
	}

	if m.genrePicker {
		return m.updateGenrePicker(msg, spinCmd)
	}

	if mouse, ok := msg.(tea.MouseMsg); ok {
		if (mouse.Action == tea.MouseActionPress || mouse.Action == tea.MouseActionRelease) && mouse.Button == tea.MouseButtonLeft {
			if idx := m.fileIndexAtMouse(mouse.X, mouse.Y); idx >= 0 && idx < len(m.files) {
				if idx != m.cursor {
					m.cursor = idx
					return m, tea.Batch(spinCmd, m.startAIIfNeededCmd(m.cursor))
				}
				return m, spinCmd
			}
		}
	}

	if k, ok := msg.(tea.KeyMsg); ok {
		switch k.String() {
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
				return m, tea.Batch(spinCmd, m.startAIIfNeededCmd(m.cursor))
			}
		case "down", "j":
			if m.cursor < len(m.files)-1 {
				m.cursor++
				return m, tea.Batch(spinCmd, m.startAIIfNeededCmd(m.cursor))
			}
		case "a":
			m.startEdit("artist", m.files[m.cursor].Meta.Artist)
			return m, spinCmd
		case "t":
			m.startEdit("title", m.files[m.cursor].Meta.Title)
			return m, spinCmd
		case "y":
			m.startEdit("year", domain.NormalizeYear(m.files[m.cursor].Meta.Year))
			return m, spinCmd
		case "g":
			m.genreFilter = ""
			filtered := m.filteredGenres()
			m.genreCursor = m.genreIndexInList(m.files[m.cursor].Meta.Genre, filtered)
			if m.genreCursor < 0 {
				m.genreCursor = 0
			}
			m.genrePicker = true
			return m, spinCmd
		case "s":
			var saveCmds []tea.Cmd
			for i := range m.files {
				if !m.dirty[i] {
					continue
				}
				f := m.files[i]
				m.saveStatus[i] = "Saving..."
				saveCmds = append(saveCmds, m.saveFileCmd(i, f.Path, f.Meta))
			}
			if len(saveCmds) == 0 {
				return m, spinCmd
			}
			return m, tea.Batch(append([]tea.Cmd{spinCmd, m.spin.Tick}, saveCmds...)...)
		case "i":
			i := m.cursor
			if i >= 0 && i < len(m.files) && !m.aiLoading[i] {
				m.aiSkipped[i] = false
				m.aiLoaded[i] = false
				m.files[i].AIError = ""
				return m, tea.Batch(spinCmd, m.startAIManualCmd(i))
			}
			return m, spinCmd
		case "w":
			i := m.cursor
			if i >= 0 && i < len(m.files) && !m.webLookupLoading[i] {
				m.webLookupLoading[i] = true
				return m, tea.Batch(spinCmd, m.webLookupCmd(i, m.files[i].Name))
			}
			return m, spinCmd
		case "W":
			i := m.cursor
			if i >= 0 && i < len(m.files) && strings.TrimSpace(m.files[i].WebSuggestion) != "" {
				m.files[i].Meta.Title = strings.TrimSpace(m.files[i].WebSuggestion)
				if y := strings.TrimSpace(m.files[i].WebSuggestionYear); y != "" {
					m.files[i].Meta.Year = domain.NormalizeYear(y)
				}
				m.dirty[i] = true
				m.saveStatus[i] = ""
			}
			return m, spinCmd
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}

	return m, spinCmd
}

func (m Model) updateTextEdit(msg tea.Msg, spinCmd tea.Cmd) (tea.Model, tea.Cmd) {
	var inputCmd tea.Cmd
	m.input, inputCmd = m.input.Update(msg)

	if k, ok := msg.(tea.KeyMsg); ok {
		switch k.String() {
		case "enter":
			idx := m.cursor
			val := strings.TrimSpace(m.input.Value())
			switch m.editField {
			case "artist":
				m.files[idx].Meta.Artist = val
			case "title":
				m.files[idx].Meta.Title = val
			case "year":
				m.files[idx].Meta.Year = domain.NormalizeYear(val)
			}
			m.dirty[idx] = true
			m.saveStatus[idx] = ""
			m.editField = ""
			m.input.CharLimit = 200
			m.input.Blur()
			return m, tea.Batch(spinCmd, inputCmd)
		case "esc":
			m.editField = ""
			m.input.CharLimit = 200
			m.input.Blur()
			return m, tea.Batch(spinCmd, inputCmd)
		}
	}

	return m, tea.Batch(spinCmd, inputCmd)
}

func (m Model) updateGenrePicker(msg tea.Msg, spinCmd tea.Cmd) (tea.Model, tea.Cmd) {
	filtered := m.filteredGenres()
	maxCur := len(filtered) - 1
	if maxCur < 0 {
		maxCur = 0
	}

	if k, ok := msg.(tea.KeyMsg); ok {
		switch k.String() {
		case "up", "k":
			if m.genreCursor > 0 {
				m.genreCursor--
			}
		case "down", "j":
			if m.genreCursor < maxCur {
				m.genreCursor++
			}
		case "enter":
			idx := m.cursor
			if len(filtered) > 0 {
				m.files[idx].Meta.Genre = filtered[m.genreCursor]
				m.dirty[idx] = true
				m.saveStatus[idx] = ""
			}
			m.genrePicker = false
			m.genreFilter = ""
		case "esc":
			m.genrePicker = false
			m.genreFilter = ""
		case "backspace":
			runes := []rune(m.genreFilter)
			if len(runes) > 0 {
				m.genreFilter = string(runes[:len(runes)-1])
				filtered = m.filteredGenres()
				maxCur = len(filtered) - 1
				if maxCur < 0 {
					maxCur = 0
				}
				// Keep current selection if still in list, else clamp
				if m.genreCursor > maxCur {
					m.genreCursor = maxCur
				}
			}
		case "q", "ctrl+c":
			return m, tea.Quit
		default:
			// Typing: append rune to filter
			if len(k.Runes) == 1 {
				r := k.Runes[0]
				if r >= 32 && r != 127 {
					prevVal := ""
					if len(filtered) > 0 && m.genreCursor < len(filtered) {
						prevVal = filtered[m.genreCursor]
					}
					m.genreFilter += string(k.Runes)
					filtered = m.filteredGenres()
					maxCur = len(filtered) - 1
					if maxCur < 0 {
						maxCur = 0
					}
					m.genreCursor = m.genreIndexInList(prevVal, filtered)
					if m.genreCursor < 0 {
						m.genreCursor = 0
					}
					if m.genreCursor > maxCur {
						m.genreCursor = maxCur
					}
				}
			}
		}
	}
	return m, spinCmd
}

const noFilesASCII = `
  ___
 /   \
  \_/
   ?
`

func (m Model) View() string {
	if m.scanning {
		return m.scanLoadingView()
	}
	if m.scanErr != nil {
		block := styleHeader.Render("Scan failed") + "\n\n" +
			styleStatusError.Render(m.scanErr.Error()) + "\n\n" +
			styleMuted.Render("(press any key to exit)")
		w, h := m.width, m.height
		if w <= 0 {
			w = 40
		}
		if h <= 0 {
			h = 24
		}
		return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, block)
	}
	if len(m.files) == 0 {
		block := strings.TrimPrefix(noFilesASCII, "\n") + "\n\nNo audio files found in current dir\n\n(press any key to exit)"
		w := m.width
		h := m.height
		if w <= 0 {
			w = 40
		}
		if h <= 0 {
			h = 24
		}
		return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, block)
	}

	left := m.leftPaneLines()
	right := m.rightPaneLines()
	return joinPanes(left, right, m.paneWidth())
}

func (m Model) scanLoadingView() string {
	lines := []string{
		styleHeader.Render("Scanning directory"),
		"",
		m.spin.View() + " " + styleMuted.Render(m.scanDir),
		"",
	}
	if m.scanTotal > 0 {
		lines = append(lines,
			styleStatusInfo.Render(fmt.Sprintf("Reading file %d of %d", m.scanCurrent, m.scanTotal)),
			"",
			truncate(m.scanFileName, 60),
			"",
			styleMuted.Render(fmt.Sprintf("Total matching files: %d", m.scanTotal)),
		)
	} else {
		lines = append(lines, styleMuted.Render("Counting matching files..."))
	}
	block := strings.Join(lines, "\n")
	w, h := m.width, m.height
	if w <= 0 {
		w = 50
	}
	if h <= 0 {
		h = 24
	}
	return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, block)
}

func (m Model) leftPaneLines() []string {
	width := m.paneWidth()
	usable := width - 4
	if usable < 10 {
		usable = 10
	}

	lines := []string{
		styleHeader.Render(fmt.Sprintf("Files (%d)", len(m.files))),
		styleMuted.Render(fmt.Sprintf("Dir: %s", truncate(m.scanDir, usable))),
		"",
	}

	start, end := m.visibleRange()
	for i := start; i < end; i++ {
		f := m.files[i]
		cur := " "
		if i == m.cursor {
			cur = ">"
		}

		aiMark := " "
		if m.aiLoading[i] {
			aiMark = "⏳"
		} else if f.AIError != "" {
			aiMark = "⚠️"
		} else if m.aiLoaded[i] {
			aiMark = "✨"
		}

		editMark := " "
		if m.saveStatus[i] == "Saving..." {
			editMark = m.spin.View()
		} else if m.dirty[i] {
			editMark = "✏️"
		}

		complete := hasAllPrimaryTags(f.Meta) && !m.dirty[i] && m.saveStatus[i] != "Saving..."
		completeMark := " "
		if complete {
			completeMark = "✓"
		}

		row := fmt.Sprintf("%s%s%s%s %s", cur, aiMark, editMark, completeMark, f.Name)
		row = truncate(row, usable)
		if i == m.cursor {
			if complete {
				lines = append(lines, styleSelectedComplete.Render(row))
			} else {
				lines = append(lines, styleSelectedRow.Render(row))
			}
		} else {
			if complete {
				lines = append(lines, styleRowComplete.Render(row))
			} else {
				lines = append(lines, styleRowDim.Render(row))
			}
		}
	}

	lines = append(lines, "")
	lines = append(lines, styleMuted.Render("Legend: ✓ complete, ⏳ loading, ✨ suggested, ⚠️ AI error, ✏️ edited"))
	return lines
}

func (m Model) rightPaneLines() []string {
	f := m.files[m.cursor]
	idx := m.cursor
	ext := strings.ToLower(filepath.Ext(f.Name))

	aiText := m.aiStatusFor(idx)
	var aiStyled string
	switch {
	case m.aiLoading[idx]:
		aiStyled = styleStatusInfo.Render(aiText)
	case f.AIError != "":
		aiStyled = styleStatusError.Render(aiText)
	case m.aiLoaded[idx]:
		aiStyled = styleStatusSuccess.Render(aiText)
	default:
		aiStyled = styleStatusNeutral.Render(aiText)
	}

	saveText := fallbackValue(m.saveStatus[idx])
	var saveStyled string
	switch {
	case saveText == "Saving...":
		saveStyled = styleStatusInfo.Render(saveText)
	case saveText == "Saved.":
		saveStyled = styleStatusSuccess.Render(saveText)
	case strings.HasPrefix(saveText, "Save failed"):
		saveStyled = styleStatusError.Render(saveText)
	default:
		saveStyled = styleStatusNeutral.Render(saveText)
	}

	albumArtStatus := "—"
	if f.HasAlbumArt {
		albumArtStatus = "✓"
	}
	lines := []string{
		styleHeader.Render("Preview"),
		"",
		fmt.Sprintf("Filename: %s", f.Name),
		fmt.Sprintf("Format  : %s", ext),
		"",
		fmt.Sprintf("Artist: %s", fallbackValue(f.Meta.Artist)),
		fmt.Sprintf("Title : %s", fallbackValue(f.Meta.Title)),
		fmt.Sprintf("Genre : %s", fallbackValue(f.Meta.Genre)),
		fmt.Sprintf("Year  : %s", fallbackValue(f.Meta.Year)),
		fmt.Sprintf("Album art: %s", albumArtStatus),
		"",
		fmt.Sprintf("AI status  : %s", aiStyled),
		fmt.Sprintf("Save status: %s", saveStyled),
	}

	if m.webLookupLoading[idx] {
		lines = append(lines, "", styleStatusInfo.Render("Web: "+m.spin.View()+" looking up..."))
	} else if f.WebLookupTried {
		if f.WebLookupError != "" {
			lines = append(lines, "", styleStatusError.Render("Web lookup error: "+f.WebLookupError))
		} else if strings.TrimSpace(f.WebSuggestion) != "" {
			lines = append(lines, "", styleStatusSuccess.Render("Found on the web: "+f.WebSuggestion))
			if y := strings.TrimSpace(f.WebSuggestionYear); y != "" {
				lines = append(lines, styleMuted.Render("Year (from web): "+y))
			}
		}
	}

	if m.editField != "" {
		lines = append(lines, "")
		lines = append(lines, fmt.Sprintf("Edit %s: %s", m.editField, m.input.View()))
		lines = append(lines, styleMuted.Render("Enter save edit, Esc cancel"))
	} else if m.genrePicker {
		lines = append(lines, "")
		lines = append(lines, "Genre picker:")
		filterPrompt := "Filter: "
		if m.genreFilter != "" {
			filterPrompt += m.genreFilter + "▌"
		} else {
			filterPrompt += "▌"
		}
		lines = append(lines, filterPrompt)
		filtered := m.filteredGenres()
		if len(filtered) == 0 {
			lines = append(lines, styleMuted.Render("  (no matches)"))
		} else {
			const genreListMaxVisible = 12
			start, end := m.genreListVisibleRange(len(filtered), genreListMaxVisible)
			if start > 0 {
				lines = append(lines, styleMuted.Render("  ↑ ..."))
			}
			for i := start; i < end; i++ {
				g := filtered[i]
				cur := " "
				if i == m.genreCursor {
					cur = ">"
				}
				lines = append(lines, fmt.Sprintf("%s %s", cur, g))
			}
			if end < len(filtered) {
				lines = append(lines, styleMuted.Render("  ↓ ..."))
			}
		}
		lines = append(lines, styleMuted.Render("Enter pick, Esc cancel"))
	}

	lines = append(lines, "")
	lines = append(lines, styleHeader.Render("Keys:"))
	lines = append(lines, styleMuted.Render("Up/Down navigate files"))
	lines = append(lines, styleMuted.Render("a artist, t title, g genre, y year"))
	lines = append(lines, styleMuted.Render("i infer AI (or re-infer)"))
	lines = append(lines, styleMuted.Render("w lookup web, W accept web suggestion"))
	lines = append(lines, styleMuted.Render("s save all edited files, q quit"))

	return lines
}

func (m Model) paneWidth() int {
	if m.width <= 0 {
		return 40
	}
	w := (m.width - 3) / 2
	if w < 25 {
		return 25
	}
	return w
}

func (m Model) visibleRange() (int, int) {
	maxRows := 18
	if m.height > 0 {
		usedByChrome := 6
		if m.height-usedByChrome > 6 {
			maxRows = m.height - usedByChrome
		}
	}

	start := m.cursor - (maxRows / 2)
	if start < 0 {
		start = 0
	}
	end := start + maxRows
	if end > len(m.files) {
		end = len(m.files)
		start = end - maxRows
		if start < 0 {
			start = 0
		}
	}
	return start, end
}

func (m Model) fileIndexAtMouse(x, y int) int {
	if x < 0 || y < 0 || x >= m.paneWidth() {
		return -1
	}

	start, end := m.visibleRange()
	const fileRowsStartY = 3 // header + dir + spacer
	row := y - fileRowsStartY
	if row < 0 {
		return -1
	}
	idx := start + row
	if idx < start || idx >= end {
		return -1
	}
	return idx
}

func (m Model) hasLoadingAI() bool {
	for _, loading := range m.aiLoading {
		if loading {
			return true
		}
	}
	return false
}

func (m Model) hasLoadingWebLookup() bool {
	for _, loading := range m.webLookupLoading {
		if loading {
			return true
		}
	}
	return false
}

func (m Model) hasSavingFile() bool {
	for _, status := range m.saveStatus {
		if status == "Saving..." {
			return true
		}
	}
	return false
}

func (m Model) aiStatusFor(idx int) string {
	if m.aiLoading[idx] {
		return m.spin.View() + " loading suggestion"
	}
	if m.aiSkipped[idx] {
		return "skipped (existing artist/title tags)"
	}
	if m.files[idx].AIError != "" {
		return "error: " + m.files[idx].AIError
	}
	if m.aiLoaded[idx] {
		return "suggested"
	}
	return "not requested"
}

func (m Model) startAIIfNeededCmd(idx int) tea.Cmd {
	if idx < 0 || idx >= len(m.files) {
		return nil
	}
	if m.aiLoading[idx] || m.aiLoaded[idx] || m.aiSkipped[idx] {
		return nil
	}
	if hasArtistAndTitle(m.files[idx].Meta) {
		m.aiSkipped[idx] = true
		return nil
	}

	m.aiLoading[idx] = true
	name := m.files[idx].Name
	return tea.Batch(m.spin.Tick, m.aiInferCmd(idx, name))
}

// startAIManualCmd runs AI inference for the file at idx regardless of existing tags.
// Caller must clear aiSkipped, aiLoaded, and AIError for idx before calling.
func (m Model) startAIManualCmd(idx int) tea.Cmd {
	if idx < 0 || idx >= len(m.files) || m.aiLoading[idx] {
		return nil
	}
	m.aiLoading[idx] = true
	name := m.files[idx].Name
	return tea.Batch(m.spin.Tick, m.aiInferCmd(idx, name))
}

func (m Model) aiInferCmd(idx int, filename string) tea.Cmd {
	client := m.ai
	return func() tea.Msg {
		md, err := client.InferFromFilename(filename)
		return aiFileDoneMsg{
			Index: idx,
			Meta:  md,
			Err:   err,
		}
	}
}

func (m Model) webLookupCmd(idx int, filename string) tea.Cmd {
	client := m.ai
	return func() tea.Msg {
		ws, err := client.SuggestTitleFromWeb(filename)
		return webLookupDoneMsg{
			Index:      idx,
			Suggestion: ws.Title,
			Year:       ws.Year,
			Err:        err,
		}
	}
}

func (m Model) saveFileCmd(idx int, path string, md domain.Metadata) tea.Cmd {
	return func() tea.Msg {
		return saveDoneMsg{
			Index: idx,
			Err:   tagger.WriteTags(path, md),
		}
	}
}

// startScanCmd starts a goroutine that runs the directory scan and sends
// scanProgressMsg, then scanDoneMsg or scanErrorMsg on the returned channel.
// The Cmd returns scanStartedMsg with that channel; the app must then
// use waitForScanCmd to receive subsequent messages.
func startScanCmd(scanDir string) tea.Cmd {
	return func() tea.Msg {
		ch := make(chan tea.Msg, 64)
		go runScan(scanDir, ch)
		return scanStartedMsg{Ch: ch}
	}
}

func waitForScanCmd(ch chan tea.Msg) tea.Cmd {
	return func() tea.Msg {
		return <-ch
	}
}

func runScan(dir string, ch chan tea.Msg) {
	files, err := audio.ScanDirWithProgress(dir, func(p audio.ScanProgress) {
		ch <- scanProgressMsg{
			Current:  p.Current,
			Total:    p.Total,
			FileName: p.FileName,
		}
	})
	if err != nil {
		ch <- scanErrorMsg{Err: err}
		close(ch)
		return
	}
	ch <- scanDoneMsg{Files: files}
	close(ch)
}

func (m *Model) startEdit(field, value string) {
	m.editField = field
	if field == "year" {
		m.input.CharLimit = 4
	} else {
		m.input.CharLimit = 200
	}
	m.input.SetValue(value)
	m.input.CursorEnd()
	m.input.Focus()
}

func (m Model) genreIndex(g string) int {
	return m.genreIndexInList(g, m.cfg.Genres)
}

// filteredGenres returns genres that contain genreFilter as a substring (case-insensitive).
// Empty genreFilter returns all genres.
func (m Model) filteredGenres() []string {
	q := strings.TrimSpace(strings.ToLower(m.genreFilter))
	if q == "" {
		return m.cfg.Genres
	}
	out := make([]string, 0, len(m.cfg.Genres))
	for _, g := range m.cfg.Genres {
		if strings.Contains(strings.ToLower(g), q) {
			out = append(out, g)
		}
	}
	return out
}

func (m Model) genreIndexInList(g string, list []string) int {
	for i, x := range list {
		if strings.EqualFold(strings.TrimSpace(g), strings.TrimSpace(x)) {
			return i
		}
	}
	return -1
}

// genreListVisibleRange returns (start, end) so that genreCursor is visible
// and at most maxVisible items are shown.
func (m Model) genreListVisibleRange(total, maxVisible int) (int, int) {
	if total <= 0 {
		return 0, 0
	}
	if maxVisible <= 0 || total <= maxVisible {
		return 0, total
	}
	start := m.genreCursor - (maxVisible / 2)
	if start < 0 {
		start = 0
	}
	end := start + maxVisible
	if end > total {
		end = total
		start = end - maxVisible
		if start < 0 {
			start = 0
		}
	}
	return start, end
}

func joinPanes(left, right []string, paneW int) string {
	max := len(left)
	if len(right) > max {
		max = len(right)
	}

	b := strings.Builder{}
	for i := 0; i < max; i++ {
		l := ""
		if i < len(left) {
			l = left[i]
		}
		r := ""
		if i < len(right) {
			r = right[i]
		}
		b.WriteString(padRight(l, paneW))
		b.WriteString(" | ")
		b.WriteString(r)
		b.WriteString("\n")
	}
	return b.String()
}

func padRight(s string, width int) string {
	if width <= 0 {
		return s
	}
	displayW := lipgloss.Width(s)
	if displayW >= width {
		return s
	}
	return s + strings.Repeat(" ", width-displayW)
}

func truncate(s string, width int) string {
	if width <= 0 {
		return ""
	}
	rs := []rune(s)
	if len(rs) <= width {
		return s
	}
	if width == 1 {
		return "…"
	}
	return string(rs[:width-1]) + "…"
}

func fallbackValue(v string) string {
	if strings.TrimSpace(v) == "" {
		return "-"
	}
	return v
}

func hasArtistAndTitle(md domain.Metadata) bool {
	return strings.TrimSpace(md.Artist) != "" && strings.TrimSpace(md.Title) != ""
}

func hasAllPrimaryTags(md domain.Metadata) bool {
	return strings.TrimSpace(md.Artist) != "" &&
		strings.TrimSpace(md.Title) != "" &&
		strings.TrimSpace(md.Year) != "" &&
		strings.TrimSpace(md.Genre) != ""
}
