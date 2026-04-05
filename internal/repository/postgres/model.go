package postgres

import "time"

// RateModel is the GORM model for persisting exchange rates.
type RateModel struct {
	ID         uint      `gorm:"primarykey;autoIncrement"`
	Ask        float64   `gorm:"not null"`
	Bid        float64   `gorm:"not null"`
	RateAt     time.Time `gorm:"not null;index"`
	RecordedAt time.Time `gorm:"autoCreateTime"`
}

// TableName sets the table name for GORM.
func (RateModel) TableName() string {
	return "rates"
}
