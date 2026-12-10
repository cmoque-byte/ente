package pkg

import (
	"context"
	"fmt"
	"github.com/ente-io/cli/internal"
	"github.com/ente-io/cli/internal/api"
	"github.com/ente-io/cli/pkg/model"
	"github.com/ente-io/cli/pkg/secrets"
	bolt "go.etcd.io/bbolt"
	"log"
	"os"
	"path/filepath"
)

type ClICtrl struct {
	Client     *api.Client
	DB         *bolt.DB
	KeyHolder  *secrets.KeyHolder
	tempFolder string
}

func (c *ClICtrl) Init() error {
	tempPath := filepath.Join(GetCLITempPath(), "ente-download")
	// create temp folder if not exists
	if _, err := os.Stat(tempPath); os.IsNotExist(err) {
		err = os.Mkdir(tempPath, 0755)
		if err != nil {
			return err
		}
	}
	c.tempFolder = tempPath
	return c.DB.Update(func(tx *bolt.Tx) error {
		_, err := tx.CreateBucketIfNotExists([]byte(AccBucket))
		if err != nil {
			return fmt.Errorf("create bucket: %s", err)
		}
		return nil
	})
}

// Catalog lists albums and optionally creates local folders for them.
func (c *ClICtrl) Catalog(filters model.Filter, createFolders bool) error {
	accounts, err := c.GetAccounts(context.Background())
	if err != nil {
		return err
	}
	if len(accounts) == 0 {
		fmt.Printf("No accounts configured. Add an account using `account add` command.\n")
		return nil
	}

	for _, account := range accounts {
		log.SetPrefix(fmt.Sprintf("[%s-%s] ", account.App, account.Email))
		if filters.SkipAccount(account.Email) {
			log.Printf("Skipping account %s: account is excluded by filter", account.Email)
			continue
		}
		if account.ExportDir == "" && createFolders {
			log.Printf("Skipping folder creation for account %s: no export directory configured", account.Email)
			continue
		}
		if createFolders {
			_, err = internal.ValidateDirForWrite(account.ExportDir)
			if err != nil {
				log.Printf("Skipping folder creation, error: %v while validating exportDir %s\n", err, account.ExportDir)
				continue
			}
		}

		ctx := c.buildRequestContext(context.Background(), account, filters)
		remoteAlbums, err := c.getRemoteAlbums(ctx)
		if err != nil {
			log.Printf("Error fetching albums for account %s: %v", account.Email, err)
			continue
		}

		fmt.Printf("\nAlbums for account %s (%s):\n", account.Email, account.App)
		foundAlbums := false
		for _, album := range remoteAlbums {
			if filters.SkipAlbum(album, false) {
				continue
			}
			foundAlbums = true
			fmt.Printf("  - %s (ID: %d, Shared: %t, Hidden: %t)\n", album.AlbumName, album.ID, album.IsShared, album.IsHidden())
		}

		if !foundAlbums {
			fmt.Println("  No albums found matching the criteria.")
		}

		if createFolders {
			log.Println("Creating local folders for matching albums...")
			err = c.createLocalFolderForRemoteAlbums(ctx, account)
			if err != nil {
				log.Printf("Error creating local folders for account %s: %v", account.Email, err)
			} else {
				log.Println("Local folders created successfully.")
			}
		}
	}
	return nil
}

func GetCLITempPath() (string) {
	if os.Getenv("ENTE_CLI_TMP_PATH") != "" {
		return os.Getenv("ENTE_CLI_TMP_PATH")
	}
	return os.TempDir()
}
