package postgres_test

import (
	"context"
	"errors"
	"regexp"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	postgresrepo "github.com/warenikov/rates/internal/repository/postgres"
	"github.com/warenikov/rates/internal/service/rates"
)

func newMockDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock) {
	t.Helper()

	sqlDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = sqlDB.Close() })

	gormDB, err := gorm.Open(
		postgres.New(postgres.Config{Conn: sqlDB}),
		&gorm.Config{},
	)
	require.NoError(t, err)

	return gormDB, mock
}

func TestRepository_Save(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		rate      rates.Rate
		setupMock func(mock sqlmock.Sqlmock, rate rates.Rate)
		wantErr   error
	}{
		{
			name: "success",
			rate: rates.Rate{Ask: 80.91, Bid: 80.90, Timestamp: 1775387540},
			setupMock: func(mock sqlmock.Sqlmock, rate rates.Rate) {
				mock.ExpectBegin()
				mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "rates"`)).
					WithArgs(rate.Ask, rate.Bid, time.Unix(rate.Timestamp, 0).UTC(), sqlmock.AnyArg()).
					WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
				mock.ExpectCommit()
			},
		},
		{
			name: "db error",
			rate: rates.Rate{Ask: 80.91, Bid: 80.90, Timestamp: 1775387540},
			setupMock: func(mock sqlmock.Sqlmock, rate rates.Rate) {
				mock.ExpectBegin()
				mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "rates"`)).
					WillReturnError(errors.New("connection refused"))
				mock.ExpectRollback()
			},
			wantErr: postgresrepo.ErrSaveFailed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db, mock := newMockDB(t)
			tt.setupMock(mock, tt.rate)

			repo := postgresrepo.NewRepository(db, zap.NewNop())
			err := repo.Save(context.Background(), tt.rate)

			if tt.wantErr != nil {
				require.Error(t, err)
				assert.True(t, errors.Is(err, tt.wantErr), "expected %v, got %v", tt.wantErr, err)
				return
			}

			require.NoError(t, err)
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
