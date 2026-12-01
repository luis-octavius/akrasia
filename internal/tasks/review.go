package tasks

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/luis-octavius/akrasia/pkg/i18n"
)

// ReviewEntry is one completion logged in the year, with the task's name
// at review time — a soft-deleted task keeps its name here, which is the
// whole point of keeping it around.
type ReviewEntry struct {
	Date       string
	Name       string // full path ("Parent/Sub") for a subtask
	Recurrence string // none, daily, weekly or monthly
	Deleted    bool   // the task was deleted after this completion
	Notes      string // what the user wrote that day; empty for backfills
	Backfilled bool
}

// YearReview is everything the user completed in one year.
type YearReview struct {
	Year    int
	Entries []ReviewEntry // oldest first
	// Notes holds the entries with something written on them, oldest first.
	Notes []ReviewEntry

	Total        int            // completions
	ActiveDays   int            // distinct days with at least one
	DeletedTasks int            // completions of since-deleted tasks
	ByRecurrence map[string]int // recurrence -> completions
}

// ReviewMonth groups the completions of one month.
type ReviewMonth struct {
	Month   time.Month
	Entries []ReviewEntry
}

// Months groups Entries by month, January first.
func (r YearReview) Months() []ReviewMonth {
	var months []ReviewMonth
	for _, e := range r.Entries {
		t, err := time.Parse(time.DateOnly, e.Date)
		if err != nil {
			continue
		}
		if n := len(months); n > 0 && months[n-1].Month == t.Month() {
			months[n-1].Entries = append(months[n-1].Entries, e)
			continue
		}
		months = append(months, ReviewMonth{Month: t.Month(), Entries: []ReviewEntry{e}})
	}
	return months
}

// Breakdown is the "daily 200 · weekly 80 · …" line, skipping zeros. It is
// localized, so both the CLI and the PDF show the same text.
func (r YearReview) Breakdown() string {
	order := []struct{ key, label string }{
		{RecurDaily, i18n.T("tasks.tasks.repeatDaily")},
		{RecurWeekly, i18n.T("tasks.tasks.repeatWeeklyAny")},
		{RecurMonthly, i18n.T("tasks.tasks.repeatMonthlyAny")},
		{RecurNone, i18n.T("tasks.review.oneOff")},
	}
	var parts []string
	for _, o := range order {
		if n := r.ByRecurrence[o.key]; n > 0 {
			parts = append(parts, fmt.Sprintf(i18n.T("tasks.review.byRecurrence"), o.label, n))
		}
	}
	return strings.Join(parts, " · ")
}

// MonthLabel is the localized name of a month ("January", "janeiro").
func MonthLabel(m time.Month) string {
	keys := [...]string{"", "jan", "feb", "mar", "apr", "may", "jun", "jul", "aug", "sep", "oct", "nov", "dec"}
	if m < time.January || m > time.December {
		return ""
	}
	return i18n.T("tasks.tasks.month_" + keys[m])
}

// YearReview collects every completion of the given year, including the
// ones of tasks deleted since — deleting is soft exactly so this works.
func (tkm *TaskManager) YearReview(ctx context.Context, year int) (YearReview, error) {
	if year < 1 || year > 9999 {
		return YearReview{}, localizedError{
			msg:      fmt.Sprintf(i18n.T("tasks.review.invalidYear"), year),
			sentinel: ErrInvalidInput,
		}
	}

	rows, err := tkm.Queries.GetYearCompletions(ctx, sql.NullString{String: strconv.Itoa(year), Valid: true})
	if err != nil {
		return YearReview{}, fmt.Errorf(i18n.T("tasks.review.getError"), err)
	}

	review := YearReview{Year: year, ByRecurrence: map[string]int{}}
	days := make(map[string]bool)
	for _, row := range rows {
		entry := ReviewEntry{
			Date:       row.Date,
			Name:       path(row.ParentName, row.Name),
			Recurrence: recurrenceOf(row.IsDaily, row.Recurrence),
			Deleted:    row.Deleted,
			Notes:      row.Notes.String,
		}
		if entry.Notes == backfilledNote {
			entry.Notes, entry.Backfilled = "", true
		}

		review.Entries = append(review.Entries, entry)
		review.Total++
		review.ByRecurrence[entry.Recurrence]++
		if entry.Deleted {
			review.DeletedTasks++
		}
		if !days[entry.Date] {
			days[entry.Date] = true
			review.ActiveDays++
		}
		if entry.Notes != "" {
			review.Notes = append(review.Notes, entry)
		}
	}
	return review, nil
}
