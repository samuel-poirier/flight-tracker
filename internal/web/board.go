package web

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/samuel-poirier/flight-tracker/internal/calendar"
	"github.com/samuel-poirier/flight-tracker/internal/flight"
	"github.com/samuel-poirier/flight-tracker/internal/pairing"
)

func (s *server) calendar(w http.ResponseWriter, r *http.Request) {
	s.renderPairings(w, r, "calendar")
}

func (s *server) timeline(w http.ResponseWriter, r *http.Request) {
	s.renderPairings(w, r, "timeline")
}

func (s *server) renderPairings(w http.ResponseWriter, r *http.Request, view string) {
	commonHeaders(w)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	now := s.now()
	all, err := s.loadAll(r)
	var page boardPage
	if view == "timeline" {
		page = timelinePage(s.name, s.home, now, all, r.URL.Query().Get("pairing"), err)
	} else {
		year, month := parseMonth(r.URL.Query().Get("month"), now)
		page = calendarPage(s.name, s.home, now, year, month, all, r.URL.Query().Get("pairing"), err)
	}
	w.WriteHeader(http.StatusOK)
	_ = pageTmpl.ExecuteTemplate(w, "pairings", page)
}

func (s *server) loadAll(r *http.Request) ([]flight.Flight, error) {
	events, err := s.load(r.Context())
	if err != nil {
		return nil, err
	}
	if calendar.BusyOnly(events) {
		return nil, &calendar.Notice{Text: calendar.BusyOnlyMessage}
	}
	inputs := make([]flight.Event, len(events))
	for i, ev := range events {
		inputs[i] = flight.Event{
			Summary:     ev.Summary,
			Description: ev.Description,
			Start:       ev.Start,
			End:         ev.End,
			AllDay:      ev.AllDay,
			Cancelled:   ev.Cancelled,
			UID:         ev.UID,
			Location:    ev.Location,
			StartKind:   ev.StartKind,
			TZID:        ev.TZID,
		}
	}
	return flight.FromEvents(inputs), nil
}

type boardPage struct {
	Name      string
	Home      string
	View      string
	Deck      string
	Stamp     string
	Prev      string
	Next      string
	MonthHref string
	Weeks     []weekView
	Sheet     *sheetView
	Rows      []rowView
	Earlier   *crumbView
	Later     *crumbView
	Error     bool
	Message   string
	Empty     bool
}

type weekView struct {
	Days []dayView
	Bars []barView
}

type dayView struct {
	Num   int
	Muted bool
	Today bool
	Tint  int
}

type barView struct {
	Class  string
	Label  string
	Short  string
	Narrow bool
	Pill   string
	Href   string
}

type sheetView struct {
	AccentClass string
	Title       string
	Meta        string
	Status      string
	StatusClass string
	Close       string
	Legs        []legView
}

type legView struct {
	Status      string
	StatusClass string
	Delayed     bool
	Number      string
	Origin      string
	OriginCity  string
	OriginHome  bool
	Dest        string
	DestCity    string
	DestHome    bool
	Depart      string
	Arrive      string
	Duration    string
	HasGap      bool
	GapCaption  string
	GapValue    string
}

type rowView struct {
	AccentClass string
	Landed      bool
	Selected    bool
	When        string
	Route       string
	Status      string
	StatusClass string
	Href        string
	Track       []partView
	Stacked     bool
	Lines       []lineView
	Legs        []legView
}

type lineView struct {
	Origin     string
	OriginHome bool
	Dest       string
	DestHome   bool
	Number     string
	Duration   string
	Depart     string
	Arrive     string
	Delayed    bool
	Wait       string
}

type partView struct {
	Node     bool
	Seg      bool
	Wait     bool
	Code     string
	Home     bool
	Delayed  bool
	Number   string
	Duration string
	Depart   string
	Arrive   string
	Label    string
}

type crumbView struct {
	Text string
	Href string
}

