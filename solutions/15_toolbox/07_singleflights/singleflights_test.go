package singleflights

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestSharesOneLoad(t *testing.T) {
	var calls atomic.Int32
	l := New(func(k string) (string, error) {
		calls.Add(1)
		time.Sleep(30 * time.Millisecond)
		return k + "!", nil
	})
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			if v, err := l.Get("a"); v != "a!" || err != nil {
				t.Errorf("Get = %q, %v", v, err)
			}
		})
	}
	wg.Wait()
	l.Get("a")
	if n := calls.Load(); n != 1 {
		t.Errorf("load was called %d times, want 1", n)
	}
}

func TestErrorsAreNotCached(t *testing.T) {
	calls := 0
	l := New(func(k string) (string, error) {
		if calls++; calls == 1 {
			return "", errors.New("hiccup")
		}
		return "fine", nil
	})
	if _, err := l.Get("a"); err == nil {
		t.Error("the first Get should report the error")
	}
	if v, err := l.Get("a"); v != "fine" || err != nil {
		t.Errorf("the second Get = %q, %v, want it to try again", v, err)
	}
}
