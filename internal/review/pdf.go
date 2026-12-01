// Package review renders the year review as a PDF document.
package review

import (
	"fmt"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"
	"github.com/luis-octavius/akrasia/internal/tasks"
	"github.com/luis-octavius/akrasia/pkg/i18n"
)

// Ink, muted and accent are the document's palette (dark gray text, gray
// meta text, and a deep blue for headings).
var (
	ink    = [3]int{35, 35, 40}
	muted  = [3]int{130, 130, 140}
	accent = [3]int{40, 60, 120}
)

// WritePDF renders the year review at path: a header with the year's
// totals, then every completion grouped by month with its note. Deleted
// tasks are marked, not hidden.
func WritePDF(path string, r tasks.YearReview) error {
	pdf := fpdf.New("P", "mm", "A4", "")
	// core fonts are Latin-1; cp1252 covers the accented letters pt uses
	tr := pdf.UnicodeTranslatorFromDescriptor("cp1252")
	text := func(s string) string { return tr(strings.TrimRight(s, "\n")) }

	pdf.SetTitle(text(fmt.Sprintf("akrasia — %s %d", i18n.T("tasks.review.title"), r.Year)), true)
	pdf.SetAuthor("akrasia", true)
	pdf.SetAutoPageBreak(true, 20)
	pdf.SetFooterFunc(func() {
		pdf.SetY(-14)
		pdf.SetFont("Helvetica", "I", 8)
		pdf.SetTextColor(muted[0], muted[1], muted[2])
		pdf.CellFormat(0, 8, fmt.Sprintf("%d", pdf.PageNo()), "", 0, "C", false, 0, "")
	})

	pdf.AddPage()
	pdf.SetLeftMargin(18)
	pdf.SetRightMargin(18)

	// header
	pdf.SetFont("Helvetica", "B", 26)
	pdf.SetTextColor(ink[0], ink[1], ink[2])
	pdf.CellFormat(0, 14, "akrasia", "", 1, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 14)
	pdf.SetTextColor(accent[0], accent[1], accent[2])
	pdf.CellFormat(0, 8, text(fmt.Sprintf("%s — %d", i18n.T("tasks.review.title"), r.Year)), "", 1, "L", false, 0, "")
	pdf.SetFont("Helvetica", "I", 9)
	pdf.SetTextColor(muted[0], muted[1], muted[2])
	pdf.CellFormat(0, 6, text(todayLabel()), "", 1, "L", false, 0, "")
	pdf.Ln(4)

	if r.Total == 0 {
		pdf.SetFont("Helvetica", "", 11)
		pdf.SetTextColor(ink[0], ink[1], ink[2])
		pdf.MultiCell(0, 6, text(fmt.Sprintf(i18n.T("tasks.review.empty"), r.Year)), "", "L", false)
		return pdf.OutputFileAndClose(path)
	}

	// totals
	pdf.SetFont("Helvetica", "B", 11)
	pdf.SetTextColor(ink[0], ink[1], ink[2])
	pdf.CellFormat(0, 7, text(fmt.Sprintf(i18n.T("tasks.review.summary"), r.Total, r.ActiveDays)), "", 1, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 10)
	pdf.CellFormat(0, 6, text(r.Breakdown()), "", 1, "L", false, 0, "")
	if r.DeletedTasks > 0 {
		pdf.SetTextColor(muted[0], muted[1], muted[2])
		pdf.CellFormat(0, 6, text(fmt.Sprintf(i18n.T("tasks.review.deletedCount"), r.DeletedTasks)), "", 1, "L", false, 0, "")
	}

	// completions, month by month
	for _, m := range r.Months() {
		pdf.Ln(6)
		pdf.SetFont("Helvetica", "B", 13)
		pdf.SetTextColor(accent[0], accent[1], accent[2])
		pdf.CellFormat(0, 9, text(fmt.Sprintf("%s · %d", capitalize(tasks.MonthLabel(m.Month)), len(m.Entries))), "B", 1, "L", false, 0, "")
		pdf.Ln(1)

		for _, e := range m.Entries {
			day := e.Date
			if t, err := time.Parse(time.DateOnly, e.Date); err == nil {
				day = fmt.Sprintf("%02d", t.Day())
			}

			name := e.Name
			if e.Deleted {
				name += " (" + i18n.T("tasks.review.deleted") + ")"
			}

			pdf.SetFont("Helvetica", "", 10)
			pdf.SetTextColor(muted[0], muted[1], muted[2])
			pdf.CellFormat(12, 5.5, day, "", 0, "L", false, 0, "")
			pdf.SetTextColor(ink[0], ink[1], ink[2])
			pdf.MultiCell(0, 5.5, text(name), "", "L", false)

			if e.Notes != "" {
				pdf.SetFont("Helvetica", "I", 9)
				pdf.SetTextColor(muted[0], muted[1], muted[2])
				pdf.SetX(pdf.GetX() + 12)
				pdf.MultiCell(0, 5, text(e.Notes), "", "L", false)
			}
		}
	}

	return pdf.OutputFileAndClose(path)
}

// todayLabel is when the document was generated, with the month's name in
// the user's language: "30 November 2026", "30 novembro 2026".
func todayLabel() string {
	now := time.Now()
	return fmt.Sprintf("%02d %s %d", now.Day(), tasks.MonthLabel(now.Month()), now.Year())
}

// capitalize uppercases the first letter of s (month names are lowercase in
// pt, and the locales' month names all start with an ASCII letter).
func capitalize(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
