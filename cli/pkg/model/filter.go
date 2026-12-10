package model

import (
	"log"
	"golang.org/x/text/unicode/norm"
	"strings"
	"path/filepath" // Added for glob matching
)

type Filter struct {
	// When true, none of the shared albums are exported
	ExcludeShared bool
	// When true, none of the shared files are exported
	ExcludeSharedFiles bool
	// When true, hidden albums are not exported
	ExcludeHidden bool
	// when album name is provided, only files in those albums are exported
	Albums []string
	// when email is provided, only files shared with that email are exported
	Emails []string
	// for the listed album names, files in these albums are excluded
	ExcludeAlbums []string
	// Reconcile permits forcing the verification of file existence on disk and fixing structure
	Reconcile bool `json:"reconcile"`
	// DryRun allows simulating the export to see which albums would be included or excluded
	DryRun bool
}

func (f Filter) SkipAccount(email string) bool {
	if len(f.Emails) == 0 {
		return false
	}
	for _, e := range f.Emails {
		if strings.ToLower(e) == strings.ToLower(strings.TrimSpace(email)) {
			return false
		}
	}
	return true
}

func (f Filter) SkipAlbum(album RemoteAlbum, shouldLog bool) bool {
	if f.excludeByName(album) {
		if shouldLog {
			log.Printf("Skipping album %s as it's not part of album to export", album.AlbumName)
		}
		return true
	}
	if f.ExcludeShared && album.IsShared {
		if shouldLog {
			log.Printf("Skipping album %s as it's shared", album.AlbumName)
		}
		return true
	}
	if f.ExcludeHidden && album.IsHidden() {
		if shouldLog {
			log.Printf("Skipping album %s as it's hidden", album.AlbumName)
		}
		return true
	}
	return false
}

// excludeByName returns true if Albums list is not empty and album name is not in the list,
// or if album name is in the ExcludeAlbums list
func (f Filter) excludeByName(album RemoteAlbum) bool {
	albumName := norm.NFC.String(strings.TrimSpace(album.AlbumName))

	// Check if album is in the ExcludeAlbums list
	for _, a := range f.ExcludeAlbums {
		pattern := strings.TrimSpace(a)
		if strings.Contains(pattern, "*") || strings.Contains(pattern, "?") || strings.Contains(pattern, "[") {
			// Treat as glob pattern
			matched, err := filepath.Match(strings.ToLower(pattern), strings.ToLower(albumName))
			if err != nil {
				// Log error but continue, treating as no match for safety
				log.Printf("Warning: Invalid glob pattern '%s' for album '%s': %v", pattern, albumName, err)
				continue
			}
			if matched {
				return true
			}
		} else if strings.EqualFold(pattern, albumName) {
			return true
		}
	}

	// Check if Albums filter is set and album is not in the list
	if len(f.Albums) > 0 {
		for _, a := range f.Albums {
			pattern := strings.TrimSpace(a)
			if strings.Contains(pattern, "*") || strings.Contains(pattern, "?") || strings.Contains(pattern, "[") {
				// Treat as glob pattern
				matched, err := filepath.Match(strings.ToLower(pattern), strings.ToLower(albumName))
				if err != nil {
					// Log error but continue, treating as no match for safety
					log.Printf("Warning: Invalid glob pattern '%s' for album '%s': %v", pattern, albumName, err)
					continue
				}
				if matched {
					return false // Matched an included album
				}
			} else if strings.EqualFold(pattern, albumName) {
				return false // Matched an included album
			}
		}
		return true // If Albums filter is set and no match found, exclude
	}
	return false
}

// ShouldVerifyDisk returns true if the sync engine should bypass the DB cache
// and check the physical file existence.
func (f Filter) ShouldVerifyDisk() bool {
	return f.Reconcile
}
