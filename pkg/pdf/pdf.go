package pdf

import (
	"fmt"
	"io"
	"time"

	"github.com/jung-kurt/gofpdf"
)

// Batch и Check — минимальные DTO, чтобы пакет не зависел напрямую от storage
type Check struct {
	Link   string
	Status string
}

type Batch struct {
	ID        int
	Timestamp time.Time
	Checks    []Check
}

// Generate генерирует PDF и пишет результат в w
func Generate(w io.Writer, batches []Batch) error {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()

	pdf.SetFont("Helvetica", "B", 16)
	pdf.Cell(40, 10, "Link Check Report")
	pdf.Ln(12)

	pdf.SetFont("Helvetica", "", 12)
	for _, batch := range batches {
		pdf.SetFont("Helvetica", "B", 12)
		pdf.Cell(0, 6, fmt.Sprintf("Batch #%d (%s)", batch.ID, batch.Timestamp.Format("2006-01-02 15:04:05")))
		pdf.Ln(8)

		pdf.SetFont("Helvetica", "", 10)
		for _, check := range batch.Checks {
			status := "Available"
			if check.Status == "not available" {
				status = "Not Available"
			}
			pdf.Cell(0, 6, fmt.Sprintf(" %s - %s", check.Link, status))
			pdf.Ln(6)
		}
		pdf.Ln(4)
	}

	if err := pdf.Output(w); err != nil {
		return err
	}
	return nil
}
