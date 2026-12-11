package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestFormatRecordUsesOneTrailingDot(t *testing.T) {
	tests := []struct {
		name string
	}{
		{name: "api.example.com"},
		{name: "api.example.com."},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := formatRecord(&Record{Name: tt.name, Type: "A", Value: "192.0.2.1", TTL: 300})
			if !strings.HasPrefix(got, "api.example.com.") {
				t.Fatalf("formatRecord() = %q, want name with one trailing dot", got)
			}
			if strings.HasPrefix(got, "api.example.com..") {
				t.Fatalf("formatRecord() = %q, has duplicate trailing dot", got)
			}
			if !strings.HasSuffix(got, "192.0.2.1\n") {
				t.Fatalf("formatRecord() = %q, want value and newline", got)
			}
		})
	}
}

func TestResolve(t *testing.T) {
	zone := NewZone()
	zone.AddRecord(&Record{Name: "api.example.com", Type: "A", Value: "192.0.2.1", TTL: 300})

	got, err := resolve(zone, []string{"api.example.com"})
	if err != nil {
		t.Fatalf("resolve() error = %v", err)
	}
	if !strings.HasPrefix(got, ";; ANSWER SECTION:\napi.example.com.") {
		t.Fatalf("resolve() output = %q, want answer section and record", got)
	}
	if !strings.HasSuffix(got, "\n;; RECORDS: 1\n;; STATUS: NOERROR\n") {
		t.Fatalf("resolve() output = %q, want success summary", got)
	}
}

func TestResolveReturnsNXDOMAINWithoutPartialOutput(t *testing.T) {
	zone := NewZone()
	zone.AddRecord(&Record{Name: "api.example.com", Type: "A", Value: "192.0.2.1", TTL: 300})

	got, err := resolve(zone, []string{"api.example.com", "missing.example.com"})
	if err == nil || err.Error() != "NXDOMAIN: missing.example.com" {
		t.Fatalf("resolve() error = %v, want NXDOMAIN for missing name", err)
	}
	if got != "" {
		t.Fatalf("resolve() output = %q, want empty output on failure", got)
	}
}

func TestResolveRejectsNilZone(t *testing.T) {
	if _, err := resolve(nil, nil); err == nil || err.Error() != "nil zone" {
		t.Fatalf("resolve(nil, nil) error = %v, want nil zone", err)
	}
}

func TestZoneAddGetRemoveAndList(t *testing.T) {
	zone := NewZone()
	record := &Record{Name: "api.example.com", Type: "A", Value: "192.0.2.1", TTL: 300}
	zone.AddRecord(record)

	got, ok := zone.GetRecord(record.Name)
	if !ok || got != record {
		t.Fatalf("GetRecord() = (%p, %t), want (%p, true)", got, ok, record)
	}
	if records := zone.ListRecords(); len(records) != 1 || records[0] != record {
		t.Fatalf("ListRecords() = %v, want the added record", records)
	}
	if !zone.RemoveRecord(record.Name) {
		t.Fatal("RemoveRecord() = false, want true for existing record")
	}
	if _, ok := zone.GetRecord(record.Name); ok {
		t.Fatal("GetRecord() found a removed record")
	}
	if zone.RemoveRecord(record.Name) {
		t.Fatal("RemoveRecord() = true, want false for missing record")
	}
}

func TestValidateRecord(t *testing.T) {
	tests := []struct {
		name    string
		record  *Record
		wantErr string
	}{
		{name: "valid", record: &Record{Name: "api.example.com", Type: "A", Value: "192.0.2.1", TTL: 300}},
		{name: "nil", wantErr: "nil record"},
		{name: "empty name", record: &Record{Type: "A", Value: "192.0.2.1"}, wantErr: "empty name"},
		{name: "unknown type", record: &Record{Name: "api.example.com", Type: "AAAA", Value: "::1"}, wantErr: "unknown type: AAAA"},
		{name: "negative TTL", record: &Record{Name: "api.example.com", Type: "A", Value: "192.0.2.1", TTL: -1}, wantErr: "negative TTL"},
		{name: "empty value", record: &Record{Name: "api.example.com", Type: "A", TTL: 300}, wantErr: "empty value"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateRecord(tt.record)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("validateRecord() error = %v, want nil", err)
				}
				return
			}
			if err == nil || err.Error() != tt.wantErr {
				t.Fatalf("validateRecord() error = %v, want %q", err, tt.wantErr)
			}
		})
	}
}

