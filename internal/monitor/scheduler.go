package monitor

import (
	"context"
	"database/sql"
	"log"
	"time"
)

func StartScheduler(ctx context.Context, db *sql.DB) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	// Run immediately at startup.
	if err := RunOnce(ctx, db); err != nil {
		log.Printf("Error running monitoring check: %v", err)
	}

	for {
		select {
		case <-ctx.Done():
			log.Println("Monitoring scheduler stopped")
			return

		case <-ticker.C:
			if err := RunOnce(ctx, db); err != nil {
				log.Printf("Error running monitoring check: %v", err)
			}
		}
	}
}
