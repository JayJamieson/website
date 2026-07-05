// Command index turns the notes tree into a single notes.parquet: it parses
// every published note through internal/index, bulk-loads them into an
// in-memory DuckDB staging table, and COPYs that (with a backlinks CTE and date
// casts) to Parquet. It runs once per CI build, after Hugo, before deploy.
//
// CGO: the DuckDB driver links C. That's fine here because this binary only
// ever runs at build time in CI where a toolchain is present; it is never
// cross-compiled or shipped. Build with CGO_ENABLED=1.
package main

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"log"
	"os"
	"path/filepath"

	duckdb "github.com/duckdb/duckdb-go/v2"

	"github.com/JayJamieson/jot/internal/index"
)

const stagingDDL = `CREATE TABLE staging(
  slug VARCHAR, title VARCHAR, date VARCHAR, updated VARCHAR, type VARCHAR,
  tags VARCHAR[], links VARCHAR[], body VARCHAR, words INTEGER, url VARCHAR)`

// copySQL casts the staging strings to their final types and derives backlinks
// (inbound links) from the same snapshot, so links and backlinks can never
// disagree. Notes with no inbound links get an empty list, not NULL.
func copySQL(out string) string {
	return `COPY (
  WITH bl AS (
    SELECT x.slug, list(src.slug) FILTER (WHERE src.slug IS NOT NULL) AS backlinks
    FROM staging x
    LEFT JOIN staging src ON list_contains(src.links, x.slug)
    GROUP BY x.slug
  )
  SELECT s.slug, s.title,
         s.date::DATE                AS date,
         nullif(s.updated,'')::DATE  AS updated,
         s.type, s.tags, s.links,
         coalesce(bl.backlinks, []::VARCHAR[]) AS backlinks,
         s.body, s.words, s.url
  FROM staging s LEFT JOIN bl USING (slug)
  ORDER BY s.date DESC, s.slug
) TO '` + out + `' (FORMAT parquet, COMPRESSION zstd)`
}

func main() {
	root := envOr("JOT_DIR", "content/notes")
	out := envOr("INDEX_OUT", "public/index/notes.parquet")

	notes, err := index.Parse(root)
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	db, err := sql.Open("duckdb", "") // in-memory
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	conn, err := db.Conn(ctx) // pin one connection so staging is visible to the appender
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	if _, err := conn.ExecContext(ctx, stagingDDL); err != nil {
		log.Fatal(err)
	}

	// Bulk load via the appender, bound to this connection's catalog.
	if err := conn.Raw(func(dc any) error {
		app, err := duckdb.NewAppenderFromConn(dc.(driver.Conn), "", "staging")
		if err != nil {
			return err
		}
		for _, n := range notes {
			if err := app.AppendRow(
				n.Slug, n.Title, n.Date, n.Updated, n.Type,
				n.Tags, n.Links, n.Body, int32(n.Words), n.URL,
			); err != nil {
				return err
			}
		}
		return app.Close() // flushes
	}); err != nil {
		log.Fatal(err)
	}

	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		log.Fatal(err)
	}
	if _, err := conn.ExecContext(ctx, copySQL(out)); err != nil {
		log.Fatal(err)
	}
	log.Printf("indexed %d notes → %s", len(notes), out)
}

func envOr(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
