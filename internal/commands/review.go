package commands

import (
	"fmt"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/luis-octavius/akrasia/internal/review"
	"github.com/luis-octavius/akrasia/internal/tasks"
	"github.com/luis-octavius/akrasia/pkg/color"
	"github.com/luis-octavius/akrasia/pkg/i18n"
	"github.com/spf13/cobra"
)

var (
	reviewYear int
	reviewOut  string
)

// reviewCmd shows everything completed in a year; --out also writes it as
// a PDF. Deleted tasks still count: their history is kept on purpose.
var reviewCmd = &cobra.Command{
	Use:     "review",
	Short:   i18n.T("commands.commands.reviewShort"),
	Aliases: []string{"rv"},
	Example: i18n.T("commands.commands.reviewExample"),
	Args:    cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		tkm, err := taskManagerFromContext(cmd.Context())
		if err != nil {
			return err
		}

		year := reviewYear
		if year == 0 {
			year = time.Now().Year()
		}

		r, err := tkm.YearReview(cmd.Context(), year)
		if err != nil {
			return err
		}

		printYearReview(r)

		if reviewOut != "" {
			if err := review.WritePDF(reviewOut, r); err != nil {
				return err
			}
			color.MsgSuccess(fmt.Sprintf(i18n.T("tasks.review.pdfSaved"), reviewOut))
		}
		return nil
	},
}

// printYearReview renders the year's totals followed by every completion,
// grouped by month, with its note.
func printYearReview(r tasks.YearReview) {
	color.MsgTitle(fmt.Sprintf("%s — %d", i18n.T("tasks.review.title"), r.Year))

	if r.Total == 0 {
		color.MsgMuted(fmt.Sprintf(i18n.T("tasks.review.empty"), r.Year))
		return
	}

	fmt.Printf(i18n.T("tasks.review.summary"), r.Total, r.ActiveDays)
	color.MsgMuted(r.Breakdown())
	if r.DeletedTasks > 0 {
		color.MsgMuted(fmt.Sprintf(i18n.T("tasks.review.deletedCount"), r.DeletedTasks))
	}

	for _, m := range r.Months() {
		fmt.Printf("\n%s (%d)\n", strings.ToUpper(tasks.MonthLabel(m.Month)), len(m.Entries))
		for _, e := range m.Entries {
			day := e.Date
			if t, err := time.Parse(time.DateOnly, e.Date); err == nil {
				day = fmt.Sprintf("%02d", t.Day())
			}

			line := fmt.Sprintf("  %s  %s %s", day, color.Success().Render("✔"), color.Title().Render(e.Name))
			if e.Deleted {
				line += color.Muted().Render(" (" + i18n.T("tasks.review.deleted") + ")")
			}
			if e.Notes != "" {
				line += color.Muted().Render(" — " + e.Notes)
			}
			lipgloss.Println(line)
		}
	}
}
