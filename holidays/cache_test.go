package holidays

import (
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
