package zoneee

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/libdns/libdns"
)

const baseURL = "https://api.zone.eu/v2"

type zoneRecord struct {
	ID          string `json:"id,omitempty"`
	Name        string `json:"name"`
	Destination string `json:"destination"`
	ResourceURL string `json:"resource_url,omitempty"`
	Delete      bool   `json:"delete,omitempty"`
	Modify      bool   `json:"modify,omitempty"`
}

// zoneName strips the trailing dot from a zone string.
func zoneName(zone string) string {
	return strings.TrimSuffix(zone, ".")
}

// toAbsolute converts a libdns relative name to an absolute FQDN without trailing dot,
// suitable for the Zone.ee API.
func toAbsolute(name, zone string) string {
	fqdn := libdns.AbsoluteName(name, zone)
	return strings.TrimSuffix(fqdn, ".")
}

// toRelative converts a Zone.ee API name (FQDN without trailing dot) to a
// libdns relative name.
func toRelative(apiName, zone string) string {
	return libdns.RelativeName(apiName+".", zone)
}

// toLibdns converts a Zone.ee zoneRecord to a libdns.TXT record.
// The Zone.ee record ID is stored in ProviderData for efficient deletion.
func toLibdns(r zoneRecord, zone string) libdns.TXT {
	return libdns.TXT{
		Name:         toRelative(r.Name, zone),
		Text:         r.Destination,
		ProviderData: r.ID,
	}
}

// doRequest performs an HTTP request against the Zone.ee API with Basic Auth.
func (p *Provider) doRequest(ctx context.Context, method, url string, body interface{}) (*http.Response, error) {
	var reqBody io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshaling request body: %w", err)
		}
		reqBody = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, reqBody)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	req.SetBasicAuth(p.Username, p.APIKey)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing request: %w", err)
	}

	return resp, nil
}

// getRecords fetches all TXT records for the given zone from Zone.ee.
func (p *Provider) getRecords(ctx context.Context, zone string) ([]zoneRecord, error) {
	zn := zoneName(zone)
	url := fmt.Sprintf("%s/dns/%s/txt", baseURL, zn)

	resp, err := p.doRequest(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status %d from Zone.ee: %s", resp.StatusCode, string(body))
	}

	var records []zoneRecord
	if err := json.NewDecoder(resp.Body).Decode(&records); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	return records, nil
}

// createRecord creates a new TXT record in the given zone.
func (p *Provider) createRecord(ctx context.Context, zone string, rec libdns.Record) (zoneRecord, error) {
	zn := zoneName(zone)
	url := fmt.Sprintf("%s/dns/%s/txt", baseURL, zn)

	rr := rec.RR()
	payload := struct {
		Name        string `json:"name"`
		Destination string `json:"destination"`
	}{
		Name:        toAbsolute(rr.Name, zone),
		Destination: rr.Data,
	}

	resp, err := p.doRequest(ctx, http.MethodPost, url, payload)
	if err != nil {
		return zoneRecord{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return zoneRecord{}, fmt.Errorf("unexpected status %d from Zone.ee: %s", resp.StatusCode, string(body))
	}

	var created []zoneRecord
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		return zoneRecord{}, fmt.Errorf("decoding response: %w", err)
	}
	if len(created) == 0 {
		return zoneRecord{}, fmt.Errorf("no records returned after creation")
	}

	return created[0], nil
}

// deleteRecord deletes a TXT record from the given zone.
// If rec is a TXT with a ProviderData ID, that ID is used directly.
// Otherwise it looks up the record by name and value.
func (p *Provider) deleteRecord(ctx context.Context, zone string, rec libdns.Record) error {
	var id string
	if txt, ok := rec.(libdns.TXT); ok {
		if pdStr, ok := txt.ProviderData.(string); ok {
			id = pdStr
		}
	}

	if id == "" {
		rr := rec.RR()
		existing, err := p.getRecords(ctx, zone)
		if err != nil {
			return fmt.Errorf("looking up records for deletion: %w", err)
		}

		absName := toAbsolute(rr.Name, zone)
		found := false
		for _, r := range existing {
			if r.Name == absName && r.Destination == rr.Data {
				id = r.ID
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("record not found: name=%q value=%q", rr.Name, rr.Data)
		}
	}

	zn := zoneName(zone)
	url := fmt.Sprintf("%s/dns/%s/txt/%s", baseURL, zn, id)

	resp, err := p.doRequest(ctx, http.MethodDelete, url, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status %d from Zone.ee: %s", resp.StatusCode, string(body))
	}

	return nil
}
