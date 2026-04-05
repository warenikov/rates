package postgres

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/warenikov/rates/internal/metrics"
	"github.com/warenikov/rates/internal/service/rates"
)

// Repository implements rates.RateRepository using PostgreSQL via GORM.
type Repository struct {
	db  *gorm.DB
	log *zap.Logger
}

// NewRepository creates a new postgres Repository.
func NewRepository(db *gorm.DB, log *zap.Logger) *Repository {
	return &Repository{db: db, log: log}
}

// Save persists a Rate to the database.
func (r *Repository) Save(ctx context.Context, rate rates.Rate) error {
	r.log.Debug("saving rate",
		zap.Float64("ask", rate.Ask),
		zap.Float64("bid", rate.Bid),
		zap.Int64("timestamp", rate.Timestamp),
	)

	model := RateModel{
		Ask:    rate.Ask,
		Bid:    rate.Bid,
		RateAt: time.Unix(rate.Timestamp, 0).UTC(),
	}

	if err := r.db.WithContext(ctx).Create(&model).Error; err != nil {
		metrics.DBSavesTotal.WithLabelValues("error").Inc()
		return fmt.Errorf("save rate (ask=%f, bid=%f, ts=%d): %w", rate.Ask, rate.Bid, rate.Timestamp, ErrSaveFailed)
	}

	metrics.DBSavesTotal.WithLabelValues("ok").Inc()
	return nil
}
