package collection

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewCollectionTotalPages(t *testing.T) {
	assert.Equal(t, 3, NewCollection([]int{1}, 21, 10).Meta.TotalPages)
	assert.Equal(t, 0, NewCollection([]int{1}, 21, 0).Meta.TotalPages)
}
