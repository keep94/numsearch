package numsearch

import (
	"context"
	"errors"
	"iter"
	"slices"
	"sync"
	"testing"

	"github.com/keep94/itertools"
	"github.com/stretchr/testify/assert"
)

func TestAll(t *testing.T) {
	s := newFixed("1234567890123456789012345678901234567890")
	pattern := Ints(3, 4)
	iterator := All(s, pattern)
	assert.Equal(t, []int{2, 12, 22, 32}, slices.Collect(iterator))
	assert.Equal(t, []int{2, 12, 22, 32}, slices.Collect(iterator))
	posits, err := FirstNWithContext(context.Background(), s, pattern, 0)
	assert.NoError(t, err)
	assert.Equal(t, []int{2, 12, 22, 32}, posits)
}

func TestFirstNWithContextPrimer(t *testing.T) {
	s := &searchablePrimer{
		newFixed("1234567890123456789012345678901234567890"),
		&primerImpl{},
	}
	pattern := Ints(3, 4)
	posits, err := FirstNWithContext(context.Background(), s, pattern, 0)
	assert.NoError(t, err)
	assert.Equal(t, []int{2, 12, 22, 32}, posits)
}

func TestFirstNWithContextPrimerError(t *testing.T) {
	s := &searchablePrimer{
		newFixed("1234567890123456789012345678901234567890"),
		&primerImpl{Result: errors.New("An error")},
	}
	pattern := Ints(3, 4)
	posits, err := FirstNWithContext(context.Background(), s, pattern, 0)
	assert.Error(t, err)
	assert.Nil(t, posits)
}

func TestBackwardOverlap(t *testing.T) {
	n := newFixed("35353535")
	iterator := Backward(n, String("3535"))
	assert.Equal(t, []int{4, 2, 0}, slices.Collect(iterator))
	assert.Equal(t, []int{4, 2, 0}, slices.Collect(iterator))
}

func TestAllOverlap(t *testing.T) {
	n := newRepeating("35")
	iterator := All(n, String("3535"))
	assert.Equal(t, []int{0, 2, 4}, take(iterator, 3))
	assert.Equal(t, []int{0, 2, 4}, take(iterator, 3))
}

func TestAllOverlapWithStart(t *testing.T) {
	n := newRepeating("35").WithStart(99)
	pattern := String("3535")
	iterator := All(n, pattern)
	assert.Equal(t, []int{100, 102, 104}, take(iterator, 3))
	assert.Equal(t, []int{100, 102, 104}, take(iterator, 3))
	posits, err := FirstNWithContext(context.Background(), n, pattern, 3)
	assert.NoError(t, err)
	assert.Equal(t, []int{100, 102, 104}, posits)
}

func TestAllEmptyPattern(t *testing.T) {
	n := newRepeating("1234567890")
	iterator := All(n, Pattern{})
	assert.Equal(t, []int{0, 1, 2, 3}, take(iterator, 4))
	assert.Equal(t, []int{0, 1, 2, 3}, take(iterator, 4))
	posits, err := FirstNWithContext(context.Background(), n, Pattern{}, 4)
	assert.NoError(t, err)
	assert.Equal(t, []int{0, 1, 2, 3}, posits)
}

func TestAllEmptyPatternWithStart(t *testing.T) {
	n := newRepeating("1234567890").WithStart(100)
	iterator := All(n, Pattern{})
	assert.Equal(t, []int{100, 101, 102, 103}, take(iterator, 4))
	assert.Equal(t, []int{100, 101, 102, 103}, take(iterator, 4))
}

func TestBackward(t *testing.T) {
	s := newFixed("1234567890123456789012345678901234567890")
	pattern := Ints(3, 4)
	iterator := Backward(s, pattern)
	assert.Equal(t, []int{32, 22, 12, 2}, slices.Collect(iterator))
	assert.Equal(t, []int{32, 22, 12, 2}, slices.Collect(iterator))
}

func TestBackwardEmptyPattern(t *testing.T) {
	s := newFixed("12345")
	iterator := Backward(s, Pattern{})
	assert.Equal(t, []int{4, 3, 2, 1, 0}, slices.Collect(iterator))
	assert.Equal(t, []int{4, 3, 2, 1, 0}, slices.Collect(iterator))
}

func TestFirst(t *testing.T) {
	s := newRepeating("1234567890")
	assert.Equal(t, 5, First(s, Ints(6, 7, 8)))
	posit, err := FirstWithContext(context.Background(), s, String("678"))
	assert.NoError(t, err)
	assert.Equal(t, 5, posit)
}

func TestFirstWithContextPrimer(t *testing.T) {
	s := &searchablePrimer{
		newRepeating("1234567890"),
		&primerImpl{},
	}
	posit, err := FirstWithContext(context.Background(), s, String("678"))
	assert.NoError(t, err)
	assert.Equal(t, 5, posit)
}

func TestFirstWithContextPrimerError(t *testing.T) {
	s := &searchablePrimer{
		newRepeating("1234567890"),
		&primerImpl{Result: errors.New("An error")},
	}
	posit, err := FirstWithContext(context.Background(), s, String("678"))
	assert.Error(t, err)
	assert.Equal(t, 0, posit)
}

