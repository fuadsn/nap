package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/charmbracelet/bubbles/list"
)

func emptySnippetModel(t *testing.T) *Model {
	t.Helper()
	cfg := newConfig()
	cfg.Home = t.TempDir()
	styles := DefaultStyles(cfg)
	folder := Folder(defaultSnippetFolder)
	folders := list.New([]list.Item{folder}, folderDelegate{styles.Folders.Blurred}, 0, 0)
	snippets := newList([]list.Item{defaultSnippet}, 20, styles.Snippets.Focused)
	return &Model{
		config:  cfg,
		Folders: folders,
		Lists:   map[Folder]*list.Model{folder: snippets},
	}
}

func TestEditSnippetCreatesParentDirectory(t *testing.T) {
	m := emptySnippetModel(t)
	m.editSnippet()
	if info, err := os.Stat(filepath.Dir(m.selectedSnippetFilePath())); err != nil || !info.IsDir() {
		t.Fatalf("snippet parent missing before editor: %v", err)
	}
}

func TestCreateSnippetCreatesFileOnFirstRun(t *testing.T) {
	m := emptySnippetModel(t)
	m.createNewSnippetFile()()
	if got := len(m.List().Items()); got != 2 {
		t.Fatalf("expected new snippet in list, got %d entries", got)
	}
	snippet := m.List().Items()[0].(Snippet)
	if _, err := os.Stat(filepath.Join(m.config.Home, snippet.Path())); err != nil {
		t.Fatalf("new snippet file missing: %v", err)
	}
}

func TestCreateSnippetDoesNotInsertItemOnDirectoryError(t *testing.T) {
	m := emptySnippetModel(t)
	// The default folder is a file rather than a directory.
	if err := os.WriteFile(filepath.Join(m.config.Home, defaultSnippetFolder), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	msg := m.createNewSnippetFile()()
	if _, ok := msg.(snippetFileErrorMsg); !ok {
		t.Fatalf("expected file error, got %T", msg)
	}
	if got := len(m.List().Items()); got != 1 {
		t.Fatalf("unexpected ghost snippet: got %d entries", got)
	}
}
