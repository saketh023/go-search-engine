# Mini search engine in Go: implementation plan

Dec 27, 2026 · @Saketh Vadlamudi

## Scope and corpus

You will build **minisearch**: a single-machine search engine in Go that crawls one documentation site, indexes a few hundred to a few thousand pages, and answers ranked keyword and phrase queries from the command line and over HTTP. Read the companion doc, Go and search engine basics, alongside it.

### In scope

- A polite, single-host crawler with robots.txt, rate limiting and dedup
- An analyzer: HTML text extraction, tokenizing, lowercasing, stopwords, stemming
- An inverted index with positions, built in memory
- TF-IDF and BM25 ranking with top-k results
- A query language with AND, OR, NOT and quoted phrases
- A binary on-disk index you can save and load
- A CLI and a small JSON HTTP endpoint
- Benchmarks and a small relevance evaluation

### Out of scope

JavaScript rendering, a web UI beyond plain JSON, spelling correction, learned ranking, PageRank, and anything distributed. Several of these come back as stretch goals.

### Corpus

The default is the Python documentation in HTML form, which docs.python.org offers as a downloadable archive. You unzip it and serve it on your own machine, so the crawler gets real HTML and real links while never touching anyone else’s server. It is one well-linked domain of a few hundred pages, and you can judge relevance yourself because you know the subject.

| Corpus | How you get it | Good for | Trade-off |
| --- | --- | --- | --- |
| Python docs HTML archive (default) | Download once, serve with `python3 -m http.server` or a 10-line Go file server | Crawler tests offline, real HTML, fast reruns | Several hundred pages, smaller than the goal |
| Simple English Wikipedia dump, first 5,000 articles | One dump file from dumps.wikimedia.org | Scale, varied topics | No crawling; you write a streaming XML reader instead |
| A live docs site you choose | Crawl it with your crawler | The real experience | Must obey its robots.txt, keep to 1 request per second, and expect reruns to be slow |

The corpus is behind one interface, so swapping it later is a new loader, not a rewrite. Whichever you pick, save fetched pages to `data/pages.jsonl` once and index from that file, so you crawl rarely and index often.

## Architecture and project layout

minisearch has two paths that meet at the segment files: a build path you run occasionally, and a query path that runs on every search.

*Diagram: Pages are indexed once; every query reads the saved segment (minisearch architecture · build path and query path)*

Build once\
Every query\
same analyzer\
reads postings\
Crawler · robots, rate limit · Stage 1\
pages.jsonl · raw pages on disk · Stage 1 output\
Index builder · tokenize and stem · Stages 2 and 3\
Segment files · terms and postings · Stage 6\
CLI or HTTP · search, serve · Stage 7\
Query parser · AND, OR, NOT, phrase · Stage 5\
Searcher · BM25 and top-k · Stage 4\
Results · url, title, score · JSON or text

The dashed line is the most important rule in the project: queries go through the same analyzer as the pages, or nothing matches.

```text
minisearch/
  go.mod
  cmd/minisearch/main.go    subcommands: crawl, index, search, serve, analyze, parse, eval
  internal/crawl/           frontier, robots.txt, fetcher, link extraction (stage 1)
  internal/analysis/        HTML text extraction, tokenizer, stopwords, stemmer (stage 2)
  internal/index/           postings, in-memory index, intersect (stage 3)
  internal/rank/            TF-IDF, BM25, top-k heap (stage 4)
  internal/query/           lexer, parser, AST, evaluation (stage 5)
  internal/segment/         on-disk writer and reader (stage 6)
  internal/server/          HTTP handler (stage 7)
  eval/queries.json         judged queries (stage 8)
  testdata/                 tiny HTML pages and the four-document corpus
  data/, index/             crawl output and segments, git-ignored
```

Each `internal/` package depends only on packages above it in the list, so you can finish and test one stage before starting the next.

## Stage 0: Setup and a Go warm-up

**Goal:** a building, testing Go module and enough fluency to read the code in later stages.

**Concepts:** modules, packages, `go test`, slices, maps, errors (basics doc, Part 1, sections 1 to 5 and 10).

