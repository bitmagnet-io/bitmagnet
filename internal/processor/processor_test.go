package processor

import (
	"context"
	"errors"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/bitmagnet-io/bitmagnet/internal/classifier"
	"github.com/bitmagnet-io/bitmagnet/internal/classifier/classification"
	"github.com/bitmagnet-io/bitmagnet/internal/database/dao"
	"github.com/bitmagnet-io/bitmagnet/internal/database/query"
	"github.com/bitmagnet-io/bitmagnet/internal/database/search"
	"github.com/bitmagnet-io/bitmagnet/internal/model"
	"github.com/bitmagnet-io/bitmagnet/internal/protocol"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type fakeSearch struct {
	search.Search
	torrents []model.Torrent
}

func (s fakeSearch) TorrentsWithMissingInfoHashes(
	context.Context,
	[]protocol.ID,
	...query.Option,
) (search.TorrentsWithMissingInfoHashesResult, error) {
	return search.TorrentsWithMissingInfoHashesResult{Torrents: s.torrents}, nil
}

func (fakeSearch) TorrentContent(context.Context, ...query.Option) (search.TorrentContentResult, error) {
	return search.TorrentContentResult{}, nil
}

// fakeRunner returns the configured error for each info hash, or an empty classification result.
type fakeRunner map[protocol.ID]error

func (r fakeRunner) Run(
	_ context.Context,
	_ string,
	_ classifier.Flags,
	t model.Torrent,
) (classification.Result, error) {
	return classification.Result{}, r[t.InfoHash]
}

type fakeBlockingManager struct {
	blocked []protocol.ID
}

func (*fakeBlockingManager) Filter(_ context.Context, hashes []protocol.ID) ([]protocol.ID, error) {
	return hashes, nil
}

func (m *fakeBlockingManager) Block(_ context.Context, hashes []protocol.ID, _ bool) error {
	m.blocked = append(m.blocked, hashes...)
	return nil
}

func (*fakeBlockingManager) Flush(context.Context) error {
	return nil
}

func newTestProcessor(
	t *testing.T,
	torrents []model.Torrent,
	runner fakeRunner,
) (processor, *fakeBlockingManager, sqlmock.Sqlmock) {
	t.Helper()

	sqlDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = sqlDB.Close() })

	db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}))
	require.NoError(t, err)

	blockingManager := &fakeBlockingManager{}

	return processor{
		defaultWorkflow: "default",
		search:          fakeSearch{torrents: torrents},
		runner:          runner,
		dao:             dao.Use(db),
		blockingManager: blockingManager,
	}, blockingManager, mock
}

var deleteTorrentsSQL = regexp.QuoteMeta(`DELETE FROM "torrents"`)

// TestProcess_DeletesWhenNothingElseIsPersisted checks that torrents which the classifier marks for deletion are
// deleted even when no torrent in the batch was classified successfully.
func TestProcess_DeletesWhenNothingElseIsPersisted(t *testing.T) {
	t.Parallel()

	infoHash1 := protocol.MustParseID("aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
	infoHash2 := protocol.MustParseID("bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb")

	p, blockingManager, mock := newTestProcessor(
		t,
		[]model.Torrent{{InfoHash: infoHash1}, {InfoHash: infoHash2}},
		fakeRunner{
			infoHash1: classification.ErrDeleteTorrent,
			infoHash2: classification.ErrDeleteTorrent,
		},
	)

	mock.ExpectBegin()
	mock.ExpectExec(deleteTorrentsSQL).WillReturnResult(sqlmock.NewResult(0, 2))
	mock.ExpectCommit()

	require.NoError(t, p.Process(context.Background(), MessageParams{
		InfoHashes: []protocol.ID{infoHash1, infoHash2},
	}))

	assert.ElementsMatch(t, []protocol.ID{infoHash1, infoHash2}, blockingManager.blocked)
	require.NoError(t, mock.ExpectationsWereMet())
}

// TestProcess_ReturnsErrorWhenEverythingFails checks the existing behaviour: when every torrent fails to classify
// and nothing is to be deleted, the errors are returned so that the job is retried.
func TestProcess_ReturnsErrorWhenEverythingFails(t *testing.T) {
	t.Parallel()

	infoHash := protocol.MustParseID("aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
	errClassify := errors.New("classifier failed")

	p, blockingManager, mock := newTestProcessor(
		t,
		[]model.Torrent{{InfoHash: infoHash}},
		fakeRunner{infoHash: errClassify},
	)

	require.ErrorIs(t, p.Process(context.Background(), MessageParams{
		InfoHashes: []protocol.ID{infoHash},
	}), errClassify)

	assert.Empty(t, blockingManager.blocked)
	require.NoError(t, mock.ExpectationsWereMet())
}