func TestValidateAllReturnsErrorsInStableOrder(t *testing.T) {
	zone := &Zone{records: map[string]*Record{
		"z-unknown": {Name: "z-unknown", Type: "AAAA", Value: "::1"},
		"a-empty":   {Type: "A", Value: "192.0.2.1"},
		"b-cycle":   {Name: "b-cycle", Type: "CNAME", Value: "a-cycle"},
		"a-cycle":   {Name: "a-cycle", Type: "CNAME", Value: "b-cycle"},
	}}

	var first []string
	for attempt := 0; attempt < 10; attempt++ {
		errs := zone.ValidateAll()
		messages := make([]string, len(errs))
		for i, err := range errs {
			messages[i] = err.Error()
		}
		if attempt == 0 {
			first = messages
			continue
		}
		if !reflect.DeepEqual(messages, first) {
			t.Fatalf("ValidateAll() errors = %v on attempt %d, want stable order %v", messages, attempt, first)
		}
	}

	want := []string{"empty name", "unknown type: AAAA", "CNAME cycle detected: a-cycle", "CNAME cycle detected: b-cycle"}
	if !reflect.DeepEqual(first, want) {
		t.Fatalf("ValidateAll() errors = %v, want %v", first, want)
	}
}

func TestValidateAllHandlesNilZoneAndNilRecord(t *testing.T) {
	if errs := (*Zone)(nil).ValidateAll(); len(errs) != 1 || errs[0].Error() != "nil zone" {
		t.Fatalf("(*Zone)(nil).ValidateAll() = %v, want nil zone error", errs)
	}

	zone := &Zone{records: map[string]*Record{"nil": nil}}
	if errs := zone.ValidateAll(); len(errs) != 1 || errs[0].Error() != "nil record" {
		t.Fatalf("ValidateAll() = %v, want nil record error", errs)
	}
}

func TestCacheExpiresEntriesAndCountRemovesThem(t *testing.T) {
	now := 100
	cache := NewCache(func() int { return now })
	cache.Store(&Record{Name: "short.example.com", Type: "A", Value: "192.0.2.1", TTL: 10})
	cache.Store(&Record{Name: "long.example.com", Type: "A", Value: "192.0.2.2", TTL: 20})

	now = 109
	if _, ok := cache.Lookup("short.example.com"); !ok {
		t.Fatal("Lookup() missed an entry before its TTL elapsed")
	}

	now = 110
	if count := cache.Count(); count != 1 {
		t.Fatalf("Count() = %d, want 1 live entry", count)
	}
	if _, ok := cache.Lookup("short.example.com"); ok {
		t.Fatal("Lookup() found an entry at its expiration time")
	}
	if _, ok := cache.entries["short.example.com"]; ok {
		t.Fatal("expired entry remains in cache after Count()")
	}

	now = 120
	if count := cache.Count(); count != 0 {
		t.Fatalf("Count() = %d, want 0 after all entries expire", count)
	}
}

func TestCacheLookupEvictsExpiredEntry(t *testing.T) {
	now := 50
	cache := NewCache(func() int { return now })
	cache.Store(&Record{Name: "api.example.com", Type: "A", Value: "192.0.2.1", TTL: 5})

	now = 55
	if _, ok := cache.Lookup("api.example.com"); ok {
		t.Fatal("Lookup() found an entry at its expiration time")
	}
	if count := cache.Count(); count != 0 {
		t.Fatalf("Count() = %d, want 0 after lookup evicted the entry", count)
	}
}

