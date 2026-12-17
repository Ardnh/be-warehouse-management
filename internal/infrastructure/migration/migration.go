package migration

import (
	"fmt"
	"log"

	"github.com/Ardnh/be-warehouse-management/internal/domain/entity"
	"gorm.io/gorm"
)

func migrateLegacyWarehouseLocation(db *gorm.DB) error {
	migrations := []struct {
		table    string
		backfill string
	}{
		{
			table: "inbound_orders",
			backfill: `UPDATE inbound_orders AS target
				SET location_id = warehouse.location_id
				FROM warehouses AS warehouse
				WHERE target.warehouse_id = warehouse.id AND target.location_id IS NULL`,
		},
		{
			table: "receivings",
			backfill: `UPDATE receivings AS target
				SET location_id = warehouse.location_id
				FROM warehouses AS warehouse
				WHERE target.warehouse_id = warehouse.id AND target.location_id IS NULL`,
		},
	}

	for _, migration := range migrations {
		if !db.Migrator().HasTable(migration.table) || !db.Migrator().HasColumn(migration.table, "warehouse_id") {
			continue
		}
		if !db.Migrator().HasColumn(migration.table, "location_id") {
			if err := db.Exec("ALTER TABLE " + migration.table + " ADD COLUMN location_id uuid").Error; err != nil {
				return err
			}
		}
		if err := db.Exec(migration.backfill).Error; err != nil {
			return err
		}

		var missing int64
		if err := db.Table(migration.table).Where("location_id IS NULL").Count(&missing).Error; err != nil {
			return err
		}
		if missing > 0 {
			return fmt.Errorf("%s has %d rows without a matching warehouse location", migration.table, missing)
		}
		if err := db.Exec("ALTER TABLE " + migration.table + " ALTER COLUMN location_id SET NOT NULL").Error; err != nil {
			return err
		}
		if err := db.Migrator().DropColumn(migration.table, "warehouse_id"); err != nil {
			return err
		}
	}
	return nil
}

func Migrate(db *gorm.DB) error {
	log.Println("Running migrations...")

	if err := migrateLegacyWarehouseLocation(db); err != nil {
		return fmt.Errorf("migrate warehouse references to locations: %w", err)
	}

	err := db.AutoMigrate(
		&entity.User{},
		&entity.Location{},
		&entity.Role{},
		&entity.UserAssignment{},
		&entity.Permission{},
		&entity.RolePermission{},

		// Master data
		&entity.Customer{},
		&entity.Product{},
		&entity.Warehouse{},
		&entity.Zone{},
		&entity.Uom{},
		&entity.Rack{},
		&entity.StorageLocation{},

		// Bussiness Process
		&entity.InboundOrder{},
		&entity.InboundOrderItem{},
		&entity.Receiving{},
		&entity.ReceivingItem{},
		&entity.HandlingUnit{},
		&entity.HandlingUnitItem{},

		&entity.CustomerWarehouse{},
		&entity.ProductWarehouse{},
	)

	if err != nil {
		return fmt.Errorf("migration failed: %w", err)
	}

	if err := db.Exec(`
		CREATE SEQUENCE IF NOT EXISTS customer_code_seq
		START WITH 1
		INCREMENT BY 1
	`).Error; err != nil {
		return err
	}

	log.Println("Migration completed successfully")
	return nil
}
