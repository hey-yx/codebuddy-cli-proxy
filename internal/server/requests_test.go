package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleListRequestsPaginationAndFilter(t *testing.T) {
	srv := New(nil, nil, nil)
	for i := 1; i <= 250; i++ {
		status := http.StatusOK
		errMsg := ""
		model := "glm-5.0-turbo"
		if i%5 == 0 {
			status = http.StatusBadGateway
			errMsg = fmt.Sprintf("upstream boom %d", i)
			model = "minimax-m2.5"
		}
		srv.recordRequest(RequestLog{
			ID:          fmt.Sprintf("req-%d", i),
			Time:        int64(1700000000 + i),
			Model:       model,
			UID:         fmt.Sprintf("uid-%d", i%3),
			AccountName: fmt.Sprintf("acc-%d", i%3),
			Status:      status,
			Error:       errMsg,
		})
	}

	readPage := func(query string) struct {
		Requests []RequestLog `json:"requests"`
		Total    int          `json:"total"`
		Retained int          `json:"retained"`
		MaxLogs  int          `json:"maxLogs"`
		Limit    int          `json:"limit"`
		Offset   int          `json:"offset"`
		HasMore  bool         `json:"hasMore"`
	} {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/api/admin/requests"+query, nil)
		rec := httptest.NewRecorder()
		srv.handleListRequests(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s status = %d", query, rec.Code)
		}
		var out struct {
			Requests []RequestLog `json:"requests"`
			Total    int          `json:"total"`
			Retained int          `json:"retained"`
			MaxLogs  int          `json:"maxLogs"`
			Limit    int          `json:"limit"`
			Offset   int          `json:"offset"`
			HasMore  bool         `json:"hasMore"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("unmarshal %s: %v", query, err)
		}
		return out
	}

	// Default returns 200 items with full total=250 and hasMore=true.
	p1 := readPage("")
	if len(p1.Requests) != 200 || p1.Total != 250 || p1.Retained != 250 || !p1.HasMore {
		t.Fatalf("unexpected default page: len=%d total=%d retained=%d hasMore=%v", len(p1.Requests), p1.Total, p1.Retained, p1.HasMore)
	}
	if p1.MaxLogs != maxRequestLogs {
		t.Fatalf("expected maxLogs=%d, got %d", maxRequestLogs, p1.MaxLogs)
	}
	if p1.Requests[0].ID != "req-250" {
		t.Fatalf("expected newest first (req-250), got %s", p1.Requests[0].ID)
	}

	// Second page returns remaining 50 items.
	p2 := readPage("?limit=200&page=2")
	if len(p2.Requests) != 50 || p2.Offset != 200 || p2.HasMore {
		t.Fatalf("unexpected page 2: len=%d offset=%d hasMore=%v", len(p2.Requests), p2.Offset, p2.HasMore)
	}
	if p2.Requests[0].ID != "req-50" || p2.Requests[49].ID != "req-1" {
		t.Fatalf("unexpected page 2 bounds: first=%s last=%s", p2.Requests[0].ID, p2.Requests[49].ID)
	}

	// Server-side status=err filter finds all 50 errors across the full log pool.
	errs := readPage("?status=err&limit=100")
	if errs.Total != 50 || len(errs.Requests) != 50 || errs.Retained != 250 {
		t.Fatalf("unexpected err filter: len=%d total=%d retained=%d", len(errs.Requests), errs.Total, errs.Retained)
	}

	// Server-side status=ok filter finds 200 ok requests.
	oks := readPage("?status=ok&limit=50")
	if oks.Total != 200 || len(oks.Requests) != 50 || !oks.HasMore {
		t.Fatalf("unexpected ok filter: len=%d total=%d hasMore=%v", len(oks.Requests), oks.Total, oks.HasMore)
	}

	// Keyword search matches error text beyond the first 200 entries.
	searched := readPage("?q=boom%205")
	if searched.Total != 3 || searched.Requests[2].ID != "req-5" {
		t.Fatalf("expected 3 matches ending with req-5 for keyword 'boom 5', got total=%d reqs=%v", searched.Total, searched.Requests)
	}
}
