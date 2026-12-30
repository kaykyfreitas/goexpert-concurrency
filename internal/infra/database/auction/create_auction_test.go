package auction

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"fullcycle-auction_go/internal/entity/auction_entity"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func TestAuctionClosesAutomatically(t *testing.T) {
	t.Setenv("AUCTION_DURATION", "1s")

	database := connectTestMongo(t)
	repository := NewAuctionRepository(database)
	ctx := context.Background()

	auctionEntity, err := auction_entity.CreateAuction(
		"Notebook Gamer",
		"Eletronicos",
		"Notebook gamer usado em bom estado",
		auction_entity.Used,
	)
	if err != nil {
		t.Fatalf("failed to build auction entity: %v", err)
	}

	if createErr := repository.CreateAuction(ctx, auctionEntity); createErr != nil {
		t.Fatalf("failed to create auction: %v", createErr)
	}

	createdAuction, findErr := repository.FindAuctionById(ctx, auctionEntity.Id)
	if findErr != nil {
		t.Fatalf("failed to find created auction: %v", findErr)
	}
	if createdAuction.Status != auction_entity.Active {
		t.Fatalf("expected auction status Active (%d), got %d", auction_entity.Active, createdAuction.Status)
	}

	time.Sleep(GetAuctionDuration() + 500*time.Millisecond)

	closedAuction, findErr := repository.FindAuctionById(ctx, auctionEntity.Id)
	if findErr != nil {
		t.Fatalf("failed to find auction after duration: %v", findErr)
	}
	if closedAuction.Status != auction_entity.Completed {
		t.Fatalf("expected auction status Completed (%d), got %d", auction_entity.Completed, closedAuction.Status)
	}
}

func connectTestMongo(t *testing.T) *mongo.Database {
	t.Helper()

	mongoURL := os.Getenv("MONGODB_URL")
	if mongoURL == "" || strings.Contains(mongoURL, "@mongodb:") {
		mongoURL = "mongodb://admin:admin@localhost:27017/auctions?authSource=admin"
	}

	mongoDatabase := os.Getenv("MONGODB_DB")
	if mongoDatabase == "" {
		mongoDatabase = "auctions"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(mongoURL))
	if err != nil {
		t.Skipf("MongoDB unavailable: %v", err)
	}

	if err := client.Ping(ctx, nil); err != nil {
		_ = client.Disconnect(context.Background())
		t.Skipf("MongoDB unavailable: %v", err)
	}

	t.Cleanup(func() {
		_ = client.Disconnect(context.Background())
	})

	return client.Database(mongoDatabase)
}
