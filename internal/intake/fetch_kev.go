package intake

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

func init() { registerFetcher(KEVSource, kevFetcher{}) }

// kevFetcher fetches a cisa-kev Source: the CISA Known Exploited
// Vulnerabilities catalogue, one JSON file (schema:
// https://www.cisa.gov/sites/default/files/feeds/known_exploited_vulnerabilities_schema.json),
// with the same conditional GET as a feed (http.go): a 304 lists nothing.
//
// Fixed rule (ADR-0007): every entry is an entry, whatever its vendor,
// product or ransomware use; the run's age cutoff alone decides which are
// listed. Each is keyed on its cveID, titled by its vulnerabilityName and
// cveID, and linked to its CVE record on cve.org, as the catalogue page
// links each entry (the catalogue has no page per entry). Its date is
// dateAdded, a calendar date with no time, read as 00:00 UTC: never later
// than the moment CISA added it (its US day starts after that), so the
// 72-hour rule can only err towards refusing.
type kevFetcher struct{}

// kevCatalogue is the part of the catalogue a Lead needs.
type kevCatalogue struct {
	// Vulnerabilities is a pointer so a JSON body that is not the
	// catalogue (no vulnerabilities array) is told apart from an empty one.
	Vulnerabilities *[]kevEntry `json:"vulnerabilities"`
}

type kevEntry struct {
	CVEID             string `json:"cveID"`
	VendorProject     string `json:"vendorProject"`
	Product           string `json:"product"`
	VulnerabilityName string `json:"vulnerabilityName"`
	DateAdded         string `json:"dateAdded"`
}

// cveRecordURL is where a KEV entry links: its CVE record.
const cveRecordURL = "https://www.cve.org/CVERecord?id="

func (kevFetcher) fetch(ctx context.Context, in *Intake, src Source, prev SourceState) (Fetched, error) {
	resp, err := in.get(ctx, src.JSON, prev)
	if err != nil {
		return Fetched{}, err
	}
	if resp.NotModified {
		return Fetched{State: resp.State}, nil
	}
	entries, err := parseKEV(resp.Body)
	if err != nil {
		return Fetched{}, fmt.Errorf("%s: not a KEV catalogue: %w", src.JSON, err)
	}
	return Fetched{Entries: entries, State: resp.State}, nil
}

func parseKEV(body []byte) ([]Entry, error) {
	var cat kevCatalogue
	if err := json.Unmarshal(body, &cat); err != nil {
		return nil, fmt.Errorf("JSON: %w", err)
	}
	if cat.Vulnerabilities == nil {
		return nil, errors.New("no vulnerabilities array")
	}
	var entries []Entry
	for _, v := range *cat.Vulnerabilities {
		id := strings.TrimSpace(v.CVEID)
		if id == "" {
			continue // nothing to key it on
		}
		name := oneLine(v.VulnerabilityName)
		if name == "" {
			name = oneLine(v.VendorProject + " " + v.Product)
		}
		entries = append(entries, Entry{
			Key:       id,
			Title:     fmt.Sprintf("%s (%s)", name, id),
			Link:      cveRecordURL + id,
			Published: parseDate(v.DateAdded, []string{time.DateOnly}),
		})
	}
	return entries, nil
}
