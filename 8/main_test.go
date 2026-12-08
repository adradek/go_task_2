package main

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestWaitWithoutTasks(t *testing.T) {
	wg := NewWaitingGroup()
	MustFinishQuickly(t, wg)
}

func TestWaitAfterDone(t *testing.T) {
	wg := NewWaitingGroup()
	wg.Add(1)
	wg.Done()
	MustFinishQuickly(t, wg)
}

func TestDoneWithZeroCounterPanics(t *testing.T) {
	wg := NewWaitingGroup()
	want := "WaitingGroup: negative counter"

	defer func() {
		got := recover()
		if got == nil {
			t.Fatal("Expected panic, but have not received")
		} else if got != want {
			t.Fatalf("Panic expected: %q, but got: %q", want, got)
		}
	}()
	wg.Done()
}

func TestWaitingGroupReuse(t *testing.T) {
	wg := NewWaitingGroup()

	for range 3 {
		wg.Add(2)
		wg.Done()
		wg.Done()
		wg.Add(0)
		MustFinishQuickly(t, wg)
	}
}

func TestWaitBlocksUntilAllDone(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		wg := NewWaitingGroup()
		wg.Add(2)

		finished := make(chan struct{})
		go func() {
			wg.Wait()
			close(finished)
		}()

		check := func(whenFinished func(), whenDefault func()) {
			synctest.Wait()
			select {
			case <-finished:
				whenFinished()
			default:
				whenDefault()
			}
		}
		earlyFinishError := func() {
			t.Fatal("Wait returned before all tasks completed")
		}
		noFinishError := func() {
			t.Fatal("Expected end of waiting, but it sill awaits")
		}
		doNothing := func() {}

		check(earlyFinishError, doNothing)
		wg.Done()
		check(earlyFinishError, doNothing)
		wg.Done()
		check(doNothing, noFinishError)
	})
}

func TestWaitingGroupConcurrent(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		wg := NewWaitingGroup()
		wg.Add(3)
		finished := make(chan struct{}, 2)

		for range 2 {
			go func() {
				wg.Wait()
				finished <- struct{}{}
			}()
		}

		check := func(whenFinished func(), whenDefault func()) {
			synctest.Wait()
			select {
			case <-finished:
				whenFinished()
			default:
				whenDefault()
			}
		}
		earlyFinishError := func() {
			t.Fatal("Wait returned before all tasks completed")
		}
		noFinishError := func() {
			t.Fatal("Expected end of waiting, but it sill awaits")
		}
		doNothing := func() {}

		check(earlyFinishError, doNothing)
		for range 3 {
			go func() { wg.Done() }()
		}

		check(doNothing, noFinishError) // первая горутина с Wait() отработала
		check(doNothing, noFinishError) // ... и вторая
	})
}

func MustFinishQuickly(t *testing.T, wg *WaitingGroup) {
	t.Helper()

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(200 * time.Millisecond):
		t.Fatal("Wait didn't return for an empty group")
	}
}
