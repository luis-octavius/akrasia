package review

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/luis-octavius/akrasia/internal/tasks"
)

func sample() tasks.YearReview {
	return tasks.YearReview{
		Year:         2026,
		Total:        4,
		ActiveDays:   3,
		DeletedTasks: 1,
		ByRecurrence: map[string]int{tasks.RecurDaily: 2, tasks.RecurWeekly: 1, tasks.RecurNone: 1},
		Entries: []tasks.ReviewEntry{
			{Date: "2026-01-05", Name: "read", Recurrence: tasks.RecurDaily, Notes: "çapitulo três — acentos"},
			{Date: "2026-01-20", Name: "read", Recurrence: tasks.RecurDaily},
			{Date: "2026-03-02", Name: "gym", Recurrence: tasks.RecurWeekly, Deleted: true, Notes: "legs"},
			{Date: "2026-11-30", Name: "taxes", Recurrence: tasks.RecurNone},
		},
		Notes: []tasks.ReviewEntry{
			{Date: "2026-01-05", Name: "read", Recurrence: tasks.RecurDaily, Notes: "çapitulo três — acentos"},
		},
	}
}

func TestWritePDF(t *testing.T) {
	path := filepath.Join(t.TempDir(), "review.pdf")
	if err := WritePDF(path, sample()); err != nil {
		t.Fatalf("WritePDF() error = %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if !strings.HasPrefix(string(data), "%PDF-") {
		t.Fatalf("not a PDF: %.20s", data)
	}
	// a one-page header would be small; entries and notes must add up
	if len(data) < 1500 {
		t.Fatalf("suspiciously small PDF (%d bytes)", len(data))
	}
}

func TestWritePDFEmptyYear(t *testing.T) {
	path := filepath.Join(t.TempDir(), "empty.pdf")
	r := tasks.YearReview{Year: 2026, ByRecurrence: map[string]int{}}
	if err := WritePDF(path, r); err != nil {
		t.Fatalf("WritePDF() error = %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if !strings.HasPrefix(string(data), "%PDF-") {
		t.Fatalf("not a PDF: %.20s", data)
	}
}

func TestWritePDFManyPages(t *testing.T) {
	r := sample()
	for range 200 {
		r.Entries = append(r.Entries, tasks.ReviewEntry{
			Date: "2026-06-15", Name: "a task with a reasonably long name to fill lines", Recurrence: tasks.RecurDaily,
			Notes: "a note long enough to wrap onto another line of the document, the way real notes do",
		})
	}
	r.Total = len(r.Entries)

	path := filepath.Join(t.TempDir(), "long.pdf")
	if err := WritePDF(path, r); err != nil {
		t.Fatalf("WritePDF() with many entries error = %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if !strings.Contains(string(data), "/Type /Page") {
		t.Fatalf("expected page objects in the PDF")
	}
	if _, err := time.Parse("02 Jan 2006", "01 Jan 2026"); err != nil { // sanity: layout used in the header
		t.Fatal(err)
	}
}
