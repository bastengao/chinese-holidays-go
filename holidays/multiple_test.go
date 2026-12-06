package holidays

import (
	"testing"
	"time"
)

func TestNewMultipleQueryer(t *testing.T) {
	bundleQueryer, err := BundleQueryer()
	if err != nil {
		t.Error(err)
		t.FailNow()
	}

	cacheQueryer := newTestCacheQueryer(t)

	queryer := NewMultipleQueryer(cacheQueryer, bundleQueryer)
	d := time.Date(2019, 10, 1, 0, 0, 0, 0, location)
	r, err := queryer.IsHoliday(d)
	if err != nil {
		t.Error(err)
		t.FailNow()
	}
	if !r {
		t.Fail()
	}
}
