package dhtcrawler

import (
	"context"
	"database/sql/driver"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/bitmagnet-io/bitmagnet/internal/concurrency"
	"github.com/bitmagnet-io/bitmagnet/internal/database/dao"
	"github.com/bitmagnet-io/bitmagnet/internal/protocol"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// anyValue accepts the uint of model.NullUint, like the real driver.
type anyValue struct{}

func (anyValue) ConvertValue(v any) (driver.Value, error) { return v, nil }

func TestPersistSourcesSkipsDeletedTorrents(t *testing.T) {
	t.Parallel()

	mockDB, mock, err := sqlmock.New(sqlmock.ValueConverterOption(anyValue{}))
	require.NoError(t, err)

	defer mockDB.Close()

	db, err := gorm.Open(postgres.New(postgres.Config{Conn: mockDB}))
	require.NoError(t, err)

	existing, deleted := protocol.ID{1}, protocol.ID{2}

	mock.ExpectQuery(`SELECT .* FROM "torrents" WHERE`).
		WillReturnRows(sqlmock.NewRows([]string{"info_hash"}).AddRow(existing[:]))
	mock.ExpectBegin()
	// a single row:
	mock.ExpectExec(`INSERT INTO "torrents_torrent_sources" .* VALUES \([^)]*\) ON CONFLICT`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	c := crawler{
		dao:            dao.Use(db),
		persistSources: concurrency.NewBatchingChannel[infoHashWithScrape](3, 3, time.Minute),
		persistedTotal: prometheus.NewCounterVec(
			prometheus.CounterOpts{Name: "persisted_total"},
			[]string{"entity"},
		),
		logger: zap.NewNop().Sugar(),
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go c.runPersistSources(ctx)

	for _, hash := range []protocol.ID{deleted, existing, existing} {
		c.persistSources.In() <- infoHashWithScrape{nodeHasPeersForHash: nodeHasPeersForHash{infoHash: hash}}
	}

	assert.EventuallyWithT(t, func(t *assert.CollectT) {
		assert.NoError(t, mock.ExpectationsWereMet())
	}, 5*time.Second, 10*time.Millisecond)
}