func calendarPage(name, home string, now time.Time, year int, month time.Month, flights []flight.Flight, selected string, loadErr error) boardPage {
	page := shell(name, home, "calendar", loadErr)
	cur := time.Date(year, month, 1, 0, 0, 0, 0, flight.Toronto())
	page.Prev = monthHref(cur.AddDate(0, -1, 0))
	page.Next = monthHref(cur.AddDate(0, 1, 0))
	page.MonthHref = monthHref(cur)
	page.Stamp = cur.Format("Jan 2006")
	if page.Error {
		page.Deck = cur.Format("January 2006")
		return page
	}
	groups := pairing.Group(home, flights)
	segs := pairing.Segments(year, month, groups)
	weeks := pairing.Weeks(year, month)
	lengths := map[int]int{}
	for _, seg := range segs {
		lengths[seg.Pairing] += seg.End - seg.Col
	}
	tint := map[[2]int]int{}
	for _, seg := range segs {
		if lengths[seg.Pairing] < 3 {
			continue
		}
		for col := seg.Col; col < seg.End; col++ {
			tint[[2]int{seg.Week, col - 1}] = pairing.Accent(seg.Pairing)
		}
	}
	sel := -1
	for i, group := range groups {
		if group.ID() == selected && lengths[i] > 0 {
			sel = i
			break
		}
	}
	page.Weeks = make([]weekView, len(weeks))
	for wi, week := range weeks {
		days := make([]dayView, 7)
		for di, day := range week {
			tintAt := -1
			if accent, ok := tint[[2]int{wi, di}]; ok {
				tintAt = accent
			}
			days[di] = dayView{
				Num:   day.Day(),
				Muted: day.Month() != month,
				Today: sameCivil(day, now),
				Tint:  tintAt,
			}
		}
		var bars []barView
		var spans []barSpan
		for _, seg := range segs {
			if seg.Week != wi {
				continue
			}
			group := groups[seg.Pairing]
			accent := pairing.Accent(seg.Pairing)
			class := fmt.Sprintf("bar accent-%d gc-%d-%d", accent, seg.Col, seg.End)
			if seg.Pairing == sel {
				class += " is-selected"
			}
			bar := barView{
				Class:  class,
				Narrow: seg.End-seg.Col == 1,
				Href:   calHref(cur, group.ID(), seg.Pairing == sel),
			}
			if seg.First {
				bar.Label = pairing.RouteDash(group)
				bar.Short = shortRoute(group, home)
				bar.Pill = pill(group.State(now))
			}
			bars = append(bars, bar)
			spans = append(spans, barSpan{col: seg.Col, end: seg.End})
		}
		placeBars(bars, spans)
		page.Weeks[wi] = weekView{Days: days, Bars: bars}
	}
	fromHome := 0
	seen := map[int]bool{}
	for _, seg := range segs {
		if seen[seg.Pairing] {
			continue
		}
		seen[seg.Pairing] = true
		if groups[seg.Pairing].StartedAtHome {
			fromHome++
		}
	}
	label := cur.Format("January 2006")
	switch {
	case sel >= 0:
		page.Deck = label + " · pairing selected"
	case fromHome == 1:
		page.Deck = label + " · 1 pairing from home"
	default:
		page.Deck = fmt.Sprintf("%s · %d pairings from home", label, fromHome)
	}
	page.Empty = fromHome == 0 && len(segs) == 0
	if sel >= 0 {
		group := groups[sel]
		state := group.State(now)
		page.Sheet = &sheetView{
			AccentClass: fmt.Sprintf("accent-%d", pairing.Accent(sel)),
			Title:       pairing.RouteArrow(group),
			Meta:        pairing.Detail(group),
			Status:      string(state),
			StatusClass: stateClass(state),
			Close:       monthHref(cur),
			Legs:        legViews(home, now, group),
		}
	}
	return page
}

// barSpan is one pairing bar's columns in a week, inclusive of col and exclusive of end.
type barSpan struct {
	col int
	end int
}

// placeBars stacks bars that share a column onto later lanes so they do not cover each other.
func placeBars(bars []barView, spans []barSpan) {
	var lanes [][]barSpan
	for i := range bars {
		lane := 0
		for {
			if lane == len(lanes) {
				lanes = append(lanes, nil)
				break
			}
			if !spanHits(lanes[lane], spans[i]) {
				break
			}
			lane++
		}
		lanes[lane] = append(lanes[lane], spans[i])
		bars[i].Class += fmt.Sprintf(" lane-%d", lane)
	}
}

func spanHits(lane []barSpan, span barSpan) bool {
	for _, item := range lane {
		if span.col < item.end && item.col < span.end {
			return true
		}
	}
	return false
}

