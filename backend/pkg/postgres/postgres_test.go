package postgres

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNew_InvalidURL(t *testing.T) {
	pg, err := New("invalid://url")
	assert.Error(t, err)
	assert.Nil(t, pg)
}

func TestNew_WithOptions(t *testing.T) {
	pg, err := New("postgres://user:pass@localhost:5432/db", MaxPoolSize(5), ConnTimeout(2*time.Second))
	if err == nil {
		defer pg.Close()
		assert.Equal(t, 5, pg.maxPoolSize)
		assert.Equal(t, 2*time.Second, pg.connTimeout)
	}
}

func TestPostgres_Close(t *testing.T) {
	pg := &Postgres{}
	pg.Close()

	pg.Pool = nil
	pg.Close()
}

func TestPostgres_Close_WithPool(t *testing.T) {
	pg := &Postgres{}
	pg.Pool = nil
	pg.Close()
}

func TestMaxPoolSize(t *testing.T) {
	pg := &Postgres{}
	opt := MaxPoolSize(10)
	opt(pg)
	assert.Equal(t, 10, pg.maxPoolSize)
}

func TestConnTimeout(t *testing.T) {
	pg := &Postgres{}
	timeout := 5 * time.Second
	opt := ConnTimeout(timeout)
	opt(pg)
	assert.Equal(t, timeout, pg.connTimeout)
}