- [x] Install Go 1.24 or newer and check `go version`
- [x] Create the repo, run `go mod init minisearch`, and add the folder layout above with an empty `main.go`
- [x] Add a `.gitignore` with `data/`
- [x] Warm-up: write `cmd/wordfreq`, which reads a text file and prints the 10 most common words. Use a map, a slice of structs and `slices.SortFunc`
- [x] Write a table-driven test for the word counting function
- [x] Set up your editor to run `gofmt` on save, and run `go vet ./...`
- [x] Download and unzip the corpus into `corpus/`, and serve it on localhost

**Done when:** `go test ./...` passes and you can explain every line of `wordfreq` without help.

**Tests:** word counts on a three-line input; empty input returns an empty result, not an error.

## Stage 1: Crawler

**Goal:** `minisearch crawl` fetches every reachable page on one host and writes them to `data/pages.jsonl`.

**Concepts:** net/http client, timeouts, context, URL resolution, robots.txt, rate limiting, BFS, JSONL (basics doc, Part 1 sections 8, 9, 11 and Part 2).

- [x] Define `type RawPage struct { URL string; Status int; FetchedAt time.Time; HTML string }`
- [x] Write `Fetch(ctx, url)` with a 15 s timeout, a User-Agent, a 2 MB body cap, and a check that Content-Type is `text/html`
- [x] Write `ExtractLinks(base *url.URL, html string) []string` with `golang.org/x/net/html`, resolving each `href` against the page URL
- [x] Write `Normalize(u)`: lowercase scheme and host, drop the fragment and default port, remove a trailing `index.html` if your corpus uses it
- [x] Restrict to allowed hosts and to paths ending in `.html` or `/`
- [ ] Fetch and parse `robots.txt` once per host. Use a small library such as `github.com/temoto/robotstxt`, or write a parser for just `User-agent` and `Disallow`
- [ ] Rate limit with a `time.Ticker`, one request per second for live sites, faster for localhost
- [ ] Frontier as a FIFO slice plus a seen set; stop at `--max-pages` (default 2,000) and `--max-depth`
- [ ] Dedup by SHA-256 of the HTML body
- [ ] Write each page as one JSON line, then log a summary: pages fetched, skipped by robots, duplicates, errors
- [ ] Make Ctrl-C stop cleanly with `signal.NotifyContext`, leaving a valid file

Keep it single-threaded for now. A concurrent crawler is a stretch goal, and correctness is easier to see first.

**Done when:** crawling the local Python docs finishes, the page count roughly matches the number of HTML files in the archive, and a second run with the same settings writes the same URLs.

**Tests (with `httptest.NewServer` serving a five-page fake site):**

- Links are resolved and normalised: `../a.html#top` from `/x/b.html` becomes `/a.html`
- A page disallowed in the fake robots.txt is never requested
- A link cycle (A links B, B links A) fetches each page once
- Two URLs with identical content are stored once
- `--max-pages 3` stops after three pages
- A 404 and a slow page past the timeout are counted as errors, and the crawl continues

## Stage 2: Parser and tokenizer

**Goal:** turn each raw page into a clean `Doc` and turn any text into a list of terms with positions.

**Concepts:** HTML tree walking, `unicode`, `strings`, stopwords, stemming, interfaces (basics doc, Part 2).

- [ ] Define `type Doc struct { ID uint32; URL, Title, Body string }`
- [ ] Write `ExtractText(html) (title, body string)`: skip `script`, `style`, `noscript` and the docs sidebar (find its class or id in the corpus HTML), and collapse whitespace
- [ ] Write `Tokenize(text) []string` that splits on any rune that is not `unicode.IsLetter` or `unicode.IsDigit`
- [ ] Lowercase, then drop stopwords from a small list (about 30 words) in `stopwords.go`
- [ ] Stem with `github.com/kljensen/snowball` (English), or start with a 10-rule suffix stripper and swap later
- [ ] Combine them in `type Analyzer struct` with `Analyze(text) []Token`, where `type Token struct { Term string; Pos uint32 }`
- [ ] Add a CLI debug command: `minisearch analyze "some text"` prints the tokens

**Done when:** analyzing a real Python docs page prints sensible terms, with no CSS, JavaScript or menu text.

**Tests:**

