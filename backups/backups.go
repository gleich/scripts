package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"go.mattglei.ch/scripts/internal/logger"
	"go.mattglei.ch/timber"
)

type backup struct {
	name      string
	prefix    string
	suffix    string
	length    int // optional
	filename  string
	checklist string
}

var backups = []backup{
	{
		name:     "Caprover",
		prefix:   "caprover-backup",
		suffix:   ".tar",
		filename: "caprover.tar",
	},
	{
		name:     "Strava",
		prefix:   "export_",
		suffix:   ".zip",
		length:   19,
		filename: "strava.zip",
	},
	{
		name:     "GitHub",
		suffix:   ".tar.gz",
		length:   43,
		filename: "github.tar.gz",
	},
	{
		name:     "Goodnotes",
		prefix:   "Backup ",
		suffix:   ".zip",
		length:   21,
		filename: "goodnotes.zip",
	},
	{
		name:      "Yamaha N800A",
		checklist: "Yamaha R-N800A",
		prefix:    "MC_backup_R-N800A",
		suffix:    ".dat",
		length:    21,
		filename:  "yamaha-n800a.dat",
	},
	{
		name:      "Uniden R8",
		checklist: "Uniden",
		prefix:    "R8UserSetting",
		suffix:    ".bin",
		filename:  "uniden_r8.bin",
	},
}

var grey = lipgloss.NewStyle().Foreground(lipgloss.Color("#4e4e4e"))

func main() {
	logger.Setup()

	home, err := os.UserHomeDir()
	if err != nil {
		timber.Fatal(err, "failed to get home directory")
	}

	downloadsPath := filepath.Join(home, "Downloads")
	entires, err := os.ReadDir(downloadsPath)
	if err != nil {
		timber.Fatal(err, "failed to read files from downloads folder")
	}

	count := 0
	for _, backup := range backups {
		backedUp := false
		for _, entry := range entires {
			name := entry.Name()
			if !entry.IsDir() && strings.HasPrefix(name, backup.prefix) &&
				strings.HasSuffix(
					name,
					backup.suffix,
				) && (backup.length == 0 || backup.length == len(name)) {

				var (
					destination = filepath.Join(
						home,
						"Library/Mobile Documents/com~apple~CloudDocs/Important/exports",
						backup.filename,
					)
					source = filepath.Join(downloadsPath, name)
				)

				err = os.Rename(source, destination)
				if err != nil {
					timber.Fatalf(err, "failed to move %s to %s", source, destination)
				}

				timber.Donef("%s backed up", backup.name)
				count++
				backedUp = true
				checklist := backup.checklist
				if checklist == "" {
					checklist = backup.name
				}
				err = completeBackupChecklist(home, checklist)
				switch {
				case errors.Is(err, errChecklistItemCanceled):
					timber.Info(grey.Render(fmt.Sprintf("%s left canceled in Things", checklist)))
				case err != nil:
					timber.Errorf(err, "failed to check off %s in Things", checklist)
				default:
					timber.Donef("%s checked off in Things", checklist)
				}
				break
			}
		}
		if !backedUp {
			timber.Info(grey.Render(fmt.Sprintf("%s not backed up", backup.name)))
		}
	}
	fmt.Println()
	timber.Donef("backed up %d files", count)
}