func TestFirstNotThere(t *testing.T) {
	s := newFixed("317")
	assert.Equal(t, -1, First(s, Ints(5)))
	posit, err := FirstWithContext(context.Background(), s, Ints(5))
	assert.NoError(t, err)
	assert.Equal(t, -1, posit)
}

func TestFindEmptyPattern(t *testing.T) {
	s := newRepeating("1234567890").WithStart(47)
	assert.Equal(t, 47, First(s, Pattern{}))
	posit, err := FirstWithContext(context.Background(), s, Pattern{})
	assert.NoError(t, err)
	assert.Equal(t, 47, posit)
}

func TestFindEmptyPatternOnEmpty(t *testing.T) {
	s := newFixed("")
	assert.Equal(t, -1, First(s, Pattern{}))
	posit, err := FirstWithContext(context.Background(), s, Pattern{})
	assert.NoError(t, err)
	assert.Equal(t, -1, posit)
}

func TestFirstNTrickyPattern(t *testing.T) {
	number := newFixed("12212212122122121221221")
	matches := All(
		number,
		Ints(1, 2, 2, 1, 2, 1, 2, 2, 1, 2, 2, 1),
	)
	assert.Equal(t, []int{3, 11}, slices.Collect(matches))
}

func TestLast(t *testing.T) {
	s := newFixed("12345678901234567890123456789012345678901234567890")
	pattern := Ints(9, 0)
	assert.Equal(t, 48, Last(s, pattern))
	assert.Equal(t, 44, Last(s, Ints(5, 6)))
	assert.Equal(t, -1, Last(s, Ints(5, 7)))
	n := newFixed("1234")
	assert.Equal(t, 2, Last(n, Ints(3, 4)))
}

func TestFindZeroNumber(t *testing.T) {
	var n fixed
	assert.Equal(t, -1, First(&n, Ints(5)))
	assert.Equal(t, -1, First(&n, Pattern{}))
	assert.Equal(t, -1, Last(&n, Ints(5)))
	assert.Equal(t, -1, Last(&n, Pattern{}))
}

func TestFindOverlap(t *testing.T) {
	n := newRepeating("43000023")
	matches := All(n, Ints(0, 0, 0))
	assert.Equal(t, []int{2, 3, 10}, take(matches, 3))
	nn := newFixed("43000023")
	matches = Backward(nn, String("000"))
	assert.Equal(t, []int{3, 2}, take(matches, 3))
}

func TestFirstWithContextCancel(t *testing.T) {
	var wg sync.WaitGroup
	n := newRepeating("43000023")
	ctx, cancel := context.WithCancel(context.Background())
	wg.Add(1)
	go func(ctx context.Context) {
		index, err := FirstWithContext(ctx, n, String("12345"))
		assert.Equal(t, 0, index)
		assert.Equal(t, context.Canceled, err)
		wg.Done()
	}(ctx)
	cancel()
	wg.Wait()
}

func TestFirstNWithContextCancel(t *testing.T) {
	var wg sync.WaitGroup

	// Because FirstNWithContext checks the context only when position is a
	// multiple of 100, starting at position 1 instead of 0 ensures that we
	// find some results even if the context gets canceled before we can
	// call FirstNWithContext.
	n := newRepeating("43000023").WithStart(1)

	ctx, cancel := context.WithCancel(context.Background())
	wg.Add(1)
	go func(ctx context.Context) {
		indexes, err := FirstNWithContext(ctx, n, Pattern{}, 0)
		assert.NotEmpty(t, indexes)
		assert.Equal(t, context.Canceled, err)
		wg.Done()
	}(ctx)
	cancel()
	wg.Wait()
}

func take(s iter.Seq[int], n int) []int {
	return slices.Collect(itertools.Take(n, s))
}

type repeating struct {
	Digits []int
	Start  int
}

func newRepeating(digits string) *repeating {
	return &repeating{Digits: intSliceFromString(digits)}
}

func (r *repeating) WithStart(start int) *repeating {
	result := *r
	if start > r.Start {
		result.Start = start
	}
	return &result
}

func (r *repeating) All() iter.Seq2[int, int] {
	return func(yield func(int, int) bool) {
		posit := r.Start
		for {
			if !yield(posit, r.Digits[posit%len(r.Digits)]) {
				return
			}
			posit++
		}
	}
}

type fixed struct {
	Digits []int
}

func newFixed(digits string) *fixed {
	return &fixed{Digits: intSliceFromString(digits)}
}

func (f *fixed) All() iter.Seq2[int, int] {
	return func(yield func(int, int) bool) {
		for posit := range f.Digits {
			if !yield(posit, f.Digits[posit]) {
				return
			}
		}
	}
}

func (f *fixed) Backward() iter.Seq2[int, int] {
	return func(yield func(int, int) bool) {
		for i := len(f.Digits) - 1; i >= 0; i-- {
			if !yield(i, f.Digits[i]) {
				return
			}
		}
	}
}

type primerImpl struct {
	Result error
}

func (p *primerImpl) PrimeToStart(ctx context.Context) error {
	return p.Result
}

type searchablePrimer struct {
	Searchable
	Primer
}
