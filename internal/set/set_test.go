package set_test

import (
	"slices"
	"testing"

	"github.com/berquerant/git-iter-go/internal/set"
	"github.com/stretchr/testify/assert"
)

func TestSet_BasicOperations(t *testing.T) {
	t.Parallel()

	s := set.New("a", "b", "a")
	assert.Equal(t, 2, s.Len())
	assert.True(t, s.Has("a"))
	assert.True(t, s.Has("b"))
	assert.False(t, s.Has("c"))

	s.Add("c", "b")
	assert.Equal(t, 3, s.Len())
	assert.True(t, s.Has("c"))

	s.Delete("b", "missing")
	assert.Equal(t, 2, s.Len())
	assert.False(t, s.Has("b"))

	vals := s.Values()
	slices.Sort(vals)
	assert.Equal(t, []string{"a", "c"}, vals)

	var collected []string
	for v := range s.All() {
		collected = append(collected, v)
	}
	slices.Sort(collected)
	assert.Equal(t, []string{"a", "c"}, collected)
}

func TestSet_NilSafeReads(t *testing.T) {
	t.Parallel()

	var s set.Set[int]
	assert.Equal(t, 0, s.Len())
	assert.False(t, s.Has(42))
	assert.Empty(t, s.Values())

	count := 0
	for range s.All() {
		count++
	}
	assert.Equal(t, 0, count)

	// Deleting from nil map is a no-op in Go.
	s.Delete(42)
	assert.Equal(t, 0, s.Len())
}