- “Raft’s Leader Elections, explained!” gives raft, leader, elect, explain with positions 0 to 3
- An HTML fixture with a `<script>` block: none of the script appears in the body
- Empty text and punctuation-only text give no tokens
- Unicode: “Café naïve” stays two words
- The same analyzer instance gives identical output for the same input (no hidden state)

## Stage 3: In-memory inverted index

**Goal:** `minisearch index` reads `pages.jsonl`, builds the inverted index in memory, and can answer single-term and AND queries.

**Concepts:** maps of slices, sorted postings, struct design, intersection (basics doc, Part 2 and Part 4).

- [ ] Define `Posting { DocID, TF uint32; Positions []uint32 }` and `Index { Docs []DocMeta; Postings map[string][]Posting; TotalLen uint64 }`
- [ ] `DocMeta` holds URL, title and length in terms
- [ ] Write `(*Index).Add(doc Doc)`: analyze title plus body, count tf and positions per term, append one posting per term. Doc IDs are assigned in increasing order, so lists stay sorted for free
- [ ] Write `(*Index).Lookup(term) []Posting`, running the term through the analyzer first
- [ ] Write `Intersect(a, b []Posting) []Posting` with two pointers
- [ ] Write `(*Index).Stats()`: number of docs, number of unique terms, average doc length, the 20 longest postings lists
- [ ] Print the stats after indexing

**Done when:** you can search `asyncio` and `asyncio AND loop` against the Python docs and get plausible pages, unranked.

**Tests:**

- Build the four-document corpus from the basics doc (D1 to D4) and check that the postings for raft, log and leader match its table exactly, positions included
- Postings lists are sorted by doc ID
- `Intersect` on \[1, 2, 4\] and \[2, 3\] gives \[2\]; with an empty list it gives empty
- Looking up “Elections” finds documents indexed with “election” (same analyzer both sides)

## Stage 4: Ranking with TF-IDF, then BM25

**Goal:** `minisearch search "raft log"` returns the top 10 documents in score order, with a flag to choose the scorer.

**Concepts:** interfaces, floating point, `math.Log`, `container/heap`, test fixtures from hand calculations (basics doc, Part 3 and Part 4 top-k).

- [ ] Define `type Scorer interface { Score(tf, docLen uint32, df int) float64 }` and a struct that holds N and avgdl
- [ ] Implement `TFIDF` with idf = ln(N / df)
- [ ] Implement `BM25` with K1 = 1.2, B = 0.75 and the Lucene IDF
- [ ] Write `Search(terms, scorer, k)`: for each query term walk its postings and add to a `map[uint32]float64` of scores (this is OR matching for now)
- [ ] Write `TopK(scores, k)` with a size-k min-heap from `container/heap`; break ties by lower doc ID so results are stable
- [ ] Return `[]Result { DocID; Score float64; URL, Title string }`
- [ ] Add `--scorer tfidf|bm25` to the CLI, BM25 by default
- [ ] Print each result’s score next to its title, so you can see the ranking reasoning

**Done when:** both scorers pass the worked-example tests, and on the Python docs BM25 puts the obvious page first for 3 queries you pick (for example, `json dump`, `list comprehension`, `asyncio event loop`).

**Tests (the four-document corpus, query “raft log”, stemming on or off; stopwords must include a, the, to, and, its):**

| Doc | TF-IDF | BM25 |
| --- | --- | --- |
| D2 | 1.674 | 1.115 |
| D3 | 0.693 | 0.803 |
| D1 | 0.288 | 0.413 |
| D4 | 0.288 | 0.341 |

- Assert each score within 0.001, and assert the BM25 order D2, D3, D1, D4
- `TopK` with k larger than the number of matches returns them all, sorted
- A query with only stopwords returns no results and no error

## Stage 5: Query parsing

**Goal:** support `raft AND log`, `raft OR paxos`, `raft -kafka` and `"leader election"`, with plain space-separated words meaning AND.

**Concepts:** a lexer, a small recursive-descent parser, an AST with an interface, positional matching (basics doc, Part 4).

Grammar, from lowest to highest precedence:

```text
query  := orExpr
orExpr := andExpr ( "OR" andExpr )*
andExpr:= unary ( ["AND"] unary )*      // a bare space means AND
unary  := "-" unary | "NOT" unary | primary
primary:= WORD | PHRASE | "(" query ")"
```

