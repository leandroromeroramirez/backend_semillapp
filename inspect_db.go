package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()
	dbURL := os.Getenv("SUPABASE_DB_URL")
	if dbURL == "" {
		log.Fatal("SUPABASE_DB_URL is empty")
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v", err)
	}
	defer pool.Close()

	orgID := "a0d12052-4161-4f14-b729-a3e66132a365"
	userID := "9db6c905-f58b-48c2-808b-1f045aa2ba6e"

	query := `
		SELECT role FROM organization_members
		WHERE organization_id = $1 AND user_id = $2
	`
	var role string
	err = pool.QueryRow(ctx, query, orgID, userID).Scan(&role)
	if err != nil {
		log.Fatalf("QueryRow failed: %v", err)
	}

	fmt.Printf("Success! Role: %s\n", role)
}
