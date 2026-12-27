// Package spinners is an optional set of activity spinners for Bubble Tea
// applications, one per kind of work. Each is a bubbles spinner.Spinner, so it
// goes wherever spinner.Dot does:
//
//	m.spinner.Spinner = spinners.Searching
//
// Every frame of a spinner has the same width, one to four cells, so text after
// it stays in place. The frames are not ASCII: use spinner.Line when
// Theme.UsesASCII reports true.
//
// The frames are from cli-kit 1.38.0 (https://github.com/benjilx/cli-kit),
// Copyright (c) 2026 Ben Gordon, under the MIT license in this folder.
package spinners

import (
	"slices"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
)

// Named is a spinner with the name to save in settings and a label to show.
type Named struct {
	Name    string // "runningTests"
	Label   string // "Running tests"
	Spinner spinner.Spinner
}

// ByName finds a spinner by its saved name. It returns false if unknown.
func ByName(name string) (Named, bool) {
	for _, s := range All {
		if s.Name == name {
			return s, true
		}
	}
	return Named{}, false
}

// Progress lists the spinners that build up to a finished state, then start
// over. They suit work that gets somewhere, such as an install. They run on time
// alone: use a progress bar when the application knows how far along it is.
var Progress = []Named{
	{"writing", "Writing", Writing},
	{"installing", "Installing", Installing},
	{"runningTests", "Running tests", RunningTests},
	{"handingOff", "Handing off", HandingOff},
	{"compacting", "Compacting", Compacting},
	{"reviewing", "Reviewing", Reviewing},
	{"findingTheBug", "Finding the bug", FindingTheBug},
	{"callingTools", "Calling tools", CallingTools},
	{"remembering", "Remembering", Remembering},
	{"doubleChecking", "Double-checking", DoubleChecking},
}

// Waiting lists the spinners that go round with no end in sight. They suit
// waiting for a reply, a connection or a person.
var Waiting = []Named{
	{"thinking", "Thinking", Thinking},
	{"searching", "Searching", Searching},
	{"reading", "Reading", Reading},
	{"compiling", "Compiling", Compiling},
	{"retrying", "Retrying", Retrying},
	{"thinkingDeeper", "Thinking deeper", ThinkingDeeper},
	{"waitingForYou", "Waiting for you", WaitingForYou},
	{"deploying", "Deploying", Deploying},
	{"planning", "Planning", Planning},
	{"randomSelection", "Random selection", RandomSelection},
	{"streaming", "Streaming", Streaming},
	{"spinningUp", "Spinning up", SpinningUp},
	{"undoing", "Undoing", Undoing},
	{"connecting", "Connecting", Connecting},
	{"rateLimited", "Rate limited", RateLimited},
	{"delegating", "Delegating", Delegating},
	{"askingToRun", "Asking to run", AskingToRun},
	{"clicking", "Clicking", Clicking},
	{"fixingConflicts", "Fixing conflicts", FixingConflicts},
	{"sleeping", "Sleeping", Sleeping},
	{"spending", "Spending", Spending},
	{"goingInCircles", "Going in circles", GoingInCircles},
	{"listening", "Listening", Listening},
}

// All lists every spinner: Progress, then Waiting.
var All = slices.Concat(Progress, Waiting)