- [ ] Lexer: turn the query string into tokens WORD, PHRASE, AND, OR, NOT, MINUS, LPAREN, RPAREN
- [ ] Define `type Node interface { Eval(ix *Index) []uint32 }` with `Term`, `Phrase`, `And`, `Or`, `Not` structs
- [ ] Parser: one function per grammar rule, returning a `Node` and an error with the position of the problem
- [ ] `Term.Eval` analyzes the word and returns its doc IDs
- [ ] `And` intersects, `Or` unions, `Not` subtracts from its left sibling (a query that is only `-x` is an error)
- [ ] `Phrase.Eval`: intersect the terms’ docs, then check that positions line up at offsets +1, +2 and so on
- [ ] Score only the matching docs with BM25, using the positive terms of the query
- [ ] Add `minisearch parse "query"` that prints the AST, for debugging

**Done when:** every example in the goal returns what you expect, and a malformed query like `raft AND` prints a clear error instead of crashing.

**Tests:**

- Parser: `a b OR c` parses as Or(And(a, b), c); `"a b" -c` parses as And(Phrase(a b), Not(c))
- On the four-document corpus: `raft log` gives D2; `raft OR log` gives D1 to D4; `raft -log` gives D1 and D4; `"raft log"` gives D2; `"log raft"` gives nothing
- Unclosed quote and unclosed parenthesis return errors

## Stage 6: Saving the index to disk

**Goal:** `minisearch index` writes a segment directory, and `search` loads it in well under a second instead of re-analyzing every page.

**Concepts:** `encoding/binary`, varints, delta encoding, `os.File.ReadAt`, checksums, atomic rename (basics doc, Part 1 section 11 and Part 4).

Segment layout, one directory per index:

```text
index/seg_000001/
  meta.json       format version, N, avgdl, term count, file checksums
  docs.jsonl      one line per doc: id, url, title, length
  terms.bin       sorted terms: [len uvarint][bytes][df uvarint][postings offset uvarint]
  postings.bin    per term: for each doc, [doc gap uvarint][tf uvarint][pos count uvarint][pos gaps uvarint...]
index/CURRENT     name of the live segment, written last
```

- [ ] Write `WriteSegment(ix *Index, dir string)`: sort terms, write postings with delta-encoded doc IDs and positions, record each term’s byte offset, then write `terms.bin`
- [ ] Add a CRC32 of each file to `meta.json`, the same idea as a checksum on each WAL record
- [ ] Write to a temporary directory, `fsync`, then rename it into place and update `CURRENT` the same way, so a crash mid-write leaves the old index usable
- [ ] Write `OpenSegment(dir)`: load `meta.json` and `docs.jsonl`, load `terms.bin` into a `map[string]termInfo` (fine at this size), and keep `postings.bin` open
- [ ] `Postings(term)` reads only that term’s bytes with `ReadAt` and decodes them
- [ ] Make `Index` and `Segment` satisfy one `Searcher` interface, so stages 4 and 5 work unchanged on either
- [ ] Print the index size on disk next to the size of `pages.jsonl`

**Done when:** results from the loaded segment are identical to the in-memory index for your test queries, and a corrupted byte in `postings.bin` is caught by the checksum.

**Tests:**

- Varint round-trip for 0, 1, 127, 128, 300 and the largest uint32
- Delta encoding round-trip for \[5, 9, 12, 300\]
- Build, write, open, search: same results and scores as in memory (use `t.TempDir()`)
- Flip one byte in `postings.bin`: open returns a checksum error
- A missing `CURRENT` file returns a clear “no index, run minisearch index” error

## Stage 7: CLI and HTTP endpoint

**Goal:** one binary with subcommands, plus `minisearch serve` answering `GET /search?q=...&k=10` with JSON.

**Concepts:** `flag.FlagSet` per subcommand, `net/http` server, JSON encoding, graceful shutdown (basics doc, Part 1 section 9).

