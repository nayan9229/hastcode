// Command intake is the Intake (GLOSSARY "Sourcing"; ADR-0007): it checks
// the Source Watchlist and lists the new Leads in a local queue. `make
// intake`, `make lead-dismiss ID=…` and `make lead ID=…` (or LINK=…) run
// it.
//
//	go run ./cmd/intake [-max-age 30d]          run: list new Leads in .intake/queue.md
//	go run ./cmd/intake -dismiss <id>           hide a Lead for good
//	go run ./cmd/intake -pick <id> [-kind k] [-vertical v] [-explainer slug[,slug]] [-beat b]
//	                                            start a draft skeleton from a Lead (a Brief names its Explainers;
//	                                            a Bulletin takes its Source's beat, or -beat)
//	go run ./cmd/intake -link <url> -kind k [-title t] [-slug s] [-published rfc3339] [-vertical v] [-explainer …] [-beat b]
//	                                            start a draft skeleton from a link outside the queue (no request made)
//	go run ./cmd/intake -check-link <url>       refuse a link -link would refuse as already a Lead, writing nothing
//
// The Verticals and House Bylines come from -config (site.yaml), read
// once. The queue and the seen-state live in -state, a local gitignored
// directory; a run and a dismiss write nothing else, and nothing under
// -content, and -check-link writes nothing at all. A pick writes one draft
// skeleton under -content, from the kind's template in -templates.
// Repository and github-advisories Sources read GITHUB_TOKEN, as the
// fetch command does; a Watchlist without them needs none. All logic is
// in internal/intake; main is flags and exit codes:
//
//	0  done, even when Sources failed (each is named in the summary)
//	1  the run failed: an invalid Watchlist, the state, I/O, interrupted, a link -check-link refuses
//	2  usage: bad flags (an empty -dismiss, -pick or -link included), unreadable site config
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"time"

	"hastcode.com/site/builder"
	"hastcode.com/site/internal/intake"
)

const (
	exitOK     = 0
	exitFailed = 1
	exitUsage  = 2
)

// options are the command's flags.
type options struct {
	watchlist, config, contentDir, stateDir, templates string
	// dismiss and pick are the Lead IDs given with -dismiss and -pick;
	// set records which of the two flags appeared at all, so an empty ID
	// (`make lead-dismiss` without ID=) is a usage error, never a run.
	dismiss, pick string
	// checkLink is -check-link: make write's check before its session.
	checkLink string
	set           map[string]bool
	pickOptions   intake.PickOptions
	// link is -link, -title and -published: a document outside the queue.
	// The link and title are untrusted text, passed on as they are.
	link      intake.LinkLead
	published string
	// explainers is -explainer, comma-separated slugs.
	explainers string
	// maxAge is -max-age: empty for the default (intake.DefaultMaxAge).
	maxAge string
}

func main() {
	var o options
	flag.StringVar(&o.watchlist, "watchlist", intake.DefaultWatchlist, "the Source Watchlist file")
	flag.StringVar(&o.config, "config", "site.yaml", "site config; its verticals are the ones a Source may name")
	flag.StringVar(&o.contentDir, "content", "content", "content directory; a run and a dismiss never write under it, a pick writes its skeleton there")
	flag.StringVar(&o.templates, "templates", intake.DefaultTemplates, "with -pick: the directory of the per-kind templates (<kind>-template.md)")
	flag.StringVar(&o.stateDir, "state", ".intake", "local state directory (gitignored): the queue and the seen-state")
	flag.StringVar(&o.dismiss, "dismiss", "", "dismiss the Lead with this ID for good")
	flag.StringVar(&o.pick, "pick", "", "pick the Lead with this ID: write its draft skeleton")
	flag.StringVar(&o.checkLink, "check-link", "", "refuse this link if -link would: not an http(s) address, or already an open or picked Lead; writes nothing")
	flag.StringVar(&o.pickOptions.Kind, "kind", "", "with -pick: override the Lead's suggested kind")
	flag.StringVar(&o.pickOptions.Vertical, "vertical", "", "with -pick: override the Lead's Vertical")
	flag.StringVar(&o.explainers, "explainer", "", "with -pick of a Brief: the slug(s) of the Explainer(s) it links, comma-separated")
	flag.StringVar(&o.pickOptions.Beat, "beat", "", "with -pick of a Bulletin: override (or supply) the Source's beat")
	flag.StringVar(&o.link.Link, "link", "", "write a draft skeleton from this http(s) link, in place of a queued Lead (-kind required)")
	flag.StringVar(&o.link.Title, "title", "", "with -link: the skeleton's title (its slug too, unless -slug)")
	flag.StringVar(&o.published, "published", "", "with -link: the document's date, RFC 3339 (a Bulletin needs it)")
	flag.StringVar(&o.pickOptions.Slug, "slug", "", "with -pick or -link: the skeleton's slug, in place of the one made from the title")
	flag.StringVar(&o.maxAge, "max-age", "", "list only entries published this recently: whole days (30d) or a duration; default 14d")
	flag.Parse()
	o.set = map[string]bool{}
	flag.Visit(func(f *flag.Flag) { o.set[f.Name] = true })

	os.Exit(run(o))
}

