package main

import (
	"fmt"
	"sort"
	"strings"
)

type Record struct {
	Name  string
	Type  string
	Value string
	TTL   int
}

type Zone struct {
	records map[string]*Record
}

func formatRecord(r *Record) string {
	name := r.Name
	if !strings.HasSuffix(name, ".") {
		name += "."
	}
	return fmt.Sprintf("%-24s %-6d IN  %-6s %s\n", name, r.TTL, r.Type, r.Value)
}

func resolve(zone *Zone, names []string) (string, error) {
	validationErrors := zone.ValidateAll()
	if len(validationErrors) > 0 {
		return "", validationErrors[0]
	}
	var output strings.Builder
	output.WriteString(";; ANSWER SECTION:\n")
	for _, name := range names {
		record, ok := zone.records[name]
		if !ok {
			return "", fmt.Errorf("NXDOMAIN: %s", name)
		}
		output.WriteString(formatRecord(record))
	}

	fmt.Fprintf(&output, "\n;; RECORDS: %d\n;; STATUS: NOERROR\n", len(names))
	return output.String(), nil
}

func NewZone() *Zone {
	return &Zone{
		records: make(map[string]*Record),
	}
}

func (z *Zone) AddRecord(r *Record) {
	z.records[r.Name] = r
}

func (z *Zone) GetRecord(name string) (*Record, bool) {
	r, ok := z.records[name]
	return r, ok
}

func (z *Zone) RemoveRecord(name string) bool {
	_, ok := z.records[name]
	if ok {
		delete(z.records, name)
	}
	return ok
}

func (z *Zone) ListRecords() []*Record {
	records := make([]*Record, 0, len(z.records))
	for _, r := range z.records {
		records = append(records, r)
	}
	return records
}

type CacheEntry struct {
	Record  *Record
	AddedAt int
}

type Cache struct {
	entries map[string]*CacheEntry
	now     func() int
}

func (c *Cache) expired(entry *CacheEntry, now int) bool {
	if entry == nil || entry.Record == nil || entry.Record.TTL <= 0 {
		return true
	}
	if now < entry.AddedAt {
		return false
	}

	maxInt := int(^uint(0) >> 1) // Maximum value for int
	// If the expiration timestamp cannot be represented safely, treat the record as still valid
	if entry.AddedAt > maxInt-entry.Record.TTL {
		return false
	}
	//if current time is beyond the expiration time (TTL time from AddedAt), the record is expired
	return now >= entry.AddedAt+entry.Record.TTL
}

func NewCache(now func() int) *Cache {
	return &Cache{
		entries: make(map[string]*CacheEntry),
		now:     now,
	}
}

func (c *Cache) Store(record *Record) {
	c.entries[record.Name] = &CacheEntry{
		Record:  record,
		AddedAt: c.now(),
	}
}

func (c *Cache) Lookup(name string) (*Record, bool) {
	entry, ok := c.entries[name]
	if !ok {
		return nil, false
	}
	if c.expired(entry, c.now()) {
		delete(c.entries, name)
		return nil, false
	}
	return entry.Record, true
}

func (c *Cache) Evict(name string) {
	delete(c.entries, name)
}

func (c *Cache) Count() int {
	now := c.now()
	count := 0
	for name, entry := range c.entries {
		if c.expired(entry, now) {
			delete(c.entries, name)
			continue
		}
		count++
	}
	return count
}

func validateRecord(r *Record) error {
	if r == nil {
		return fmt.Errorf("nil record")
	}
	if r.Name == "" {
		return fmt.Errorf("empty name")
	}
	if r.Type != "A" && r.Type != "CNAME" && r.Type != "MX" && r.Type != "TXT" {
		return fmt.Errorf("unknown type: %s", r.Type)
	}
	if r.TTL < 0 {
		return fmt.Errorf("negative TTL")
	}
	if r.Value == "" {
		return fmt.Errorf("empty value")
	}
	return nil
}

func detectCycle(zone *Zone, name string) bool {
	visited := map[string]bool{}

	current := name
	for {
		if visited[current] {
			return true
		}
		visited[current] = true

		record, ok := zone.GetRecord(current)
		if !ok {
			return false
		}
		if record.Type != "CNAME" {
			return false
		}
		current = record.Value
	}
}

func (z *Zone) ValidateAll() []error {
	if z == nil {
		return []error{fmt.Errorf("nil zone")}
	}

	names := make([]string, 0, len(z.records))
	for name := range z.records {
		names = append(names, name)
	}
	sort.Strings(names) // Sort names for consistent error reporting, same as slices.sort()

	var errs []error
	for _, name := range names {
		r := z.records[name]
		if err := validateRecord(r); err != nil {
			errs = append(errs, err)
		}
	}
	for _, name := range names {
		r := z.records[name]
		if r != nil && r.Type == "CNAME" && detectCycle(z, r.Name) {
			errs = append(errs, fmt.Errorf("CNAME cycle detected: %s", r.Name))
		}
	}
	return errs
}

type Transfer struct {
	Records []Record
	Source  string
	Status  string
}

func (dst *Zone) TransferFrom(src *Zone, names []string) (*Transfer, error) {
	if dst == nil {
		return nil, fmt.Errorf("nil destination zone")
	}
	if src == nil {
		return nil, fmt.Errorf("nil source zone")
	}

	pending := make(map[string]*Record, len(names))
	records := make([]Record, 0, len(names))

	for _, name := range names {
		record, ok := src.GetRecord(name)
		if !ok {
			return nil, fmt.Errorf("record not found: %s", name)
		}

		if err := validateRecord(record); err != nil {
			return nil, fmt.Errorf("invalid record %s: %w", name, err)
		}

		pending[name] = record
		records = append(records, *record)
	}

	for _, name := range names {
		dst.AddRecord(pending[name])
	}

	return &Transfer{
		Records: records,
		Source:  "primary",
		Status:  "complete",
	}, nil
}

func main() {
	zone := NewZone()
	zone.AddRecord(&Record{Name: "api.example.com", Type: "A", Value: "93.184.216.34", TTL: 300})
	zone.AddRecord(&Record{Name: "cdn.example.com", Type: "CNAME", Value: "d1234.cloudfront.net", TTL: 3600})
	zone.AddRecord(&Record{Name: "mail.example.com", Type: "MX", Value: "10 smtp.example.com", TTL: 7200})

	output, err := resolve(zone, []string{"api.example.com", "cdn.example.com", "mail.example.com"})
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Print(output)
}
