package services

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"testing"
)

// updateGolden rewrites the committed render fixtures. Run it only after
// reviewing the new output by hand.
var updateGolden = flag.Bool("update", false, "rewrite golden render fixtures")

// goldenDir is relative to the repository root.
const goldenDir = "internal/database/services/testdata/golden"

// PDF writers emit objects in map order, so raw bytes and object numbers are
// not stable between two renders. The stream payloads are: they hold the laid
// out text, fonts and images. Comparing a digest of every stream payload (order
// insensitive) plus the page count therefore detects real layout changes
// without being fooled by object renumbering or timestamps in the info dict.
var (
	pdfStream = regexp.MustCompile("(?s)stream\r?\n(.*?)\r?\nendstream")
	pdfPages  = regexp.MustCompile(`/Count (\d+)`)
)

func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot resolve the path of this test file")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", ".."))
}

func readAll(t *testing.T, r io.Reader) []byte {
	t.Helper()
	b, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("reading rendered document: %v", err)
	}
	return b
}

// canonicalPDF reduces a PDF to a stable signature of its rendered content.
func canonicalPDF(b []byte) []byte {
	streams := pdfStream.FindAllSubmatch(b, -1)
	sums := make([]string, 0, len(streams)+1)
	for _, stream := range streams {
		sums = append(sums, digest(stream[1]))
	}
	sort.Strings(sums)
	if pages := pdfPages.FindSubmatch(b); pages != nil {
		sums = append(sums, "pages:"+string(pages[1]))
	}
	return []byte(strings.Join(sums, ","))
}

