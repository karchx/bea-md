package ui

import (
	"fmt"
	"strings"
	"time"

	"charm.land/bubbles/v2/paginator"
	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/textinput"
	"github.com/dustin/go-humanize/english"
	"github.com/muesli/reflow/truncate"
)

const (
	stashIndent                = 1
	stashViewItemHeight        = 3
	stashViewTopPadding        = 5
	stashViewBottomPadding     = 3
	stashViewHorizontalPadding = 6
)

var stashingStatusMessage = statusMessage{normalStatusMessage, "Stashing..."}

type stashViewState int

const (
	stashStateReady stashViewState = iota
	stashStateLoadingDocument
	stashStateShowingError
)

type sectionKey int

const (
	documentsSection sectionKey = iota
)

type section struct {
	key       sectionKey
	paginator paginator.Model
	cursor    int
}

func newSections() map[sectionKey]section {
	return map[sectionKey]section{
		documentsSection: {
			key: documentsSection,
		},
	}
}

type statusMessageType int

const (
	normalStatusMessage statusMessageType = iota
	subtleStatusMessage
	errorStatusMessage
)

type statusMessage struct {
	status  statusMessageType
	message string
}

func (s statusMessage) String(styles Styles) string {
	switch s.status {
	case subtleStatusMessage:
		return styles.dimGreenFg(s.message)
	case errorStatusMessage:
		return styles.redFg(s.message)
	default:
		return styles.greenFg(s.message)
	}
}

type stashModel struct {
	common             *commonModel
	err                error
	spinner            spinner.Model
	filterInput        textinput.Model
	viewState          stashViewState
	showStatusMessage  bool
	statusMessage      statusMessage
	statusMessageTimer *time.Timer
	sections           []section
	loaded             bool
	markdowns          []*markdown
}

func newStashModel(common *commonModel) stashModel {
	styles := common.styles
	sp := spinner.New()
	sp.Spinner = spinner.Line
	sp.Style = styles.stashSpinnerStyle
	si := textinput.New()
	si.Prompt = "Find:"

	si.SetVirtualCursor(true)
	tsi := si.Styles()
	tsi.Focused.Prompt = styles.stashInputPromptStyle
	tsi.Blurred.Prompt = styles.stashInputPromptStyle
	tsi.Cursor.Color = styles.fuchsia
	si.SetStyles(tsi)
	si.Focus()

	sections := newSections()
	s := []section{
		sections[documentsSection],
	}

	m := stashModel{
		common:      common,
		spinner:     sp,
		filterInput: si,
		sections:    s,
	}

	return m
}

func (m stashModel) loadingDone() bool {
	return m.loaded
}

func (m stashModel) shouldSpin() bool {
	loading := !m.loadingDone()
	openingDocument := m.viewState == stashStateLoadingDocument
	return loading || openingDocument
}

func (m stashModel) headerView() string {
	styles := m.common.styles
	localCount := len(m.markdowns)

	var sections []string

	for _, v := range m.sections {
		var s string

		switch v.key {
		case documentsSection:
			s = fmt.Sprintf("%s", english.Plural(localCount, "document", ""))
		}

		s = styles.tabStyle.Render(s)
		sections = append(sections, s)
	}

	return strings.Join(sections, styles.dividerBar.String())
}

func (m stashModel) view() string {
	var s string
	switch m.viewState {
	case stashStateShowingError:
		return errorView(m.common.styles, m.err, false)
	case stashStateLoadingDocument:
		s += " " + m.spinner.View() + " Loading document..."
	case stashStateReady:
		loadingIndicator := " "

		if m.shouldSpin() {
			loadingIndicator = m.spinner.View()
		}

		header := m.headerView()

		logoOrFilter := " "

		if m.showStatusMessage {
			logoOrFilter += m.statusMessage.String(m.common.styles)
		} else {
			logoOrFilter += beaMdLogo(m.common.styles)
			if m.showStatusMessage {
				logoOrFilter += "  " + m.statusMessage.String(m.common.styles)
			}
		}

		logoOrFilter = truncate.StringWithTail(logoOrFilter, uint(m.common.width-1), ellipsis)

		availHeight := m.common.height -
			stashViewTopPadding -
			stashViewBottomPadding

		blankLines := strings.Repeat("\n", max(0, availHeight))

		s += fmt.Sprintf(
			"%s%s\n\n %s %s",
			loadingIndicator,
			logoOrFilter,
			header,
			blankLines,
		)
	}

	return "\n" + indent(s, stashIndent)
}

func beaMdLogo(styles Styles) string {
	return styles.logoStyle.Render(" Bea ")
}
