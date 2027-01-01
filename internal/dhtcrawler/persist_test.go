package dhtcrawler

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/bitmagnet-io/bitmagnet/internal/concurrency"
	"github.com/bitmagnet-io/bitmagnet/internal/database/dao"
	"github.com/bitmagnet-io/bitmagnet/internal/protocol"
	"github.com/bitmagnet-io/bitmagnet/internal/protocol/metainfo"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// TestRunPersistTorrents_QueueJobConflictDoesNothing checks that the process_torrent queue job is inserted with
// ON CONFLICT DO NOTHING, so that a pending job with the same fingerprint cannot roll back the whole batch.
func TestRunPersistTorrents_QueueJobConflictDoesNothing(t *testing.T) {
	t.Parallel()

	sqlDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = sqlDB.Close() })

	db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}))
	require.NoError(t, err)

	c := &crawler{
		persistTorrents:    concurrency.NewBatchingChannel[infoHashWithMetaInfo](1, 1, time.Minute),
		scrape:             concurrency.NewBufferedConcurrentChannel[nodeHasPeersForHash](1, 1),
		saveFilesThreshold: 100,
		dao:                dao.Use(db),
		logger:             zap.NewNop().Sugar(),
		persistedTotal: prometheus.NewCounterVec(
			prometheus.CounterOpts{Name: "persisted_total"},
			[]string{"entity"},
		),
	}

	mock.ExpectBegin()
	mock.ExpectExec(`INSERT INTO "torrents" .* ON CONFLICT \("info_hash"\) DO UPDATE SET`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`INSERT INTO "torrents_torrent_sources" .* ON CONFLICT DO NOTHING`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(`INSERT INTO "queue_jobs" .* ON CONFLICT DO NOTHING`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}))
	mock.ExpectCommit()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan struct{})

	go func() {
		defer close(done)

		c.runPersistTorrents(ctx)
	}()

	scraped := make(chan nodeHasPeersForHash, 1)

	go func() {
		_ = c.scrape.Run(ctx, func(n nodeHasPeersForHash) {
			scraped <- n
		})
	}()

	infoHash := protocol.MustParseID("aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")

	c.persistTorrents.In() <- infoHashWithMetaInfo{
		nodeHasPeersForHash: nodeHasPeersForHash{infoHash: infoHash},
		metaInfo:            metainfo.Info{Name: "test", Length: 1},
	}

	// the hash is only forwarded for scraping when the transaction was committed:
	select {
	case n := <-scraped:
		require.Equal(t, infoHash, n.infoHash)
	case <-time.After(10 * time.Second):
		require.Fail(t, "the batch was not persisted")
	}

	cancel()
	<-done

	require.NoError(t, mock.ExpectationsWereMet())
}