func digest(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func goldenExcuse() []ExcuseData {
	first := ExcuseData{
		StudentName:    "Max Mustermann",
		StudentID:      123456,
		DateRange:      "12.05.2026 - 14.05.2026",
		StartTime:      "07:50",
		EndTime:        "13:00",
		Reason:         "Krankheit",
		City:           "Musterstadt",
		SubmissionDate: "12.05.2026",
		ReferenceID:    "REF-1234",
		Guardian:       "Erika Mustermann",
	}
	second := first
	second.StudentName = "Erika Musterfrau"
	second.StudentID = 654321
	second.DateRange = "15.05.2026"
	return []ExcuseData{first, second}
}

func goldenRenderItems(th Theme) []RenderItem {
	return []RenderItem{
		{DayIndex: 0, StartH: 7, StartM: 50, EndH: 9, EndM: 20, Color: th.RegularBg, TextColor: th.RegularText,
			Title: "M", Room: "A101", Teacher: "SCHM", Status: "REGULAR"},
		{DayIndex: 0, StartH: 9, StartM: 40, EndH: 11, EndM: 10, Color: th.SubstitutionBg, TextColor: th.SubstitutionText,
			Title: "E", Room: "B202", Teacher: "MEIE", Status: "SUBSTITUTION", SubstitutionText: "Raumänderung"},
		{DayIndex: 1, StartH: 11, StartM: 25, EndH: 12, EndM: 55, Color: th.CancelledBg, TextColor: th.CancelledText,
			Title: "D", Status: "CANCELLED", Footer: "Entfall"},
		{DayIndex: 2, StartH: 7, StartM: 50, EndH: 9, EndM: 20, Color: th.ExamBg, TextColor: th.ExamText,
			Title: "Klausur", Subtitle: "Mathematik", Status: "EXAM"},
		{DayIndex: 3, StartH: 13, StartM: 45, EndH: 15, EndM: 15, Color: th.OfficeHourBg, TextColor: th.OfficeHourText,
			Title: "Sprechstunde", Status: "OFFICE_HOUR"},
	}
}

func renderGoldenArtifacts(t *testing.T) map[string][]byte {
	t.Helper()

	artifacts := make(map[string][]byte)

	excuses := goldenExcuse()
	pdf := NewPDFRenderer()

	artifacts["excuse.pdf"] = readAll(t, mustRender(t, func() (io.Reader, error) { return pdf.RenderExcuse(excuses[0]) }))
	artifacts["excuse-list.pdf"] = readAll(t, mustRender(t, func() (io.Reader, error) { return pdf.RenderExcuseList(excuses) }))

	for _, themeID := range []string{"nord", "dracula", "catppuccin_mocha"} {
		theme, err := LoadTheme(themeID)
		if err != nil {
			t.Fatalf("loading theme %q: %v", themeID, err)
		}
		cfg := DefaultRenderConfig()
		cfg.Theme = theme
		renderer := NewCanvasRenderer(cfg, goldenRenderItems(theme))
		artifacts[fmt.Sprintf("schedule-%s.png", themeID)] = readAll(t, mustRender(t, renderer.Draw))
	}

	return artifacts
}

func mustRender(t *testing.T, render func() (io.Reader, error)) io.Reader {
	t.Helper()
	r, err := render()
	if err != nil {
		t.Fatalf("rendering: %v", err)
	}
	return r
}

// TestRenderGolden renders the PDF and timetable-image documents and compares
// them with the committed fixtures. It guards dependency upgrades of the PDF
// and canvas stacks against silent layout regressions.
//
//	go test -run TestRenderGolden ./internal/database/services              # compare
//	RENDER_GOLDEN=1 go test -run TestRenderGolden ./internal/database/services -update  # re-bless
func TestRenderGolden(t *testing.T) {
	if os.Getenv("RENDER_GOLDEN") == "" && !*updateGolden {
		t.Skip("skipping render golden test; set RENDER_GOLDEN=1 or pass -update")
	}

	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getting working directory: %v", err)
	}
	if err := os.Chdir(repoRoot(t)); err != nil {
		t.Fatalf("changing to repository root: %v", err)
	}
	defer func() {
		if err := os.Chdir(wd); err != nil {
			t.Fatalf("restoring working directory: %v", err)
		}
	}()

	artifacts := renderGoldenArtifacts(t)

	// Rendering must be deterministic before it can be compared with a fixture.
	second := renderGoldenArtifacts(t)
	for name, first := range artifacts {
		if !bytes.Equal(normalize(first), normalize(second[name])) {
			t.Fatalf("%s renders differently on a second run in the same process", name)
		}
	}

	if *updateGolden {
		for name, content := range artifacts {
			path := filepath.Join(goldenDir, name)
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatalf("creating golden directory: %v", err)
			}
			if err := os.WriteFile(path, content, 0o644); err != nil {
				t.Fatalf("writing %s: %v", path, err)
			}
			t.Logf("wrote %s (%s)", path, digest(content))
		}
		return
	}

	for name, content := range artifacts {
		if strings.HasSuffix(name, ".pdf") {
			sig := string(canonicalPDF(content))
			if !strings.Contains(sig, "pages:") || len(sig) < 65 {
				t.Fatalf("%s produced a degenerate content signature %q; the golden comparison would be meaningless", name, sig)
			}
		}
		path := filepath.Join(goldenDir, name)
		want, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("reading golden %s: %v (run with -update to create it)", path, err)
		}
		if bytes.Equal(normalize(want), normalize(content)) {
			continue
		}
		actualDir := filepath.Join(os.TempDir(), "proximalectio-golden")
		if err := os.MkdirAll(actualDir, 0o755); err != nil {
			t.Fatalf("creating %s: %v", actualDir, err)
		}
		actualPath := filepath.Join(actualDir, name)
		if err := os.WriteFile(actualPath, content, 0o644); err != nil {
			t.Logf("could not write %s: %v", actualPath, err)
		}
		t.Errorf("%s changed with the current dependencies: golden %s (%d bytes), got %s (%d bytes); compare %s with %s",
			path, digest(normalize(want)), len(want), digest(normalize(content)), len(content), path, actualPath)
	}
}

func normalize(b []byte) []byte {
	if bytes.HasPrefix(b, []byte("%PDF")) {
		return canonicalPDF(b)
	}
	return b
}
