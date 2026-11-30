package models

import (
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5/pgtype/zeronull"
)

type Skill struct {
	URI        string          `db:"uri"`
	Owner      string          `db:"owner"`
	Visibility string          `db:"visibility"`
	Requested  zeronull.Text   `db:"requested"`
	Status     string          `db:"status"`
	Listed     bool            `db:"listed"`
	Successor  zeronull.Text   `db:"successor"`
	Overrides  json.RawMessage `db:"overrides"`
}

type Listing struct {
	Skill
	Stable      string   `db:"stable"`
	Description string   `db:"description"`
	Domain      string   `db:"domain"`
	Tags        []string `db:"tags"`
}

type Version struct {
	SkillURI   string          `db:"skill_uri"`
	ID         string          `db:"id"`
	Label      zeronull.Text   `db:"label"`
	State      string          `db:"state"`
	Source     json.RawMessage `db:"source"`
	Annotation json.RawMessage `db:"annotation"`
	CreatedBy  string          `db:"created_by"`
	CreatedAt  time.Time       `db:"created_at"`
}

type Pending struct {
	SkillURI   string    `db:"skill_uri"`
	ID         string    `db:"id"`
	Visibility string    `db:"visibility"`
	CreatedAt  time.Time `db:"created_at"`
}

type File struct {
	Path   string `db:"path"`
	Digest string `db:"digest"`
	Size   int64  `db:"size"`
}

type Blob struct {
	Owner  string `db:"owner"`
	Digest string `db:"digest"`
}

type Channel struct {
	Name      string `db:"name"`
	VersionID string `db:"version_id"`
}

type Source struct {
	ID        int64                `db:"id"`
	Repo      string               `db:"repo"`
	Ref       string               `db:"ref"`
	Path      string               `db:"path"`
	Namespace string               `db:"namespace"`
	Channel   string               `db:"channel"`
	Head      zeronull.Text        `db:"head"`
	Error     zeronull.Text        `db:"error"`
	SyncedAt  zeronull.Timestamptz `db:"synced_at"`
}

type Grant struct {
	Prefix    string `db:"prefix"`
	Principal string `db:"principal"`
	Role      string `db:"role"`
}

type Policy struct {
	Prefix string `db:"prefix"`
	Review string `db:"review"`
}

type Review struct {
	ID        int64           `db:"id"`
	SkillURI  string          `db:"skill_uri"`
	VersionID zeronull.Text   `db:"version_id"`
	Kind      string          `db:"kind"`
	Verdict   string          `db:"verdict"`
	Detail    json.RawMessage `db:"detail"`
	Actor     string          `db:"actor"`
	At        time.Time       `db:"at"`
}

type Event struct {
	ID        int64           `db:"id"`
	At        time.Time       `db:"at"`
	Actor     string          `db:"actor"`
	Action    string          `db:"action"`
	SkillURI  zeronull.Text   `db:"skill_uri"`
	VersionID zeronull.Text   `db:"version_id"`
	Detail    json.RawMessage `db:"detail"`
}

type Entry struct {
	SkillURI    string   `db:"skill_uri"`
	VersionID   string   `db:"version_id"`
	Description string   `db:"description"`
	Headings    string   `db:"headings"`
	Triggers    string   `db:"triggers"`
	Summary     string   `db:"summary"`
	Body        string   `db:"body"`
	Domain      string   `db:"domain"`
	Tags        []string `db:"tags"`
	Requires    []string `db:"requires"`
	Questions   []string `db:"questions"`
	OS          []string `db:"os"`
	Commands    []string `db:"commands"`
}
