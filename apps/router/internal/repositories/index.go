package repositories

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/go-ego/gse"
	"github.com/kljensen/snowball/english"
	"golang.org/x/text/unicode/norm"
	_ "modernc.org/sqlite"

	"github.com/opendesign-os/skillroute/libs/go/skill"
)

const (
	share    = 0.05
	floor    = 100
	trigrams = 64
	schema   = `
CREATE VIRTUAL TABLE lexicon USING fts5(uri UNINDEXED, name, description, triggers, headings, summary, tags, questions);
CREATE VIRTUAL TABLE vocab USING fts5vocab(lexicon, 'row');
CREATE VIRTUAL TABLE grams USING fts5(uri UNINDEXED, text, tokenize='trigram');
`
)

var (
	latinPattern = regexp.MustCompile(`[A-Za-z][A-Za-z0-9_+.-]*`)
	wordPattern  = regexp.MustCompile(`^[a-z]+$`)
	hanPattern   = regexp.MustCompile(`\p{Han}+`)
)

type Document struct {
	URI         string
	Version     string
	Owner       string
	Visibility  string
	Description string
	Headings    string
	Triggers    string
	Summary     string
	Tags        []string
	Questions   []string
	Requires    []string
	OS          []string
	Commands    []string
}

type Index struct {
	db        *sql.DB
	dir       string
	segmenter gse.Segmenter
	mu        sync.RWMutex
	documents map[string]Document
	rows      map[string]int64
	common    map[string]int64
	next      int64
}

func OpenIndex() (*Index, error) {
	dir, err := os.MkdirTemp("", "router-index-")
	if err != nil {
		return nil, err
	}
	path := filepath.ToSlash(filepath.Join(dir, "index.db"))
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=journal_mode(WAL)&_pragma=synchronous(OFF)&_pragma=busy_timeout(5000)")
	if err == nil {
		_, err = db.Exec(schema)
	}
	x := &Index{db: db, dir: dir, documents: map[string]Document{}, rows: map[string]int64{}, common: map[string]int64{}}
	if err == nil {
		err = errors.Join(x.segmenter.LoadDictEmbed("zh"), x.segmenter.LoadStopEmbed())
	}
	if err != nil {
		return nil, errors.Join(fmt.Errorf("创建本地索引失败：%w", err), x.Close())
	}
	return x, nil
}

func (x *Index) Close() error {
	var err error
	if x.db != nil {
		err = x.db.Close()
	}
	return errors.Join(err, os.RemoveAll(x.dir))
}

func (x *Index) Terms(text string) []string {
	text = norm.NFKC.String(text)
	var words []string
	for _, word := range latinPattern.FindAllString(text, -1) {
		word = strings.ToLower(strings.TrimRight(word, ".-_"))
		if len(word) < 2 || english.IsStopWord(word) {
			continue
		}
		if wordPattern.MatchString(word) {
			word = english.Stem(word, false)
		}
		words = append(words, word)
	}
	for _, run := range hanPattern.FindAllString(text, -1) {
		for _, word := range x.segmenter.CutSearch(run, true) {
			if utf8.RuneCountInString(word) > 1 && !x.segmenter.IsStop(word) {
				words = append(words, word)
			}
		}
	}
	return words
}

func (x *Index) Document(uri string) (Document, bool) {
	x.mu.RLock()
	defer x.mu.RUnlock()
	d, ok := x.documents[uri]
	return d, ok
}

func (x *Index) Size() int {
	x.mu.RLock()
	defer x.mu.RUnlock()
	return len(x.documents)
}

