package ui

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/paginator"
	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/textinput"
	"github.com/dustin/go-humanize/english"
)

const (
	stashIndent         = 1
	stashViewItemHeight = 3
	stashViewTopPadding = 5
	stashViewBottomPadding
)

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

type stashModel struct {
	common      *commonModel
	err         error
	spinner     spinner.Model
	filterInput textinput.Model
	viewState   stashViewState

	sections []section

	loaded bool

	markdowns []*markdown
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

			sections = append(sections, s)
		}
	}

	return strings.Join(sections, styles.dividerBar.String())
}

func (m stashModel) view() string {
	// var s string
	return "stash view"
	// switch m.viewState {
	// case stashStateShowingError:
	// 	return errorView(m.common.styles, m.err, false)
	// case stashStateLoadingDocument:
	// 	s += " " + m.spinner.View() + " Loading document..."
	// case stashStateReady:
	// 	loadingIndicator := " "
	// 	if m.shouldSpin() {
	// 		loadingIndicator = m.spinner.View()
	// 	}

	// 	header := m.headerView()

	// 	logoOrFilter := " "

	// }
}