var (
	Thinking = spinner.Spinner{FPS: 200 * time.Millisecond, Frames: []string{
		"◌", "○", "◎", "◉", "◉", "◎", "○", "◌",
	}}
	Searching = spinner.Spinner{FPS: 100 * time.Millisecond, Frames: []string{
		"●···", "·●··", "··●·", "···●", "···●", "··●·", "·●··", "●···",
	}}
	Reading = spinner.Spinner{FPS: 200 * time.Millisecond, Frames: []string{
		"▬╍╍╍", "╍▬╍╍", "╍╍▬╍", "╍╍╍▬", "╍╍╍╍",
	}}
	Writing = spinner.Spinner{FPS: 100 * time.Millisecond, Frames: []string{
		"█   ", "█   ", "▪█  ", "▪█  ", "▪▪█ ", "▪▪█ ", "▪▪▪█", "▪▪▪█", "▪▪▪ ", "▪▪▪ ",
		"▪▪▪ ", "▪▪▪ ", "▪▪▪█", "▪▪▪█", "▪▪▪█", "▪▪▪█",
	}}
	Installing = spinner.Spinner{FPS: 100 * time.Millisecond, Frames: []string{
		"▁▁▁▁", "▔▁▁▁", "▀▁▁▁", "▄▁▁▁", "▄▔▁▁", "▄▀▁▁", "▄▄▁▁", "▄▄▔▁", "▄▄▀▁", "▄▄▄▁",
		"▄▄▄▔", "▄▄▄▀", "▄▄▄▄", "▄▄▄▄", "▄▄▄▄", "▄▄▄▄",
	}}
	Compiling = spinner.Spinner{FPS: 100 * time.Millisecond, Frames: []string{
		"▌  ▐", "▌  ▐", "▌  ▐", "▐  ▌", " ▌▐ ", " ▐▌ ", " ▐▌ ", " ▐▌ ",
	}}
	RunningTests = spinner.Spinner{FPS: 200 * time.Millisecond, Frames: []string{
		"○○○○", "○○○○", "○●○○", "○●○●", "●●○●", "●●●●", "●●●●", "●●●●",
	}}
	Retrying = spinner.Spinner{FPS: 100 * time.Millisecond, Frames: []string{
		"●··▕", "●··▕", "●··▕", "●··▕", "●··▕", "●··▕", "·●·▕", "··●▕", "··●▐", "··●▐",
		"··●▕", "··●▕", "··●▕", "··●▕", "··●▕", "··●▕",
	}}
	ThinkingDeeper = spinner.Spinner{FPS: 400 * time.Millisecond, Frames: []string{
		"◐", "◓", "◑", "◒",
	}}
	WaitingForYou = spinner.Spinner{FPS: 500 * time.Millisecond, Frames: []string{
		"◉", "○",
	}}
	Deploying = spinner.Spinner{FPS: 100 * time.Millisecond, Frames: []string{
		"▁▁▁", "▁▁▁", "▂▁▁", "▃▁▁", "▄▁▁", "▅▂▁", "▆▃▁", "▇▄▁", "█▅▂", "▀▆▃",
		"▔▇▄", " █▅", "▁▀▆", "▁▔▇", "▁ █", "▁▁▀", "▁▁▔", "▁▁ ", "▁▁▁", "▁▁▁",
	}}
	Planning = spinner.Spinner{FPS: 100 * time.Millisecond, Frames: []string{
		"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏",
	}}
	RandomSelection = spinner.Spinner{FPS: 100 * time.Millisecond, Frames: []string{
		"○○○●", "○○●○", "○●○○", "○○●○", "○○○●", "○○●○", "●○○○", "○●○○", "○○○●", "○○○●",
		"○●○○", "○●○○", "○○○●", "○○○●", "○○●○", "○○●○", "●○○○", "●○○○", "●○○○", "○●○○",
		"○●○○", "○●○○", "○○●○", "○○●○", "○○●○", "○○●○", "○○●○", "○○●○", "··●·", "··●·",
		"··●·", "··●·", "··●·", "··●·", "··●·", "··●·", "··●·", "··●·", "··●·", "··●·",
		"●○○○", "○○●○", "○○○●", "○○●○", "○●○○", "●○○○", "○○○●", "○●○○", "○○●○", "○○●○",
		"○●○○", "○●○○", "●○○○", "●○○○", "○●○○", "○●○○", "●○○○", "●○○○", "●○○○", "○○●○",
		"○○●○", "○○●○", "●○○○", "●○○○", "●○○○", "●○○○", "●○○○", "●○○○", "●···", "●···",
		"●···", "●···", "●···", "●···", "●···", "●···", "●···", "●···", "●···", "●···",
	}}
	Streaming = spinner.Spinner{FPS: 100 * time.Millisecond, Frames: []string{
		"▁▃▅▇", "▃▅▇█", "▅▇█▇", "▇█▇▅", "█▇▅▃", "▇▅▃▁", "▅▃▁▃", "▃▁▃▅",
	}}
	SpinningUp = spinner.Spinner{FPS: 100 * time.Millisecond, Frames: []string{
		"|", "/", "-", "\\",
	}}
	Undoing = spinner.Spinner{FPS: 100 * time.Millisecond, Frames: []string{
		"···◀", "··◀◀", "·◀◀·", "◀◀··", "◀···",
	}}
	HandingOff = spinner.Spinner{FPS: 100 * time.Millisecond, Frames: []string{
		"◉···", "◉···", "◉···", "◉›··", "◉·›·", "◉··›", "◉··●", "◉›·●", "◉·›●", "◉·●●",
		"◉›●●", "◉●●●", "◉●●●", "◉●●●", "◉●●●", "◉●●●", "◉●●●", "◉●●●", "◉●●●", "◉●●●",
	}}
	Compacting = spinner.Spinner{FPS: 100 * time.Millisecond, Frames: []string{
		"░░░░", "░░░░", "░░░░", "░░░░", "░░░░", "▒░░ ", "▒░░ ", "▒▒  ", "▒▒  ", "▓░  ",
		"▓░  ", "█   ", "█   ", "█   ", "█   ", "█   ", "█   ", "█   ", "█   ", "█   ",
	}}
	Reviewing = spinner.Spinner{FPS: 200 * time.Millisecond, Frames: []string{
		"····", "✔···", "✔✔··", "✔✔✘·", "✔✔✘✔", "✔✔✘✔", "✔✔✘✔", "✔✔✘✔", "✔✔✘✔", "····",
	}}
	Connecting = spinner.Spinner{FPS: 100 * time.Millisecond, Frames: []string{
		"●──○", "○•─○", "○─•○", "○──●", "○──●", "○─•○", "○•─○", "●──○",
	}}
	FindingTheBug = spinner.Spinner{FPS: 100 * time.Millisecond, Frames: []string{
		"████", "████", "████", "██··", "██··", "██··", "·█··", "·█··", "·█··", "·▐··",
		"·▐··", "·▐··", "·▐··", "·▐··", "·▐··", "·▐··", "·▐··", "·▐··", "·▐··", "·▐··",
	}}
	RateLimited = spinner.Spinner{FPS: 500 * time.Millisecond, Frames: []string{
		"◷", "◶", "◵", "◴",
	}}
	Delegating = spinner.Spinner{FPS: 100 * time.Millisecond, Frames: []string{
		" ●  ", " ●  ", " ●  ", "•●• ", "●●● ", "○●● ", "●○● ", "●●○ ", "○●● ", "●○● ",
		"●●○ ", "○●● ", "●○● ", "●●○ ", "●●● ", "●●● ", "•●• ", " ●  ", " ●  ", " ●  ",
	}}
	CallingTools = spinner.Spinner{FPS: 100 * time.Millisecond, Frames: []string{
		"▁▁▁▁", "▂▁▂▁", "▃▂▄▂", "▄▃▅▂", "▅▄▇▃", "▆▄█▄", "▇▅█▄", "█▆█▅", "█▇█▅", "█▇█▆",
		"███▇", "███▇", "████", "████", "████", "████",
	}}
	AskingToRun = spinner.Spinner{FPS: 500 * time.Millisecond, Frames: []string{
		"y/n▌", "y/n ",
	}}
	Clicking = spinner.Spinner{FPS: 100 * time.Millisecond, Frames: []string{
		"▶   ", "▶   ", " ▶  ", " ▶  ", "  ▶ ", "  ▶ ", "   ▶", "   ▶", "   ◉", "   ◉",
		"   ○", "   ○", "   ◉", "   ◉", "    ", "    ",
	}}
	Remembering = spinner.Spinner{FPS: 100 * time.Millisecond, Frames: []string{
		"●  □", "●  □", " ● □", " ● □", "  ●□", "  ●□", "   ■", "   ■", "   ■", "   □",
	}}
	FixingConflicts = spinner.Spinner{FPS: 200 * time.Millisecond, Frames: []string{
		"<<<<", "<<<<", "====", "====", ">>>>", ">>>>", "    ", "    ",
	}}
	Sleeping = spinner.Spinner{FPS: 500 * time.Millisecond, Frames: []string{
		"z   ", "zZ  ", "zZz ", "    ",
	}}
	Spending = spinner.Spinner{FPS: 500 * time.Millisecond, Frames: []string{
		"$   ", "$$  ", "$$$ ", "$$$$",
	}}
	GoingInCircles = spinner.Spinner{FPS: 200 * time.Millisecond, Frames: []string{
		"→", "↓", "←", "↑",
	}}
	DoubleChecking = spinner.Spinner{FPS: 200 * time.Millisecond, Frames: []string{
		"○", "◔", "◑", "◕", "●", "●", "✔", "✔",
	}}
	Listening = spinner.Spinner{FPS: 100 * time.Millisecond, Frames: []string{
		"▁▃▁ ", "▂▅▂ ", "▃▇▃ ", "▅█▅ ", "▃▇▃ ", "▂▅▂ ", "▁▃▁ ", "▁▂▁ ",
	}}
)