func timelinePage(name, home string, now time.Time, flights []flight.Flight, selected string, loadErr error) boardPage {
	page := shell(name, home, "timeline", loadErr)
	page.MonthHref = "/calendar"
	local := now.In(flight.Toronto())
	page.Stamp = local.Format("Jan 2006")
	label := local.Format("January 2006")
	if page.Error {
		page.Deck = label
		return page
	}
	groups := pairing.Group(home, flights)
	idx := monthIndexes(local.Year(), local.Month(), groups)
	sel := -1
	for n, i := range idx {
		if groups[i].ID() == selected {
			sel = n
			break
		}
	}
	show := idx
	if sel >= 0 {
		page.Deck = label + " · pairing selected"
		show = nil
		if sel > 0 {
			show = append(show, idx[sel-1])
		}
		show = append(show, idx[sel])
		if sel >= 2 {
			target := groups[idx[sel-2]]
			text := earlierText(target, now)
			if sel > 2 {
				text = fmt.Sprintf("Earlier · %d pairings", sel-1)
			}
			page.Earlier = &crumbView{Text: text, Href: timelineHref(target.ID())}
		}
		if sel+1 < len(idx) {
			target := groups[idx[sel+1]]
			page.Later = &crumbView{Text: laterText(target), Href: timelineHref(target.ID())}
		}
	} else {
		page.Deck = label + " · pairings in order"
	}
	for _, i := range show {
		group := groups[i]
		on := sel >= 0 && idx[sel] == i
		page.Rows = append(page.Rows, rowViewFor(home, now, group, i, on))
	}
	page.Empty = len(idx) == 0
	return page
}

func shell(name, home, view string, loadErr error) boardPage {
	page := boardPage{Name: name, Home: home, View: view}
	if loadErr == nil {
		return page
	}
	page.Error = true
	page.Message = userMessage(loadErr)
	if page.Message == "calendar unavailable" {
		page.Message = ""
	}
	return page
}

func rowViewFor(home string, now time.Time, group pairing.Pairing, index int, selected bool) rowView {
	state := group.State(now)
	href := timelineHref(group.ID())
	if selected {
		href = "/timeline"
	}
	when := pairing.When(group)
	if selected {
		when = pairing.Detail(group)
	}
	row := rowView{
		AccentClass: fmt.Sprintf("accent-%d", pairing.Accent(index)),
		Landed:      state == pairing.StateLanded,
		Selected:    selected,
		When:        when,
		Route:       pairing.RouteArrow(group),
		Status:      string(state),
		StatusClass: stateClass(state),
		Href:        href,
		Track:       trackParts(home, group),
		Stacked:     len(group.Legs) >= 2,
		Lines:       lineViews(home, group),
	}
	if selected {
		row.Legs = legViews(home, now, group)
	}
	return row
}

func trackParts(home string, group pairing.Pairing) []partView {
	if len(group.Legs) == 0 {
		return nil
	}
	parts := []partView{nodePart(home, group.Legs[0].Origin)}
	for i, leg := range group.Legs {
		parts = append(parts, partView{
			Seg:      true,
			Delayed:  leg.Delay > 0,
			Number:   leg.Designator,
			Duration: flight.DurationLabel(leg.Arrival.Sub(leg.Departure)),
			Depart:   flight.Clock(leg.Departure),
			Arrive:   arriveClock(leg),
		})
		parts = append(parts, nodePart(home, leg.Destination))
		if i < len(group.Gaps) {
			parts = append(parts, partView{Wait: true, Label: group.Gaps[i].Track()})
		}
	}
	return parts
}

func lineViews(home string, group pairing.Pairing) []lineView {
	out := make([]lineView, len(group.Legs))
	for i, leg := range group.Legs {
		item := lineView{
			Origin:     leg.Origin,
			OriginHome: strings.EqualFold(leg.Origin, home),
			Dest:       leg.Destination,
			DestHome:   strings.EqualFold(leg.Destination, home),
			Number:     leg.Designator,
			Duration:   flight.DurationLabel(leg.Arrival.Sub(leg.Departure)),
			Depart:     flight.Clock(leg.Departure),
			Arrive:     arriveClock(leg),
			Delayed:    leg.Delay > 0,
		}
		if i < len(group.Gaps) {
			item.Wait = group.Gaps[i].Track()
		}
		out[i] = item
	}
	return out
}

func nodePart(home, code string) partView {
	return partView{Node: true, Code: code, Home: strings.EqualFold(code, home)}
}

