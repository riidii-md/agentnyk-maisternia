package workflow

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Compare Desk's structured model with the Git payload independently of
// the Markdown renderer. Metadata-only changes still occupy an inventory row.
type nativeFile struct {
	Path, PreviousPath, Status string
	Hunks                      []nativeHunk
}

type nativeHunk struct {
	ID, Header                             string
	OldStart, OldLines, NewStart, NewLines int
	Lines                                  []struct {
		Kind, Text       string
		OldLine, NewLine *int
	}
}

type patchFile struct {
	path, previous, status string
	hunks                  [][]string
}

func reviewFiles(patch string, paths []string) ([]patchFile, error) {
	invalid := errors.New("Git patch does not match the frozen file inventory")
	if len(paths) == 0 || len(paths) > 256 || !strings.HasPrefix(patch, "diff --git a/") {
		return nil, invalid
	}
	files := make([]patchFile, 0, len(paths))
	var file *patchFile
	var hunks int
	for i, raw := range strings.Split(strings.TrimSuffix(patch, "\n"), "\n") {
		line := strings.TrimSuffix(raw, "\r")
		if i >= 50000 || len(line) > 16<<10 {
			return nil, errors.New("native diff line limit exceeded")
		}
		switch {
		case strings.HasPrefix(line, "diff --git "):
			if len(files) >= len(paths) {
				return nil, invalid
			}
			path := paths[len(files)]
			prefix, ok := strings.CutSuffix(line, " b/"+path)
			previous, git := strings.CutPrefix(prefix, "diff --git a/")
			if !ok || !git || path == "" || previous == "" || utf8.RuneCountInString(path) > 1024 || utf8.RuneCountInString(previous) > 1024 {
				return nil, invalid
			}
			files = append(files, patchFile{path: path, status: "modified"})
			file = &files[len(files)-1]
			if previous != path {
				file.previous = previous
				file.status = "renamed"
			}
		case strings.HasPrefix(line, "@@ "):
			hunks++
			if hunks > 2048 {
				return nil, errors.New("native diff hunk limit exceeded")
			}
			file.hunks = append(file.hunks, []string{line})
		case len(file.hunks) > 0:
			if line != "\\ No newline at end of file" {
				last := len(file.hunks) - 1
				file.hunks[last] = append(file.hunks[last], line)
			}
		case strings.HasPrefix(line, "new file mode "), line == "--- /dev/null":
			file.status = "added"
		case strings.HasPrefix(line, "deleted file mode "), line == "+++ /dev/null":
			file.status = "deleted"
		}
	}
	if len(files) != len(paths) {
		return nil, invalid
	}
	return files, nil
}

func compareNative(files []patchFile, rendered []nativeFile) error {
	if len(files) != len(rendered) {
		return fmt.Errorf("native file count %d, expected %d", len(rendered), len(files))
	}
	for i, f := range files {
		r := rendered[i]
		if r.Path != f.path || r.PreviousPath != f.previous || r.Status != f.status || r.Hunks == nil || len(r.Hunks) != len(f.hunks) {
			return fmt.Errorf("native file or hunk coverage mismatch at file %d", i+1)
		}
		for j, hunk := range f.hunks {
			if !r.Hunks[j].matches(hunk) {
				return fmt.Errorf("native diff mismatch at file %d hunk %d", i+1, j+1)
			}
		}
	}
	return nil
}

var hunkHeader = regexp.MustCompile(`^@@ -([0-9]+)(?:,([0-9]+))? \+([0-9]+)(?:,([0-9]+))? @@`)

func (h nativeHunk) matches(source []string) bool {
	if h.ID == "" || h.Header != source[0] || len(h.Lines) == 0 || len(h.Lines) != len(source)-1 {
		return false
	}
	fields := hunkHeader.FindStringSubmatch(h.Header)
	if fields == nil {
		return false
	}
	for i, n := range []int{h.OldStart, h.OldLines, h.NewStart, h.NewLines} {
		value := fields[i+1]
		if value == "" {
			value = "1"
		}
		if strconv.Itoa(n) != value {
			return false
		}
	}
	old, next := h.OldStart, h.NewStart
	for i, line := range h.Lines {
		raw := source[i+1]
		if raw == "" || raw[1:] != line.Text {
			return false
		}
		marker := raw[0]
		if (marker != ' ' || line.Kind != "context") && (marker != '+' || line.Kind != "addition") && (marker != '-' || line.Kind != "deletion") {
			return false
		}
		if marker != '+' {
			if line.OldLine == nil || *line.OldLine != old {
				return false
			}
			old++
		} else if line.OldLine != nil {
			return false
		}
		if marker != '-' {
			if line.NewLine == nil || *line.NewLine != next {
				return false
			}
			next++
		} else if line.NewLine != nil {
			return false
		}
	}
	return old-h.OldStart == h.OldLines && next-h.NewStart == h.NewLines
}
