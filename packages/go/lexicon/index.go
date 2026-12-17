package lexicon

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"maps"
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

	"github.com/opendesign-os/skillroute/packages/go/skill"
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
	ID          int64
	URI         string
	Node        int64
	Owner       string
	Visibility  string
	Listed      bool
	Version     string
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
	database  *sql.DB
	directory string
	segmenter gse.Segmenter
	mutex     sync.RWMutex
	documents map[string]Document
	ids       map[int64]string
	rows      map[string]int64
	common    map[string]int64
	next      int64
}

func OpenIndex(ctx context.Context) (*Index, error) {
	directory, err := os.MkdirTemp("", "lexicon-")
	if err != nil {
		return nil, err
	}
	path := filepath.ToSlash(filepath.Join(directory, "index.db"))
	database, err := sql.Open("sqlite", "file:"+path+"?_pragma=journal_mode(WAL)&_pragma=synchronous(OFF)&_pragma=busy_timeout(5000)")
	if err == nil {
		_, err = database.ExecContext(ctx, schema)
	}
	index := &Index{database: database, directory: directory, documents: map[string]Document{}, ids: map[int64]string{}, rows: map[string]int64{}, common: map[string]int64{}}
	if err == nil {
		err = errors.Join(index.segmenter.LoadDictEmbed("zh"), index.segmenter.LoadStopEmbed())
	}
	if err != nil {
		return nil, errors.Join(fmt.Errorf("create local index: %w", err), index.Close())
	}
	return index, nil
}

func (x *Index) Close() error {
	var err error
	if x.database != nil {
		err = x.database.Close()
	}
	return errors.Join(err, os.RemoveAll(x.directory))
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
	x.mutex.RLock()
	defer x.mutex.RUnlock()
	document, ok := x.documents[uri]
	return document, ok
}

func (x *Index) Find(id int64) (Document, bool) {
	x.mutex.RLock()
	defer x.mutex.RUnlock()
	document, ok := x.documents[x.ids[id]]
	return document, ok
}

func (x *Index) Documents() []Document {
	x.mutex.RLock()
	defer x.mutex.RUnlock()
	documents := slices.Collect(maps.Values(x.documents))
	slices.SortFunc(documents, func(first, second Document) int { return strings.Compare(first.URI, second.URI) })
	return documents
}

func (x *Index) Size() int {
	x.mutex.RLock()
	defer x.mutex.RUnlock()
	return len(x.documents)
}

func (x *Index) Apply(ctx context.Context, put []Document, remove []string) error {
	x.mutex.Lock()
	defer x.mutex.Unlock()
	tx, err := x.database.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	rows := map[string]int64{}
	for _, uri := range remove {
		if err := x.delete(ctx, tx, uri); err != nil {
			return err
		}
	}
	next := x.next
	for _, document := range put {
		if err := x.delete(ctx, tx, document.URI); err != nil {
			return err
		}
		next++
		name := skill.Name(document.URI)
		tags, questions := strings.Join(document.Tags, "\n"), strings.Join(document.Questions, "\n")
		if _, err := tx.ExecContext(ctx, `INSERT INTO lexicon (rowid, uri, name, description, triggers, headings, summary, tags, questions) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			next, document.URI, x.join(name), x.join(document.Description), x.join(document.Triggers), x.join(document.Headings), x.join(document.Summary), x.join(tags), x.join(questions)); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO grams (rowid, uri, text) VALUES (?, ?, ?)`, next, document.URI, strings.Join([]string{name, document.Description, document.Triggers, tags, questions}, "\n")); err != nil {
			return err
		}
		rows[document.URI] = next
	}
	common, err := frequent(ctx, tx)
	if err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	for _, uri := range remove {
		delete(x.ids, x.documents[uri].ID)
		delete(x.rows, uri)
		delete(x.documents, uri)
	}
	for _, document := range put {
		document.Description, document.Headings, document.Triggers, document.Summary, document.Tags, document.Questions = "", "", "", "", nil, nil
		delete(x.ids, x.documents[document.URI].ID)
		x.documents[document.URI], x.rows[document.URI], x.ids[document.ID] = document, rows[document.URI], document.URI
	}
	x.next, x.common = next, common
	return nil
}

func (x *Index) delete(ctx context.Context, tx *sql.Tx, uri string) error {
	row, ok := x.rows[uri]
	if !ok {
		return nil
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM lexicon WHERE rowid = ?`, row); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `DELETE FROM grams WHERE rowid = ?`, row)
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

func frequent(ctx context.Context, tx *sql.Tx) (map[string]int64, error) {
	var total float64
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM lexicon`).Scan(&total); err != nil {
		return nil, err
	}
	rows, err := tx.QueryContext(ctx, `SELECT term, doc FROM vocab WHERE doc > ?`, max(total*share, floor))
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
	x.mutex.RLock()
	common := x.common
	x.mutex.RUnlock()
	useful := slices.DeleteFunc(slices.Clone(words), func(word string) bool { _, ok := common[word]; return ok })
	if len(useful) == 0 {
		useful = []string{slices.MinFunc(words, func(first, second string) int { return int(common[first] - common[second]) })}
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
	rows, err := x.database.QueryContext(ctx, statement, strings.Join(quoted, " OR "))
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
		if document, ok := x.Document(uri); ok && accept(document) {
			uris = append(uris, uri)
		}
	}
	return uris, rows.Err()
}