func legViews(home string, now time.Time, group pairing.Pairing) []legView {
	out := make([]legView, len(group.Legs))
	for i, leg := range group.Legs {
		status, class := legStatus(now, leg)
		item := legView{
			Status:      status,
			StatusClass: class,
			Delayed:     class == "is-delayed",
			Number:      leg.Designator,
			Origin:      leg.Origin,
			OriginCity:  leg.OriginCity,
			OriginHome:  strings.EqualFold(leg.Origin, home),
			Dest:        leg.Destination,
			DestCity:    leg.DestinationCity,
			DestHome:    strings.EqualFold(leg.Destination, home),
			Depart:      flight.Clock(leg.Departure),
			Arrive:      arriveClock(leg),
			Duration:    flight.DurationLabel(leg.Arrival.Sub(leg.Departure)),
		}
		if i < len(group.Gaps) {
			item.HasGap = true
			item.GapCaption = group.Gaps[i].SheetCaption()
			item.GapValue = group.Gaps[i].SheetValue()
		}
		out[i] = item
	}
	return out
}

func legStatus(now time.Time, leg flight.Flight) (string, string) {
	if !leg.Arrival.After(now) {
		return "Landed", "is-landed"
	}
	if leg.Delay > 0 {
		return "Delayed " + flight.DurationLabel(leg.Delay), "is-delayed"
	}
	return "On time", "is-ok"
}

func arriveClock(leg flight.Flight) string {
	clock := flight.Clock(leg.Arrival)
	if off := pairing.DaysBetween(leg.Departure, leg.Arrival); off > 0 {
		return clock + "+" + fmt.Sprintf("%d", off)
	}
	return clock
}

func shortRoute(group pairing.Pairing, home string) string {
	var parts []string
	seen := map[string]bool{}
	for _, leg := range group.Legs {
		for _, code := range []string{leg.Origin, leg.Destination} {
			if strings.EqualFold(code, home) || seen[code] {
				continue
			}
			seen[code] = true
			parts = append(parts, code)
		}
	}
	if len(parts) == 0 {
		return pairing.RouteDash(group)
	}
	return strings.Join(parts, "–")
}

func pill(state pairing.State) string {
	switch state {
	case pairing.StateDelayed:
		return "Delayed"
	case pairing.StateOpen:
		return "Open"
	default:
		return ""
	}
}

func stateClass(state pairing.State) string {
	switch state {
	case pairing.StateLanded:
		return "is-landed"
	case pairing.StateDelayed:
		return "is-delayed"
	case pairing.StateOpen:
		return "is-open"
	default:
		return "is-ok"
	}
}

func earlierText(group pairing.Pairing, now time.Time) string {
	return "Earlier · " + strings.ToLower(string(group.State(now))) + " · " + datePart(group) + " · " + pairing.RouteArrow(group)
}

func laterText(group pairing.Pairing) string {
	return "Later · " + datePart(group) + " · " + pairing.RouteArrow(group)
}

func datePart(group pairing.Pairing) string {
	when := pairing.When(group)
	if i := strings.Index(when, " · "); i >= 0 {
		return when[:i]
	}
	return when
}

func monthIndexes(year int, month time.Month, groups []pairing.Pairing) []int {
	segs := pairing.Segments(year, month, groups)
	var idx []int
	seen := map[int]bool{}
	for _, seg := range segs {
		if seen[seg.Pairing] {
			continue
		}
		seen[seg.Pairing] = true
		idx = append(idx, seg.Pairing)
	}
	return idx
}

func parseMonth(raw string, now time.Time) (int, time.Month) {
	now = now.In(flight.Toronto())
	if t, err := time.ParseInLocation("2006-01", strings.TrimSpace(raw), flight.Toronto()); err == nil {
		return t.Year(), t.Month()
	}
	return now.Year(), now.Month()
}

func monthHref(month time.Time) string {
	return "/calendar?month=" + month.In(flight.Toronto()).Format("2006-01")
}

func calHref(month time.Time, id string, drop bool) string {
	if drop || id == "" {
		return monthHref(month)
	}
	v := url.Values{}
	v.Set("month", month.In(flight.Toronto()).Format("2006-01"))
	v.Set("pairing", id)
	return "/calendar?" + v.Encode()
}

func timelineHref(id string) string {
	return "/timeline?pairing=" + url.QueryEscape(id)
}

func sameCivil(a, b time.Time) bool {
	a = a.In(flight.Toronto())
	b = b.In(flight.Toronto())
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}
