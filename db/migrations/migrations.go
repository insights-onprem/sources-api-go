package migrations

import (
	logging "github.com/RedHatInsights/sources-api-go/logger"
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

var MigrationsCollection = []*gormigrate.Migration{
	InitialSchema(),
	AddOrgIdToTenants(),
	TranslateEbsAccountNumbersToOrgIds(),
	SourceTypesAddCategoryColumn(),
	AddRetryCounterToApplications(),
	AddTableUsers(),
	MakeEmptyExternalTenantsOrgIdsNull(),
	RemoveDuplicatedTenantIdsOrgIds(),
	AddTenantsExternalTenantOrgIdUniqueIndex(),
	AddUserIdColumnIntoTables(),
	AddResourceOwnershipToApplicationTypes(),
	AddApplicationConstraint(),
	RemoveOldMigrationsTable(),
	RenameForeignKeysIndexes(),
	RemoveProcessedDuplicatedTenants(),
	AvailabilityStatusColumnsNotNullConstraintDefaultValue(),
}

// PostgreSQL advisory lock ID for sources-api migrations
// Using a unique number to avoid conflicts with other applications
const migrationLockID = 1234567890

// Migrate migrates the database schema to the latest version using PostgreSQL advisory locks
// for safe concurrent migration handling. Advisory locks are automatically released when
// the session ends.
func Migrate(db *gorm.DB) {
	logging.Log.Info("Acquiring PostgreSQL advisory lock for database migrations...")

	// Try to acquire the advisory lock (non-blocking)
	var lockAcquired bool
	err := db.Raw("SELECT pg_try_advisory_lock(?)", migrationLockID).Scan(&lockAcquired).Error
	if err != nil {
		logging.Log.Fatalf(`error when trying to acquire PostgreSQL advisory lock: %s`, err)
	}

	if !lockAcquired {
		logging.Log.Info("Migration lock is held by another process, waiting...")
		// If we can't get the lock immediately, wait for it (blocking)
		err = db.Raw("SELECT pg_advisory_lock(?)", migrationLockID).Error
		if err != nil {
			logging.Log.Fatalf(`error when acquiring PostgreSQL advisory lock: %s`, err)
		}
		logging.Log.Info("Acquired PostgreSQL advisory lock after waiting")
	} else {
		logging.Log.Info("Acquired PostgreSQL advisory lock immediately")
	}

	// Ensure we release the lock when done (though it auto-releases on session end)
	defer func() {
		var released bool
		releaseErr := db.Raw("SELECT pg_advisory_unlock(?)", migrationLockID).Scan(&released).Error
		if releaseErr != nil {
			logging.Log.Errorf("Error releasing PostgreSQL advisory lock: %s", releaseErr)
		} else if released {
			logging.Log.Info("Released PostgreSQL advisory lock")
		} else {
			logging.Log.Warn("PostgreSQL advisory lock was not held by this session")
		}
	}()

	// Perform the migrations
	logging.Log.Info("Running database migrations...")
	migrateTool := gormigrate.New(db, gormigrate.DefaultOptions, MigrationsCollection)

	err = migrateTool.Migrate()
	if err != nil {
		logging.Log.Fatalf(`error when performing the database migrations: %s`, err)
	}

	logging.Log.Info("Database migrations completed successfully")
}
