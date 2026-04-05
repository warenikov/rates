package postgres

import (
	"fmt"

	"gorm.io/gorm"
)

// Migrate runs GORM AutoMigrate for all repository models.
// Must be called once at application startup before creating a Repository.
func MigrateScheme(db *gorm.DB) error {
	if err := db.AutoMigrate(&RateModel{}); err != nil {
		return fmt.Errorf("automigrate rates table: %w", err)
	}

	return nil
}