func run(o options) int {
	switch {
	case flag.NArg() > 0:
		return usage(fmt.Sprintf("unexpected argument %q", flag.Arg(0)))
	case countSet(o, "dismiss", "pick", "link", "check-link") > 1:
		return usage("-dismiss, -pick, -link and -check-link are exclusive")
	case o.set["dismiss"] && o.dismiss == "":
		return usage("-dismiss needs a Lead ID (make lead-dismiss ID=<id>)")
	case o.set["pick"] && o.pick == "":
		return usage("-pick needs a Lead ID (make lead ID=<id>)")
	case o.set["link"] && o.link.Link == "":
		return usage("-link needs the document's address (make lead LINK=<url> KIND=<kind>)")
	case !o.set["pick"] && !o.set["link"] && (o.pickOptions.Kind != "" || o.pickOptions.Vertical != "" || o.explainers != "" || o.pickOptions.Beat != "" || o.pickOptions.Slug != ""):
		return usage("-kind, -vertical, -explainer, -beat and -slug go with -pick or -link")
	case !o.set["link"] && (o.link.Title != "" || o.published != ""):
		return usage("-title and -published go with -link")
	case countSet(o, "dismiss", "pick", "link", "check-link") > 0 && o.maxAge != "":
		return usage("-max-age goes with a run, not -dismiss, -pick or -link")
	}
	if o.published != "" {
		var err error
		if o.link.Published, err = time.Parse(time.RFC3339, o.published); err != nil {
			return usage(fmt.Sprintf("-published %q: want the document's date in RFC 3339 (2026-12-14T09:30:00Z)", o.published))
		}
	}
	var maxAge time.Duration
	if o.maxAge != "" {
		var err error
		if maxAge, err = intake.ParseMaxAge(o.maxAge); err != nil {
			return usage(err.Error())
		}
	}
	for _, slug := range strings.Split(o.explainers, ",") {
		if slug = strings.TrimSpace(slug); slug != "" {
			o.pickOptions.Explainers = append(o.pickOptions.Explainers, slug)
		}
	}
	cfg, err := builder.LoadConfig(o.config)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return exitUsage
	}
	in := &intake.Intake{
		Watchlist:  o.watchlist,
		Verticals:  intake.Verticals(cfg),
		Bylines:    cfg.Bylines,
		StateDir:   o.stateDir,
		ContentDir: o.contentDir,
		Templates:  o.templates,
		MaxAge:     maxAge,
		Log:        os.Stdout,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	switch {
	case o.set["dismiss"]:
		err = in.Dismiss(ctx, o.dismiss)
	case o.set["check-link"]:
		err = in.CheckLink(o.checkLink)
	case o.set["pick"] || o.set["link"]:
		var file string
		if o.set["link"] {
			file, err = in.PickLink(ctx, o.link, o.pickOptions)
		} else {
			file, err = in.Pick(ctx, o.pick, o.pickOptions)
		}
		if err == nil {
			fmt.Println("wrote", file)
		}
	default:
		var report *intake.Report
		if report, err = in.Run(ctx); err == nil {
			report.WriteSummary(os.Stdout)
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return exitFailed
	}
	return exitOK
}

// countSet is how many of the flags named appeared.
func countSet(o options, names ...string) int {
	n := 0
	for _, name := range names {
		if o.set[name] {
			n++
		}
	}
	return n
}

func usage(msg string) int {
	fmt.Fprintln(os.Stderr, "error:", msg)
	flag.Usage()
	return exitUsage
}
