package zoneee

import (
	"context"

	"github.com/libdns/libdns"
)

// Provider implements libdns DNS record management for Zone.ee.
type Provider struct {
	// Username is the Zone.ee account username (ZoneID username).
	Username string `json:"username"`
	// APIKey is the Zone.ee API key used as the HTTP Basic Auth password.
	APIKey string `json:"api_key"`
}

// GetRecords returns all TXT records for the given zone.
// zone must have a trailing dot (e.g. "example.com.").
func (p *Provider) GetRecords(ctx context.Context, zone string) ([]libdns.Record, error) {
	raw, err := p.getRecords(ctx, zone)
	if err != nil {
		return nil, err
	}

	records := make([]libdns.Record, 0, len(raw))
	for _, r := range raw {
		records = append(records, toLibdns(r, zone))
	}

	return records, nil
}

// AppendRecords creates the given records in the zone and returns the created records.
// zone must have a trailing dot (e.g. "example.com.").
func (p *Provider) AppendRecords(ctx context.Context, zone string, records []libdns.Record) ([]libdns.Record, error) {
	created := make([]libdns.Record, 0, len(records))

	for _, rec := range records {
		zr, err := p.createRecord(ctx, zone, rec)
		if err != nil {
			return created, err
		}
		created = append(created, toLibdns(zr, zone))
	}

	return created, nil
}

// DeleteRecords deletes the given records from the zone.
// zone must have a trailing dot (e.g. "example.com.").
// If a record has no ID, it is looked up by name and value.
func (p *Provider) DeleteRecords(ctx context.Context, zone string, records []libdns.Record) ([]libdns.Record, error) {
	deleted := make([]libdns.Record, 0, len(records))

	for _, rec := range records {
		if err := p.deleteRecord(ctx, zone, rec); err != nil {
			return deleted, err
		}
		deleted = append(deleted, rec)
	}

	return deleted, nil
}

// Compile-time interface checks.
var (
	_ libdns.RecordGetter   = (*Provider)(nil)
	_ libdns.RecordAppender = (*Provider)(nil)
	_ libdns.RecordDeleter  = (*Provider)(nil)
)
