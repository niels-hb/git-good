package main

import (
	"flag"
	"runtime"

	tea "charm.land/bubbletea/v2"
	"github.com/niels-hb/git-good/internal/config"
	"github.com/niels-hb/git-good/internal/repository"
	"github.com/niels-hb/git-good/internal/ui"
	log "github.com/sirupsen/logrus"
)

const maxStatusWorkers = 8

func init() {
	log.SetFormatter(&log.TextFormatter{
		FullTimestamp: true,
	})
	log.SetLevel(log.DebugLevel)
}

func main() {
	var baseDirFlag string
	flag.StringVar(&baseDirFlag, "base-dir", "", "directory to scan for Git repositories (or GIT_GOOD_BASE_DIR)")
	flag.StringVar(&baseDirFlag, "C", "", "shorthand for --base-dir")
	flag.Parse()

	baseDir, err := config.BaseDir(baseDirFlag)
	if err != nil {
		log.Fatal("Error determining base directory: ", err)
	}

	paths, skipped, err := repository.Find(baseDir)
	if err != nil {
		log.Fatal("Error getting git directories: ", err)
	}
	if len(skipped) > 0 {
		log.Warnf("Skipped %d unreadable directories", len(skipped))
	}

	workerCount := min(runtime.GOMAXPROCS(0), maxStatusWorkers)
	results := repository.Load(paths, workerCount)
	model := ui.New(baseDir, paths, results, workerCount)

	if _, err := tea.NewProgram(model).Run(); err != nil {
		log.Fatal("Error running program: ", err)
	}
}
