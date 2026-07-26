package sync_test

import (
	"errors"
	"fmt"
	stdsync "sync"
	"testing"
	"time"

	"github.com/ikascrew/core/sync"
)

func TestTenGroup(t *testing.T) {

	start := time.Now()
	wait := sync.NewGroup(10)
	for i := 0; i < 100; i++ {
		wait.Add()
		go func(idx int) {
			defer wait.Done()
			fmt.Println(idx, time.Now())
			time.Sleep(time.Millisecond * 100)
		}(i)
	}

	wait.Wait()
	end := time.Now()

	if errs := wait.Errors(); errs != nil {
		t.Error("wait want not error")
	}

	diff := end.Sub(start)

	if diff.Milliseconds() <= int64(1000) {
		t.Error("error 1 second")
	}

	if diff.Milliseconds() > int64(1500) {
		t.Error("error 1.5 second")
	}

}

func TestZeroGroup(t *testing.T) {
	start := time.Now()
	wait := sync.NewGroup(0)
	for i := 0; i < 100; i++ {
		wait.Add()
		go func(idx int) {
			defer wait.Done()
			fmt.Println(idx, time.Now())
			time.Sleep(time.Millisecond * 100)
		}(i)
	}

	wait.Wait()
	end := time.Now()

	if errs := wait.Errors(); errs != nil {
		t.Error("wait want not error")
	}

	diff := end.Sub(start)
	if diff.Milliseconds() > int64(500) {
		t.Error("error 1 second")
	}

}

// Errors は AddError が一度も呼ばれなければ nil を返す
func TestErrorsNilWhenNoError(t *testing.T) {
	g := sync.NewGroup(0)
	g.Add()
	g.Done()
	g.Wait()

	if errs := g.Errors(); errs != nil {
		t.Errorf("want nil, got %v", errs)
	}
}

// AddError で記録したエラーが Errors() に順番どおり反映される(エラー伝播)
func TestAddErrorPropagation(t *testing.T) {
	g := sync.NewGroup(0)

	e1 := errors.New("err1")
	e2 := errors.New("err2")

	g.AddError(e1)
	g.AddError(e2)

	errs := g.Errors()
	if len(errs) != 2 {
		t.Fatalf("want 2 errors, got %d: %v", len(errs), errs)
	}
	if errs[0] != e1 || errs[1] != e2 {
		t.Errorf("errors not in order: %v", errs)
	}
}

// Goroutine 内で失敗したものだけが AddError で記録され、Wait 後に
// (Wait によって goroutine の完了が happens-before で保証されるので)
// 安全に参照できることを確認する。AddError 自体は排他制御されていない
// ため、呼び出し側で mutex により直列化する
func TestConcurrentAddErrorPropagation(t *testing.T) {
	g := sync.NewGroup(10)

	var mu stdsync.Mutex
	const total = 50
	wantErrs := 0

	for i := 0; i < total; i++ {
		g.Add()
		go func(idx int) {
			defer g.Done()
			if idx%3 == 0 {
				mu.Lock()
				g.AddError(fmt.Errorf("error at %d", idx))
				mu.Unlock()
			}
		}(i)
	}
	g.Wait()

	for i := 0; i < total; i++ {
		if i%3 == 0 {
			wantErrs++
		}
	}

	errs := g.Errors()
	if len(errs) != wantErrs {
		t.Fatalf("want %d errors, got %d: %v", wantErrs, len(errs), errs)
	}
}

// semaphore の上限(num)を超えて同時実行されないことを検証する
func TestGroupLimitsConcurrency(t *testing.T) {
	const limit = 3
	const total = 20

	g := sync.NewGroup(limit)

	var mu stdsync.Mutex
	current := 0
	max := 0

	for i := 0; i < total; i++ {
		g.Add()
		go func() {
			defer g.Done()

			mu.Lock()
			current++
			if current > max {
				max = current
			}
			mu.Unlock()

			time.Sleep(time.Millisecond * 20)

			mu.Lock()
			current--
			mu.Unlock()
		}()
	}
	g.Wait()

	if max > limit {
		t.Errorf("concurrency exceeded limit: max=%d limit=%d", max, limit)
	}
}
