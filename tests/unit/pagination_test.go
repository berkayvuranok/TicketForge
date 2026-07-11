package unit_test

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/berkayvuranok/ticketforge/pkg/pagination"
	"github.com/stretchr/testify/assert"
)

func TestFromContextDefaults(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/?page=1&limit=20", nil)

	params := pagination.FromContext(c)
	assert.Equal(t, 1, params.Page)
	assert.Equal(t, 20, params.Limit)
	assert.Equal(t, 0, params.Offset)
}

func TestFromContextMaxLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/?limit=500", nil)

	params := pagination.FromContext(c)
	assert.Equal(t, pagination.MaxLimit, params.Limit)
}

func TestNewMeta(t *testing.T) {
	params := pagination.Params{Page: 2, Limit: 10}
	meta := pagination.NewMeta(params, 25)

	assert.Equal(t, 2, meta.Page)
	assert.Equal(t, 10, meta.Limit)
	assert.Equal(t, int64(25), meta.Total)
	assert.Equal(t, 3, meta.TotalPages)
	assert.True(t, meta.HasNext)
	assert.True(t, meta.HasPrev)
}