- [ ] `main.go` switches on `os.Args[1]`: `crawl`, `index`, `search`, `serve`, `analyze`, `parse`, each with its own `flag.FlagSet`
- [ ] `serve` opens the segment once at startup and shares it read-only across requests (no mutex needed if nothing writes)
- [ ] Handler: read `q` and `k`, cap k at 50, return `400` with a JSON error for an empty or malformed query
- [ ] Response: `{ "query", "total", "took_ms", "results": [{ "url", "title", "score" }] }`
- [ ] Log one line per request: query, result count, time taken
- [ ] Shut down cleanly on Ctrl-C with `http.Server.Shutdown(ctx)`
- [ ] Optional: a simple snippet, the first 160 characters of the body around the first query term

**Done when:** `curl 'localhost:8080/search?q=json+dump'` returns ranked JSON, and Ctrl-C stops the server without errors.

**Tests (with `httptest.NewRecorder`, no real port):**

- A good query returns 200 and valid JSON with at most k results
- An empty `q` and `raft AND` both return 400 with an error message
- `k=1000` is capped at 50

## Stage 8: Benchmarks and evaluation

**Goal:** numbers for how fast minisearch is and how good its results are, and a written comparison of TF-IDF against BM25.

**Concepts:** `testing.B`, `-benchmem`, `pprof`, precision@k, mean reciprocal rank (basics doc, Part 1 section 10).

Speed:

- [ ] `BenchmarkAnalyze` on a typical page, `BenchmarkIndexBuild` on the full corpus, `BenchmarkSearch` on 3 queries of different lengths
- [ ] Record the numbers in `BENCHMARKS.md`: pages per second when indexing, query latency, bytes and allocations per operation, index size on disk
- [ ] Profile the slowest one with `go test -cpuprofile cpu.out` and `go tool pprof`, fix one hot spot, and record before and after

Quality:

- [ ] Write `eval/queries.json`: 15 to 20 queries, each with the URLs you judge relevant (one to three each)
- [ ] Write `minisearch eval` that runs each query and reports precision@5 and mean reciprocal rank (1 divided by the rank of the first relevant hit, averaged over queries)
- [ ] Run it with `--scorer tfidf` and `--scorer bm25`, then try stemming off and title terms counted twice
- [ ] Write a short results table and two sentences on what helped and why

**Done when:** `BENCHMARKS.md` and an evaluation table exist, and you can explain one ranking change that improved a score.

**Tests:** precision@5 and MRR functions against a hand-worked case (for example, relevant hits at ranks 2 and 4 of 5 give precision@5 = 0.4 and reciprocal rank 0.5).

## Stretch goals

Pick these only after stage 8. Each one ties a search idea to something you already know from systems work.

- [ ] **Concurrent crawler:** a worker pool of goroutines reading from a frontier channel, a per-host rate limiter, a mutex-guarded seen set, and context cancellation. Check with `go test -race`, and confirm it still never exceeds 1 request per second per host.
- [ ] **Incremental indexing and segment merging:** index new pages into a second segment, search both and merge results, then write a merge that combines two segments into one and drops deleted docs. This is compaction from LSM trees.
- [ ] **Snippets and highlighting:** store positions-to-character offsets, pick the window with the most query terms, and wrap matches in `**`.
- [ ] **Field boosts:** index title and body as separate fields and give title matches extra weight (BM25F is the formal version).
- [ ] **Prefix search and autocomplete:** binary-search the sorted term list for every term starting with the typed prefix.
- [ ] **Sharding:** split docs across 2 or 3 processes by doc ID, send each query to every shard, and merge their top-k lists in a coordinator. Then think about what Raft would add: replicating each shard so a crashed node does not lose results. This is a good bridge to your distributed systems projects.

## Working with Claude on this

The aim is that you understand every line, even when Claude types it.

1. Work one stage at a time. Paste the stage’s goal, TODOs and tests into the prompt, and ask for that stage only.
2. Write or at least read the tests first. If you can say what a test checks, you can judge the code that passes it.
3. Ask for an explanation of each function in plain words, then explain it back in your own words before moving on.
4. Change something small yourself in every stage, such as a stopword, the k1 value or an error message, and predict what the tests will do before you run them.
5. Commit at each “done when” line, so you can always return to a working state.
6. When code uses a Go feature you have not seen, look it up in the basics doc or with `go doc` before accepting it.
