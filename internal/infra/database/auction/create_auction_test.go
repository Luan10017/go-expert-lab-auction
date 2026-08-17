package auction

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"fullcycle-auction_go/configuration/database/mongodb"
	"fullcycle-auction_go/internal/entity/auction_entity"

	"github.com/joho/godotenv"
)

func TestAuctionAutoClose(t *testing.T) {
	// configure test environment
	// use default credentials from docker-compose (admin:admin)
	os.Setenv("MONGODB_URL", "mongodb://admin:admin@localhost:27017/auctions_test?authSource=admin")
	os.Setenv("MONGODB_DB", "auctions_test")
	// If AUCTION_INTERVAL isn't defined in the environment, try loading project .env
	if os.Getenv("AUCTION_INTERVAL") == "" {
		// ignore error — file may not exist in some environments
		if err := godotenv.Load("cmd/auction/.env"); err != nil {
			// try a manual parse fallback for AUCTION_INTERVAL (handles non KEY=VALUE lines)
			// but in `go test` the working dir may be different; compute absolute path
			if _, file, _, ok := runtime.Caller(0); ok {
				// go up 4 levels from this test file to reach repo root
				envPath := filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", "..", "..", "cmd", "auction", ".env"))
				data, rErr := os.ReadFile(envPath)
				if rErr == nil {
					for _, line := range strings.Split(string(data), "\n") {
						line = strings.TrimSpace(line)
						if strings.HasPrefix(line, "AUCTION_INTERVAL=") {
							parts := strings.SplitN(line, "=", 2)
							if len(parts) == 2 {
								val := strings.Trim(parts[1], " \"'\r\n")
								os.Setenv("AUCTION_INTERVAL", val)
								break
							}
						}
					}
				}
			}
		}
	}

	// If still not set, default to 1s so tests remain fast by default
	if os.Getenv("AUCTION_INTERVAL") == "" {
		os.Setenv("AUCTION_INTERVAL", "1s")
	}

	t.Logf("effective AUCTION_INTERVAL=%q (from env/.env)", os.Getenv("AUCTION_INTERVAL"))

	ctx := context.Background()
	db, err := mongodb.NewMongoDBConnection(ctx)
	if err != nil {
		t.Skipf("Skipping integration test — mongodb not available: %v", err)
	}

	// ensure clean collection for test
	_ = db.Collection("auctions").Drop(ctx)

	repo := NewAuctionRepository(db)

	au, aErr := auction_entity.CreateAuction(
		"product-name-test",
		"category-test",
		"a sufficiently long description for testing",
		auction_entity.New,
	)
	if aErr != nil {
		t.Fatalf("failed to create auction entity: %v", aErr)
	}

	if createErr := repo.CreateAuction(ctx, au); createErr != nil {
		t.Fatalf("repository CreateAuction returned error: %v", createErr)
	}

	// verify initial status is Active
	found, findErr := repo.FindAuctionById(ctx, au.Id)
	if findErr != nil {
		t.Fatalf("FindAuctionById error: %v", findErr)
	}
	if found.Status != auction_entity.Active {
		t.Fatalf("expected auction status Active, got %v", found.Status)
	}

	// determine wait deadline based on AUCTION_INTERVAL (respect env/.env)
	intervalStr := os.Getenv("AUCTION_INTERVAL")
	parsedInterval, pErr := time.ParseDuration(intervalStr)
	if pErr != nil {
		// fallback to short wait if parsing fails
		parsedInterval = time.Second
	}

	// If the configured auction interval is long, we will still run the test
	// but log a message so the developer is aware this may take time.
	if parsedInterval > 30*time.Second {
		t.Logf("AUCTION_INTERVAL is %s; this test will wait for the full interval", parsedInterval)
	}

	// set deadline to auction interval + small buffer
	deadline := time.Now().Add(parsedInterval + 5*time.Second)
	for time.Now().Before(deadline) {
		f, err := repo.FindAuctionById(ctx, au.Id)
		if err != nil {
			t.Fatalf("FindAuctionById error during polling: %v", err)
		}
		if f.Status == auction_entity.Completed {
			// cleanup and succeed
			_ = db.Collection("auctions").Drop(ctx)
			return
		}
		time.Sleep(200 * time.Millisecond)
	}

	// final check failed
	_ = db.Collection("auctions").Drop(ctx)
	t.Fatalf("auction did not transition to Completed within timeout")
}
