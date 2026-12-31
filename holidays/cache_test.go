package holidays

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func newTestCacheQueryer(t *testing.T) Queryer {
	t.Helper()
	queryer, err := NewCacheQueryer()
	if err != nil {
		t.Skipf("online data source unavailable: %v", err)
	}
	if queryer == nil {
		t.Fatal("NewCacheQueryer returned nil queryer")
	}
	return queryer
}

func TestNewCacheQueryer(t *testing.T) {
	queryer := newTestCacheQueryer(t)

	d := time.Date(2019, 10, 1, 0, 0, 0, 0, location)
	r, err := queryer.IsHoliday(d)
	if err != nil {
		t.Error(err)
	}
	if !r {
		t.Fail()
	}
}

func TestNewCacheQueryer_update(t *testing.T) {
	queryer := newTestCacheQueryer(t)

	cache, ok := queryer.(*cache)
	if !ok {
		t.Fatal("queryer is not *cache")
	}
	err := cache.update()
	if err != nil {
		t.Error(err)
		t.FailNow()
	}

	d := time.Date(2019, 10, 1, 0, 0, 0, 0, location)
	r, err := queryer.IsHoliday(d)
	if err != nil {
		t.Error(err)
	}
	if !r {
		t.Fail()
	}
}

func TestDownloadData(t *testing.T) {
	const modified = "Thu, 01 Jan 1970 00:00:00 GMT"
	for _, tc := range []struct {
		name     string
		status   int
		first    string
		repeat   bool
		requests int32
	}{
		{"valid", 200, "[]", false, 1},
		{"empty", 200, "", false, 2},
		{"truncated", 200, "[{", false, 2},
		{"still truncated", 200, "[{", true, 2},
		{"unchanged", 304, "", false, 1},
		{"error", 503, "", false, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var requests int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("If-Modified-Since") != modified {
					t.Error("missing If-Modified-Since")
				}
				n := atomic.AddInt32(&requests, 1)
				w.Header().Set("Last-Modified", modified)
				w.WriteHeader(tc.status)
				if n == 1 || tc.repeat {
					w.Write([]byte(tc.first))
				} else {
					w.Write([]byte("[]"))
				}
			}))
			defer server.Close()

			data, mtime, err := downloadData(server.URL, modified)
			if got := atomic.LoadInt32(&requests); got != tc.requests {
				t.Errorf("got %d requests, want %d", got, tc.requests)
			}
			if tc.status == 304 && err != errNotModified {
				t.Errorf("got %v, want errNotModified", err)
			}
			if tc.status != 200 {
				if err == nil {
					t.Error("expected an error")
				}
				return
			}
			if err != nil || mtime != modified {
				t.Fatalf("unexpected result: mtime %q, err %v", mtime, err)
			}
			_, err = newBookFromEntries(data)
			if (err != nil) != tc.repeat {
				t.Fatalf("unexpected parse result for %q: %v", data, err)
			}
		})
	}
}