func TestCacheHandlesExpirationThresholdOverflow(t *testing.T) {
	maxInt := int(^uint(0) >> 1)
	now := maxInt
	cache := NewCache(func() int { return now })
	cache.entries["api.example.com"] = &CacheEntry{
		Record:  &Record{Name: "api.example.com", Type: "A", Value: "192.0.2.1", TTL: 10},
		AddedAt: maxInt - 5,
	}

	if count := cache.Count(); count != 1 {
		t.Fatalf("Count() = %d, want unexpired entry when expiration time exceeds int range", count)
	}
}

func TestTransferFailurePreservesDestinationRecords(t *testing.T) {
	tests := []struct {
		name      string
		names     []string
		source    []*Record
		wantError string
	}{
		{
			name:      "missing record",
			names:     []string{"existing.example.com", "missing.example.com"},
			source:    []*Record{{Name: "existing.example.com", Type: "A", Value: "192.0.2.2", TTL: 300}},
			wantError: "record not found: missing.example.com",
		},
		{
			name:      "invalid record",
			names:     []string{"existing.example.com", "invalid.example.com"},
			source:    []*Record{{Name: "existing.example.com", Type: "A", Value: "192.0.2.2", TTL: 300}, {Name: "invalid.example.com", Type: "AAAA", Value: "::1", TTL: 300}},
			wantError: "invalid record invalid.example.com: unknown type: AAAA",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dst := NewZone()
			oldRecord := &Record{Name: "existing.example.com", Type: "A", Value: "192.0.2.1", TTL: 300}
			dst.AddRecord(oldRecord)
			src := NewZone()
			for _, record := range tt.source {
				src.AddRecord(record)
			}

			transfer, err := dst.TransferFrom(src, tt.names)
			if err == nil || err.Error() != tt.wantError {
				t.Fatalf("TransferFrom() error = %v, want %q", err, tt.wantError)
			}
			if transfer != nil {
				t.Fatalf("TransferFrom() = %v, want nil transfer on failure", transfer)
			}
			if got, ok := dst.GetRecord(oldRecord.Name); !ok || got != oldRecord {
				t.Fatalf("destination record = (%v, %t), want original record %p", got, ok, oldRecord)
			}
			if _, ok := dst.GetRecord("invalid.example.com"); ok {
				t.Fatal("destination was partially modified after failed transfer")
			}
		})
	}
}

func TestTransferFromCommitsValidatedRecords(t *testing.T) {
	src := NewZone()
	record := &Record{Name: "api.example.com", Type: "A", Value: "192.0.2.1", TTL: 300}
	src.AddRecord(record)
	dst := NewZone()

	transfer, err := dst.TransferFrom(src, []string{record.Name})
	if err != nil {
		t.Fatalf("TransferFrom() error = %v", err)
	}
	if transfer.Status != "complete" || transfer.Source != "primary" {
		t.Fatalf("TransferFrom() result = %+v, want completed primary transfer", transfer)
	}
	if !reflect.DeepEqual(transfer.Records, []Record{*record}) {
		t.Fatalf("TransferFrom() records = %+v, want source record", transfer.Records)
	}
	if got, ok := dst.GetRecord(record.Name); !ok || got != record {
		t.Fatalf("destination record = (%v, %t), want transferred record %p", got, ok, record)
	}
}

func TestTransferFromRejectsNilZones(t *testing.T) {
	zone := NewZone()
	if _, err := zone.TransferFrom(nil, nil); err == nil || err.Error() != "nil source zone" {
		t.Fatalf("TransferFrom(nil, nil) error = %v, want nil source zone", err)
	}
	if _, err := (*Zone)(nil).TransferFrom(zone, nil); err == nil || err.Error() != "nil destination zone" {
		t.Fatalf("nil destination TransferFrom() error = %v, want nil destination zone", err)
	}
}
