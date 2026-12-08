package num

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestClampInt32(t *testing.T) {
	assert.Equal(t, int32(42), ClampInt32(42))
	assert.Equal(t, int32(math.MaxInt32), ClampInt32(math.MaxInt32+1))
	assert.Equal(t, int32(math.MinInt32), ClampInt32(math.MinInt32-1))
}
