package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/spf13/cobra"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	var sourceURI, destURI, sourceDBName, destDBName string

	var rootCmd = &cobra.Command{Use: "myscript"}

	var importCmd = &cobra.Command{
		Use:   "import",
		Short: "Import all collections from one MongoDB DB to another",
		Run: func(cmd *cobra.Command, args []string) {
			if sourceURI == "" || destURI == "" || sourceDBName == "" || destDBName == "" {
				log.Fatal("Flags --source-uri, --source-db, --dest-uri, and --dest-db are all required")
			}
			if err := importData(sourceURI, sourceDBName, destURI, destDBName); err != nil {
				log.Fatalf("Import failed: %v", err)
			}
		},
	}

	importCmd.Flags().StringVar(&sourceURI, "source-uri", "", "Source MongoDB URI (without DB name)")
	importCmd.Flags().StringVar(&sourceDBName, "source-db", "", "Source database name")
	importCmd.Flags().StringVar(&destURI, "dest-uri", "", "Destination MongoDB URI (without DB name)")
	importCmd.Flags().StringVar(&destDBName, "dest-db", "", "Destination database name")

	rootCmd.AddCommand(importCmd)
	if err := rootCmd.Execute(); err != nil {
		log.Fatal(err)
	}
}

func importData(sourceURI, sourceDBName, destURI, destDBName string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	// Connect to source MongoDB
	srcClient, err := mongo.Connect(ctx, options.Client().ApplyURI(sourceURI))
	if err != nil {
		return fmt.Errorf("connecting to source: %w", err)
	}
	defer srcClient.Disconnect(ctx)

	// Connect to destination MongoDB
	destClient, err := mongo.Connect(ctx, options.Client().ApplyURI(destURI))
	if err != nil {
		return fmt.Errorf("connecting to destination: %w", err)
	}
	defer destClient.Disconnect(ctx)

	srcDB := srcClient.Database(sourceDBName)
	destDB := destClient.Database(destDBName)

	collections, err := srcDB.ListCollectionNames(ctx, bson.M{})
	if err != nil {
		return fmt.Errorf("listing collections in source DB: %w", err)
	}

	for _, colName := range collections {
		fmt.Printf("Copying collection: %s\n", colName)

		srcCol := srcDB.Collection(colName)
		destCol := destDB.Collection(colName)

		cursor, err := srcCol.Find(ctx, bson.M{})
		if err != nil {
			return fmt.Errorf("reading collection '%s': %w", colName, err)
		}

		var docs []interface{}
		if err := cursor.All(ctx, &docs); err != nil {
			return fmt.Errorf("loading documents in '%s': %w", colName, err)
		}

		if len(docs) > 0 {
			_, err = destCol.InsertMany(ctx, docs)
			if err != nil {
				return fmt.Errorf("inserting into '%s': %w", colName, err)
			}
		} else {
			fmt.Printf("No documents in collection: %s\n", colName)
		}
	}

	fmt.Println("✅ Import complete.")
	return nil
}
