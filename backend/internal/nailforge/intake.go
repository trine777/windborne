package nailforge

import (
	"path"
	"regexp"
	"strings"
	"time"
)

// attachmentTextCap bounds the extracted text stored + injected per text
// attachment (forge-0008 §A): generous but keeps the forge prompt bounded.
const attachmentTextCap = 20000

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

func isUUID(s string) bool { return uuidPattern.MatchString(s) }

// ---- A. attachments (forge-0008 §A) ----

// Attachment kind closed set: text content is extracted and fed to the
// pipeline; binary (pdf/image) is metadata-only -- the LLM does not read
// it, and the nail provenance marks it as a non-machine-read user source.
const (
	AttachmentKindText   = "text"
	AttachmentKindBinary = "binary"
)

// attachmentTextTypes are the content types whose body is extracted at
// upload time and injected into the forge prompts as user-brought ore.
var attachmentTextTypes = map[string]bool{
	"text/markdown":    true,
	"text/plain":       true,
	"text/csv":         true,
	"application/json": true,
}

// attachmentBinaryTypes are accepted but recorded metadata-only.
var attachmentBinaryTypes = map[string]bool{
	"application/pdf": true,
	"image/png":       true,
	"image/jpeg":      true,
	"image/webp":      true,
	"image/gif":       true,
}

// AttachmentKindFor returns the storage kind for a content type, and false
// when the type is outside the accepted white-list.
func AttachmentKindFor(contentType string) (string, bool) {
	ct := normalizeContentType(contentType)
	if attachmentTextTypes[ct] {
		return AttachmentKindText, true
	}
	if attachmentBinaryTypes[ct] {
		return AttachmentKindBinary, true
	}
	return "", false
}

func normalizeContentType(ct string) string {
	if i := strings.IndexByte(ct, ';'); i >= 0 {
		ct = ct[:i]
	}
	return strings.ToLower(strings.TrimSpace(ct))
}

// Attachment is one forge_attachments row. Ownership is account_id; ForgeID
// is empty until POST /v1/forge binds the draft to a job.
type Attachment struct {
	ID            string    `json:"id"`
	DraftID       string    `json:"draft_id"`
	AccountID     string    `json:"-"`
	ForgeID       string    `json:"forge_id,omitempty"`
	Filename      string    `json:"filename"`
	ContentType   string    `json:"content_type"`
	SizeBytes     int64     `json:"size_bytes"`
	ObjectKey     string    `json:"-"`
	Kind          string    `json:"kind"`
	ExtractedText string    `json:"-"`
	CreatedAt     time.Time `json:"created_at"`
}

// AttachmentObjectKey is the per-forge namespaced object key
// (forge_attachments/<draft_id>/<id>__<sanitized filename>).
func AttachmentObjectKey(draftID, id, filename string) string {
	return "forge_attachments/" + draftID + "/" + id + "__" + sanitizeFilename(filename)
}

// sanitizeFilename keeps a safe basename for the object key: strip any
// path, keep ascii word chars, dot and dash, fold the rest to '_'.
func sanitizeFilename(name string) string {
	name = path.Base(strings.TrimSpace(name))
	if name == "" || name == "." || name == "/" {
		name = "file"
	}
	var b strings.Builder
	for _, c := range name {
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9',
			c == '.', c == '-', c == '_':
			b.WriteRune(c)
		default:
			b.WriteByte('_')
		}
	}
	out := strings.Trim(b.String(), "_")
	if out == "" {
		out = "file"
	}
	if len([]rune(out)) > 80 {
		out = string([]rune(out)[:80])
	}
	return out
}

// ---- B. clarify turns (forge-0008 §B) ----

// Clarify-turn status closed set.
const (
	ClarifyPending  = "pending"
	ClarifyAnswered = "answered"
	ClarifySkipped  = "skipped"
	ClarifyExpired  = "expired"
)

// ClarifyTurn is one forge_clarify_turns row: a worker-raised set of intent
// clarification questions awaiting the owner's answer before charged forging
// proceeds (forge-0008 §B). The decomposition selection gate is NOT a clarify
// turn -- it rides forge_jobs.decomposition jsonb directly (§13.4), so this
// struct stays a pure intent-clarification row.
type ClarifyTurn struct {
	ID         string     `json:"id"`
	ForgeID    string     `json:"forge_id"`
	TurnSeq    int        `json:"turn_seq"`
	Questions  []string   `json:"questions"`
	Answer     string     `json:"answer,omitempty"`
	Status     string     `json:"status"`
	CreatedAt  time.Time  `json:"created_at"`
	AnsweredAt *time.Time `json:"answered_at,omitempty"`
}
