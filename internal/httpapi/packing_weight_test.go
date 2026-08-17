package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func seedVoyageForWeight(t *testing.T, srv *httptest.Server, number string) string {
	t.Helper()
	departure := time.Date(2026, 10, 1, 8, 0, 0, 0, time.UTC)
	cutoff := time.Date(2026, 9, 25, 8, 0, 0, 0, time.UTC)
	resp, body := doJSON(t, srv, "POST", "/api/v1/voyages", map[string]any{
		"vessel_name":   "Arctic Sea",
		"voyage_number": number,
		"departure_at":  departure.Format(time.RFC3339),
		"cutoff_at":     cutoff.Format(time.RFC3339),
		"destinations":  []string{"Rotterdam", "Hamburg", "Gdynia"},
		"dg_capacity":   4,
		"gen_capacity":  4,
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create voyage: status %d body %v", resp.StatusCode, body)
	}
	return body["id"].(string)
}

func createBookingForWeight(t *testing.T, srv *httptest.Server, voyageID, container, cargoType string) string {
	t.Helper()
	resp, body := doJSON(t, srv, "POST", "/api/v1/bookings", map[string]any{
		"idempotency_key": container,
		"cargo_owner_id":  "OWNER-" + container,
		"voyage_id":       voyageID,
		"container_id":    container,
		"cargo_type":      cargoType,
		"description":     "cargo " + container,
		"weight_kg":       1000,
		"un_number":       "UN3480",
		"destination":     "Rotterdam",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create booking %s: status %d body %v", container, resp.StatusCode, body)
	}
	return body["id"].(string)
}

// listBookings decodes the booking list endpoint.
func listBookings(t *testing.T, srv *httptest.Server) []map[string]any {
	t.Helper()
	req, err := http.NewRequest("GET", srv.URL+"/api/v1/bookings", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("list bookings: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list bookings: status %d", resp.StatusCode)
	}
	var out []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode booking list: %v", err)
	}
	return out
}

// TestBookingDetailBeforeDocumentsSubmitted asserts a freshly created booking,
// which has no packing list yet, can still be read back.
func TestBookingDetailBeforeDocumentsSubmitted(t *testing.T) {
	srv, _ := newTestServer(t)
	voyageID := seedVoyageForWeight(t, srv, "AE-200")
	id := createBookingForWeight(t, srv, voyageID, "CNTR-A", "battery")

	resp, body := doJSON(t, srv, "GET", "/api/v1/bookings/"+id, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("get booking: status %d body %v", resp.StatusCode, body)
	}
	if body["state"] != "initiated" {
		t.Fatalf("state = %v, want initiated", body["state"])
	}
	if body["has_packing_list"] != false {
		t.Fatalf("has_packing_list = %v, want false", body["has_packing_list"])
	}
	if body["packing_weight_kg"] != float64(0) {
		t.Fatalf("packing_weight_kg = %v, want 0", body["packing_weight_kg"])
	}
}

// TestBookingListBeforeDocumentsSubmitted asserts the list endpoint copes with
// bookings that have no packing list.
func TestBookingListBeforeDocumentsSubmitted(t *testing.T) {
	srv, _ := newTestServer(t)
	voyageID := seedVoyageForWeight(t, srv, "AE-201")
	createBookingForWeight(t, srv, voyageID, "CNTR-A", "battery")
	createBookingForWeight(t, srv, voyageID, "CNTR-B", "photovoltaic")

	list := listBookings(t, srv)
	if len(list) != 2 {
		t.Fatalf("booking count = %d, want 2", len(list))
	}
	for _, b := range list {
		if b["packing_weight_kg"] != float64(0) {
			t.Fatalf("booking %v packing_weight_kg = %v, want 0", b["id"], b["packing_weight_kg"])
		}
	}
}

// TestBookingWeightAfterDocumentsSubmitted asserts the declared weight is
// aggregated from the packing-list items.
func TestBookingWeightAfterDocumentsSubmitted(t *testing.T) {
	srv, _ := newTestServer(t)
	voyageID := seedVoyageForWeight(t, srv, "AE-202")
	id := createBookingForWeight(t, srv, voyageID, "CNTR-A", "battery")

	cert := map[string]any{
		"id":         "DGC-A",
		"un_number":  "UN3480",
		"issued_at":  time.Date(2026, 8, 1, 8, 0, 0, 0, time.UTC).Format(time.RFC3339),
		"expires_at": time.Date(2027, 8, 1, 8, 0, 0, 0, time.UTC).Format(time.RFC3339),
	}
	pack := map[string]any{"items": []map[string]any{
		{"description": "battery pallet", "quantity": 3, "weight_kg": 250},
		{"description": "spare cells", "quantity": 2, "weight_kg": 125.5},
	}}
	resp, body := doJSON(t, srv, "POST", "/api/v1/bookings/"+id+"/documents", map[string]any{
		"forwarder_id":   "FWD-1",
		"dg_certificate": cert,
		"packing_list":   pack,
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("submit docs: status %d body %v", resp.StatusCode, body)
	}
	if body["packing_weight_kg"] != float64(1001) {
		t.Fatalf("packing_weight_kg = %v, want 1001", body["packing_weight_kg"])
	}

	resp, body = doJSON(t, srv, "GET", "/api/v1/bookings/"+id, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("get booking: status %d body %v", resp.StatusCode, body)
	}
	if body["has_packing_list"] != true {
		t.Fatalf("has_packing_list = %v, want true", body["has_packing_list"])
	}
	if body["packing_weight_kg"] != float64(1001) {
		t.Fatalf("packing_weight_kg = %v, want 1001", body["packing_weight_kg"])
	}
}

// TestBookingListMixedDocumentStates asserts a list containing both documented
// and undocumented bookings is served correctly.
func TestBookingListMixedDocumentStates(t *testing.T) {
	srv, _ := newTestServer(t)
	voyageID := seedVoyageForWeight(t, srv, "AE-203")
	withDocs := createBookingForWeight(t, srv, voyageID, "CNTR-A", "battery")
	createBookingForWeight(t, srv, voyageID, "CNTR-B", "battery")

	cert := map[string]any{
		"id":         "DGC-A",
		"un_number":  "UN3480",
		"issued_at":  time.Date(2026, 8, 1, 8, 0, 0, 0, time.UTC).Format(time.RFC3339),
		"expires_at": time.Date(2027, 8, 1, 8, 0, 0, 0, time.UTC).Format(time.RFC3339),
	}
	pack := map[string]any{"items": []map[string]any{{"description": "battery", "quantity": 4, "weight_kg": 500}}}
	if resp, body := doJSON(t, srv, "POST", "/api/v1/bookings/"+withDocs+"/documents", map[string]any{
		"forwarder_id":   "FWD-1",
		"dg_certificate": cert,
		"packing_list":   pack,
	}); resp.StatusCode != http.StatusOK {
		t.Fatalf("submit docs: status %d body %v", resp.StatusCode, body)
	}

	list := listBookings(t, srv)
	if len(list) != 2 {
		t.Fatalf("booking count = %d, want 2", len(list))
	}
	weights := map[string]float64{}
	for _, b := range list {
		weights[b["id"].(string)] = b["packing_weight_kg"].(float64)
	}
	if weights[withDocs] != 2000 {
		t.Fatalf("documented booking weight = %v, want 2000", weights[withDocs])
	}
	for id, w := range weights {
		if id != withDocs && w != 0 {
			t.Fatalf("undocumented booking %s weight = %v, want 0", id, w)
		}
	}
}

// TestBookingWeightWithEmptyPackingList asserts an empty item list reports zero.
func TestBookingWeightWithEmptyPackingList(t *testing.T) {
	srv, _ := newTestServer(t)
	voyageID := seedVoyageForWeight(t, srv, "AE-204")
	id := createBookingForWeight(t, srv, voyageID, "CNTR-A", "photovoltaic")

	resp, body := doJSON(t, srv, "POST", "/api/v1/bookings/"+id+"/documents", map[string]any{
		"forwarder_id": "FWD-1",
		"packing_list": map[string]any{"items": []map[string]any{}},
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("submit docs: status %d body %v", resp.StatusCode, body)
	}
	if body["packing_weight_kg"] != float64(0) {
		t.Fatalf("packing_weight_kg = %v, want 0", body["packing_weight_kg"])
	}
}
