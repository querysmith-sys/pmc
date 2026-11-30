package tui

import (
	"time"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
)

type Model struct {
	width  int
	height int

	focusIndex int

	// tabs state
	MainTab       []string
	MainTabIndex  int
	BodyModeTab   []string
	BodyModeIndex int
	showModeList  bool
	bodyEditor    textarea.Model
	headerEditor  textarea.Model

	LastMessage string

	// request inputs
	methods     []string
	methodIndex int
	url         string
	urlInput    textinput.Model

	bodyInput    string
	headersInput string

	// response display
	response     string
	status       string
	statusCode   int
	timeTaken    time.Duration
	errMsg       string
	responseView viewport.Model

	// history
	history []HistoryEntry

	loading bool
}

type HistoryEntry struct {
	Method     string
	URL        string
	StatusCode int
	TimeTaken  time.Duration
}

func InitModel() Model {
	// current state of the url input
	ti := textinput.New()
	ti.Placeholder = "Enter URL..."
	ti.Prompt = ""
	ti.Width = 60

	bodyEditor := textarea.New()
	bodyEditor.Prompt = ""
	bodyEditor.ShowLineNumbers = false
	bodyEditor.SetWidth(80)
	bodyEditor.SetHeight(4)

	headerEditor := textarea.New()
	headerEditor.Prompt = ""
	headerEditor.ShowLineNumbers = false
	headerEditor.Placeholder = "Key: Value"
	headerEditor.SetWidth(80)
	headerEditor.SetHeight(4)

	responseView := viewport.New(50, 9)

	//current state
	m := Model{
		urlInput:      ti,
		methods:       []string{"GET", "POST", "PUT", "PATCH", "DELETE"},
		methodIndex:   0,
		focusIndex:    0,
		MainTab:       []string{"Body", "Header"},
		MainTabIndex:  0,
		BodyModeTab:   []string{"FormData", "json"},
		BodyModeIndex: 0,
		showModeList:  false,
		bodyEditor:    bodyEditor,
		headerEditor:  headerEditor,
		responseView:  responseView,
	}
	m.updatePlaceholder()
	m.syncFocus()
	return m
}