func (x *Index) Apply(put []Document, remove []string) error {
	x.mu.Lock()
	defer x.mu.Unlock()
	tx, err := x.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	rows := map[string]int64{}
	for _, uri := range remove {
		if err := x.delete(tx, uri); err != nil {
			return err
		}
	}
	next := x.next
	for _, d := range put {
		if err := x.delete(tx, d.URI); err != nil {
			return err
		}
		next++
		name := skill.Name(d.URI)
		tags, questions := strings.Join(d.Tags, "\n"), strings.Join(d.Questions, "\n")
		if _, err := tx.Exec(`INSERT INTO lexicon (rowid, uri, name, description, triggers, headings, summary, tags, questions) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			next, d.URI, x.join(name), x.join(d.Description), x.join(d.Triggers), x.join(d.Headings), x.join(d.Summary), x.join(tags), x.join(questions)); err != nil {
			return err
		}
		if _, err := tx.Exec(`INSERT INTO grams (rowid, uri, text) VALUES (?, ?, ?)`, next, d.URI, strings.Join([]string{name, d.Description, d.Triggers, tags, questions}, "\n")); err != nil {
			return err
		}
		rows[d.URI] = next
	}
	common, err := frequent(tx)
	if err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	for _, uri := range remove {
		delete(x.rows, uri)
		delete(x.documents, uri)
	}
	for _, d := range put {
		d.Description, d.Headings, d.Triggers, d.Summary, d.Tags, d.Questions = "", "", "", "", nil, nil
		x.documents[d.URI], x.rows[d.URI] = d, rows[d.URI]
	}
	x.next, x.common = next, common
	return nil
}

func (x *Index) delete(tx *sql.Tx, uri string) error {
	row, ok := x.rows[uri]
	if !ok {
		return nil
	}
	if _, err := tx.Exec(`DELETE FROM lexicon WHERE rowid = ?`, row); err != nil {
		return err
	}
	_, err := tx.Exec(`DELETE FROM grams WHERE rowid = ?`, row)
	return err
}

func (x *Index) join(text string) string {
	seen := map[string]bool{}
	var words []string
	for _, word := range x.Terms(text) {
		if !seen[word] {
			seen[word] = true
			words = append(words, word)
		}
	}
	return strings.Join(words, " ")
}

func frequent(tx *sql.Tx) (map[string]int64, error) {
	var total float64
	if err := tx.QueryRow(`SELECT count(*) FROM lexicon`).Scan(&total); err != nil {
		return nil, err
	}
	rows, err := tx.Query(`SELECT term, doc FROM vocab WHERE doc > ?`, max(total*share, floor))
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	common := map[string]int64{}
	for rows.Next() {
		var term string
		var count int64
		if err := rows.Scan(&term, &count); err != nil {
			return nil, err
		}
		common[term] = count
	}
	return common, rows.Err()
}

func (x *Index) Lexicon(ctx context.Context, query string, accept func(Document) bool, limit int) ([]string, error) {
	words := slices.Compact(slices.Sorted(slices.Values(x.Terms(query))))
	if len(words) == 0 {
		return nil, nil
	}
	x.mu.RLock()
	common := x.common
	x.mu.RUnlock()
	useful := slices.DeleteFunc(slices.Clone(words), func(w string) bool { _, ok := common[w]; return ok })
	if len(useful) == 0 {
		useful = []string{slices.MinFunc(words, func(a, b string) int { return int(common[a] - common[b]) })}
	}
	return x.search(ctx, `SELECT uri FROM lexicon WHERE lexicon MATCH ? ORDER BY bm25(lexicon, 0, 2.5, 2.0, 1.5, 1.2, 1.0, 1.2, 0.8)`, useful, accept, limit)
}

func (x *Index) Grams(ctx context.Context, query string, accept func(Document) bool, limit int) ([]string, error) {
	var grams []string
	for _, run := range hanPattern.FindAllString(query, -1) {
		runes := []rune(run)
		for i := 0; i+3 <= len(runes) && len(grams) < trigrams; i++ {
			if gram := string(runes[i : i+3]); !slices.Contains(grams, gram) {
				grams = append(grams, gram)
			}
		}
	}
	if len(grams) == 0 {
		return nil, nil
	}
	return x.search(ctx, `SELECT uri FROM grams WHERE grams MATCH ? ORDER BY bm25(grams)`, grams, accept, limit)
}

func (x *Index) search(ctx context.Context, statement string, words []string, accept func(Document) bool, limit int) ([]string, error) {
	quoted := make([]string, len(words))
	for i, word := range words {
		quoted[i] = `"` + strings.ReplaceAll(word, `"`, `""`) + `"`
	}
	rows, err := x.db.QueryContext(ctx, statement, strings.Join(quoted, " OR "))
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var uris []string
	for len(uris) < limit && rows.Next() {
		var uri string
		if err := rows.Scan(&uri); err != nil {
			return nil, err
		}
		if d, ok := x.Document(uri); ok && accept(d) {
			uris = append(uris, uri)
		}
	}
	return uris, rows.Err()
}
