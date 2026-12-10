package pkg

import (
	"path/filepath"
	"strings"
	"os"
	"github.com/ente-io/cli/pkg/model/export"
	"testing"
)

func TestGenerateUniqueFileName(t *testing.T) {
	existingFilenames := make(map[string]bool)
	testFilename := "FullSizeRender.jpg" // what Apple calls shared files

	existingFilenames[strings.ToLower(testFilename)] = true

	a := &albumDiskInfo{
		FileNames: &existingFilenames,
	}

	// this is taken from downloadEntry()
	extension := filepath.Ext(testFilename)
	baseFileName := strings.TrimSuffix(filepath.Clean(filepath.Base(testFilename)), extension)

	for i := 0; i < 100; i++ {
		newFilename := a.GenerateUniqueFileName(baseFileName, extension)
		if strings.Contains(newFilename, "_1_2") {
			t.Fatalf("Filename contained _1_2")
		} else {
			// add generated name to existing files
			existingFilenames[strings.ToLower(newFilename)] = true
		}
	}
}

func TestIsFilePresent_MissingPhysicalFile(t *testing.T) {
	// Arrange
	tmpDir := t.TempDir()
	albumFolder := "Test Album"
	os.MkdirAll(filepath.Join(tmpDir, albumFolder), 0755)
	
	fileMeta := &export.DiskFileMetadata{
		Info: export.FileInfo{
			ID: 123,
			FileNames: []string{"photo.jpg"},
		},
	}
	
	idMap := make(map[int64]*export.DiskFileMetadata)
	idMap[123] = fileMeta
	
	diskInfo := &albumDiskInfo{
		ExportRoot:          tmpDir,
		AlbumMeta:           &export.AlbumMetadata{FolderName: albumFolder},
		FileIdToDiskFileMap: &idMap,
	}

	// Act & Assert
	// Case 1: File metadata exists but physical file is missing
	if diskInfo.IsFilePresent(model.RemoteFile{ID: 123}) {
		t.Errorf("Expected IsFilePresent to be false when physical file is missing")
	}
}
