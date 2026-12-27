package workflow

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

// Delivery describes publication parameters. Only the second pass, with
// public render evidence, can verify a native review.
type Delivery struct {
	Kind      string `json:"kind"`
	Attention string `json:"attention"`
	Expect    string `json:"expect,omitempty"`
	Verified  bool   `json:"verified"`
}

type frozenReview struct {
	Mode         string
	Fingerprint  string
	ReportSHA256 string
	PatchSHA256  string
	Paths        []string
}

type deliveryEvidence struct {
	Fingerprint string
	Receipt     struct {
		Document struct {
			ID       string
			Revision int
		}
		ReviewRequest *struct {
			ID, Kind, DocumentID string
			DocumentRevision     int
		}
	}
	Render struct {
		Document struct {
			ID, Kind, Attention string
			Revision            int
		}
		ChangeReview struct {
			SchemaVersion int
			Warnings      []string
			Files         []nativeFile
		}
	}
}

// Reject ambiguous input and keep source material and paths out of diagnostics.
func readDeliveryJSON(path string, dst any) error {
	data, err := readBoundedRegularFile(path, 32<<20)
	if err != nil || !utf8.Valid(data) || uniqueJSONValue(json.NewDecoder(bytes.NewReader(data)), 0, true) != nil || decodeStrictJSON(data, dst) != nil {
		return errors.New("invalid or unreadable delivery JSON")
	}
	return nil
}

func ValidateDelivery(frozenPath, reportPath, evidencePath string) (Delivery, error) {
	var f frozenReview
	if err := readDeliveryJSON(frozenPath, &f); err != nil {
		return Delivery{}, err
	}
	result := Delivery{Kind: "change-review", Attention: "none"}
	switch f.Mode {
	case "progress":
		if evidencePath != "" {
			return Delivery{}, errors.New("general progress has no native review postcondition")
		}
		return Delivery{Kind: "progress", Attention: "none"}, nil
	case "factory-report":
	case "human-review", "implementation-approval":
		result.Attention = "approval"
		result.Expect = "change-decision"
	default:
		return Delivery{}, errors.New("unknown delivery mode")
	}
	data, err := readBoundedRegularFile(reportPath, 16<<20)
	if err != nil || !utf8.Valid(data) || fmt.Sprintf("%x", sha256.Sum256(data)) != f.ReportSHA256 || !fingerprintPattern.MatchString(f.Fingerprint) {
		return Delivery{}, errors.New("invalid source fingerprint or changed review document")
	}
	patch, err := canonicalDiff(string(data))
	if err != nil {
		return Delivery{}, err
	}
	if fmt.Sprintf("%x", sha256.Sum256([]byte(patch))) != f.PatchSHA256 {
		return Delivery{}, errors.New("diff differs from frozen patch")
	}
	files, err := reviewFiles(patch, f.Paths)
	if err != nil {
		return Delivery{}, err
	}
	if evidencePath == "" {
		return result, nil
	}
	var e deliveryEvidence
	if err := readDeliveryJSON(evidencePath, &e); err != nil {
		return Delivery{}, err
	}
	receipt, doc := e.Receipt.Document, e.Render.Document
	if e.Fingerprint != f.Fingerprint || strings.TrimSpace(doc.ID) == "" || doc.Revision < 1 || receipt.ID != doc.ID || receipt.Revision != doc.Revision || doc.Kind != result.Kind || doc.Attention != result.Attention {
		return Delivery{}, errors.New("source, document revision, kind or attention mismatch")
	}
	req := e.Receipt.ReviewRequest
	if (req != nil) != (result.Expect != "") || req != nil && (strings.TrimSpace(req.ID) == "" || req.Kind != result.Expect || req.DocumentID != doc.ID || req.DocumentRevision != doc.Revision) {
		return Delivery{}, errors.New("unexpected, missing or mismatched change decision request")
	}
	model := e.Render.ChangeReview
	if model.SchemaVersion != 1 || model.Warnings == nil || len(model.Warnings) > 0 {
		return Delivery{}, fmt.Errorf("missing native model or parser diagnostics, %d warnings (inspect limits)", len(model.Warnings))
	}
	if err := compareNative(files, model.Files); err != nil {
		return Delivery{}, err
	}
	result.Verified = true
	return result, nil
}

var (
	fingerprintPattern = regexp.MustCompile("^[0-9a-f]{64}$")
	diffOpening        = regexp.MustCompile("(?m)^ {0,3}(`{3,})diff[ \\t]*\\r?\\n")
	diffClosing        = regexp.MustCompile("(?m)^ {0,3}(`{3,})[ \\t]*\\r?$")
)

func canonicalDiff(report string) (string, error) {
	m := diffOpening.FindStringSubmatchIndex(report)
	if m == nil {
		return "", errors.New("expected exactly one native diff fence")
	}
	rest := report[m[1]:]
	for _, end := range diffClosing.FindAllStringSubmatchIndex(rest, -1) {
		if end[3]-end[2] >= m[3]-m[2] {
			if diffOpening.MatchString(rest[end[1]:]) {
				return "", errors.New("expected exactly one native diff fence")
			}
			return rest[:end[0]], nil
		}
	}
	return "", errors.New("unclosed native diff fence")
}
