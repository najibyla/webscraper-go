# webscraper-go

A concurrent web crawler that walks a single website and writes a JSON report
of what it found on every page: the heading, the opening paragraph, the
outgoing links and the images.

The point is to see how a site links to itself. Search engines care about
internal links, and so should you if you want your pages to be found.

## Requirements

- Go 1.27 or later

## Build and run

```bash
go build -o crawler
./crawler <URL> [maxConcurrency] [maxPages]
```

Or in one step, without producing a binary:

```bash
go run . https://learnwebscraping.dev/practice/ecommerce/ 3 20
```

| Argument | Default | What it does |
|---|---|---|
| `URL` | — | where to start; only this host is crawled |
| `maxConcurrency` | 3 | how many pages may be fetched at once |
| `maxPages` | 10 | stop after this many pages |

Both numeric arguments are rejected if they are not positive integers, rather
than being quietly replaced by the default. A mistyped limit that silently
becomes 10 is forgivable; one that becomes 100,000 is not.

The crawler prints a line per page as it goes, so you can watch it work and
stop it with Ctrl+C if it heads somewhere you did not intend.

## The report

`report.json` holds an array of records, sorted by normalized URL:

```json
[
  {
    "url": "https://learnwebscraping.dev/practice/ecommerce/products/ashenfang-longsword-fan-1001/",
    "heading": "Ashenfang Longsword",
    "first_paragraph": "A balanced battlefield blade with a smoldering fuller.",
    "outgoing_links": [
      "https://learnwebscraping.dev/practice/ecommerce/",
      "https://learnwebscraping.dev/practice/ecommerce/categories/longswords/"
    ],
    "image_urls": [
      "https://learnwebscraping.dev/images/catalog/longswords.svg"
    ]
  }
]
```

Sorting matters more here than it might seem. A Go map has no defined iteration
order — the language deliberately randomizes it to stop you depending on one.
Without an explicit sort, the report would come out shuffled on every run even
though nothing had changed.

A page that could not be fetched still appears, with its URL and nothing else.
That is deliberate: the link exists, it just could not be read, and saying so
is more useful than silence.

The file is not tracked in git, since it is generated output.

## How it works

**URL normalization.** `https://WWW.Example.com/blog/` and
`http://www.example.com/blog` are the same page, so both normalize to
`www.example.com/blog`. The scheme, query string and fragment are dropped; the
port is kept, because `localhost:8080` really is a different server; and the
case of the path is kept, because a server is entitled to serve `/Blog` and
`/blog` separately.

**Staying on one site.** Links to other hosts are recorded as outgoing and then
left alone. Relative links are resolved against the page that contains them,
not against the root — resolving from the root gives wrong addresses as soon as
you are more than one level deep.

**Concurrency.** Each discovered link is crawled in its own goroutine, so the
crawler really does run in parallel across cores. Three pieces of machinery
keep that safe:

- a `sync.Mutex` guards the shared `pages` map — concurrent writes to a Go map
  are a runtime panic, not a subtle bug;
- a buffered channel of empty structs hands out a fixed number of tokens, which
  caps how many requests are in flight at once;
- a `sync.WaitGroup` keeps `main` from returning while work is outstanding, since
  a Go program exits the moment `main` does, without waiting for anyone.

Measured on a 20-page crawl: 2.0 s at concurrency 1, 0.4 s at concurrency 10.

**Stopping.** A page is reserved in the map the moment it is claimed, so no two
goroutines fetch the same URL, and the recursion terminates — two pages linking
to each other would otherwise loop forever.

## Tests

```bash
go test ./...
go test -race ./...   # race detector
gofmt -l . && go vet ./...
```

39 tests, written as tables, covering URL normalization and every extraction
function, including the awkward cases: a missing `href`, an `<h1>` that appears
after an `<h2>`, and a page with nothing in it at all.

`getHTML` has no unit tests on purpose. It is almost entirely side effects, and
there is little value in testing the standard library.

## Project layout

```
main.go                 entry point and argument handling
config.go               shared state and its synchronization
crawl_page.go           the crawler itself
get_html.go             HTTP fetching
normalize_url.go        URL normalization
extract_html.go         heading and first paragraph
extract_urls.go         links and images
extract_page_data.go    the PageData struct
json_report.go          JSON output
```
