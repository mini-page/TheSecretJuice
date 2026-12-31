package scanner

import "time"

// Severity ranks individual threat findings.
type Severity string

const (
	SevCritical Severity = "CRITICAL"
	SevHigh     Severity = "HIGH"
	SevMedium   Severity = "MEDIUM"
	SevLow      Severity = "LOW"
	SevInfo     Severity = "INFO"
)

func severityRank(s Severity) int {
	switch s {
	case SevCritical:
		return 5
	case SevHigh:
		return 4
	case SevMedium:
		return 3
	case SevLow:
		return 2
	default:
		return 1
	}
}

func severityPoints(s Severity) int {
	switch s {
	case SevCritical:
		return 40
	case SevHigh:
		return 24
	case SevMedium:
		return 12
	case SevLow:
		return 5
	default:
		return 0
	}
}

// FileHashes holds standard cryptographic digests.
type FileHashes struct {
	MD5    string `json:"md5"`
	SHA1   string `json:"sha1"`
	SHA256 string `json:"sha256"`
}

// Finding represents one concrete heuristic or structural observation.
type Finding struct {
	RuleID         string   `json:"rule_id"`
	Severity       Severity `json:"severity"`
	Category       string   `json:"category"`
	Title          string   `json:"title"`
	Location       string   `json:"location,omitempty"`
	Evidence       string   `json:"evidence,omitempty"`
	Explanation    string   `json:"explanation"`
	Recommendation string   `json:"recommendation"`
}

// IOCSet collects extracted Indicators of Compromise.
type IOCSet struct {
	URLs    []string `json:"urls,omitempty"`
	Domains []string `json:"domains,omitempty"`
	IPs     []string `json:"ips,omitempty"`
	Emails  []string `json:"emails,omitempty"`
	LOLBins []string `json:"lolbins,omitempty"`
	Paths   []string `json:"paths,omitempty"`
}

// StructureNode summarizes embedded files, streams, macros, or PE sections.
type StructureNode struct {
	Path    string `json:"path"`
	Kind    string `json:"kind"`
	Size    int64  `json:"size,omitempty"`
	Entropy float64 `json:"entropy,omitempty"`
	Flag    string `json:"flag,omitempty"`
}

// ScanReport is the full structured threat report for one file.
type ScanReport struct {
	FilePath      string            `json:"file_path"`
	FileName      string            `json:"file_name"`
	FileSize      int64             `json:"file_size"`
	DeclaredExt   string            `json:"declared_ext"`
	DetectedType  string            `json:"detected_type"`
	TypeCategory  string            `json:"type_category"` // pdf | ooxml | ole2 | rtf | archive | script | markup | email | binary | image | text
	TypeMismatch  bool              `json:"type_mismatch"`
	Hashes        FileHashes        `json:"hashes"`
	Entropy       float64           `json:"entropy"`
	Score         int               `json:"score"`
	Verdict       string            `json:"verdict"` // CLEAN | LOW RISK | SUSPICIOUS | HIGH RISK | MALICIOUS
	Confidence    string            `json:"confidence"`
	Metadata      map[string]string `json:"metadata,omitempty"`
	Findings      []Finding         `json:"findings"`
	IOCs          IOCSet            `json:"iocs"`
	Structure     []StructureNode   `json:"structure,omitempty"`
	DurationMs    float64           `json:"duration_ms"`
	Deep          bool              `json:"deep"`
	ScannedAt     time.Time         `json:"scanned_at"`
	Error         string            `json:"error,omitempty"`
}

// BatchReport aggregates reports from scanning a directory.
type BatchReport struct {
	TargetDir  string       `json:"target_dir"`
	TotalFiles int          `json:"total_files"`
	Clean      int          `json:"clean"`
	LowRisk    int          `json:"low_risk"`
	Suspicious int          `json:"suspicious"`
	HighRisk   int          `json:"high_risk"`
	Malicious  int          `json:"malicious"`
	Errors     int          `json:"errors"`
	DurationMs float64      `json:"duration_ms"`
	Reports    []ScanReport `json:"reports"`
}

// Options tunes scanner behavior.
type Options struct {
	Deep      bool
	Recursive bool
	MaxBytes  int64
}

// DefaultOptions returns safe defaults (64 MB per file).
func DefaultOptions() Options {
	return Options{
		Deep:     true,
		MaxBytes: 64 * 1024 * 1024,
	}
}
