package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/charmbracelet/bubbles/list"
)

func TestCreateNewSnippetFileCreatesParent(t *testing.T) {
	config := newConfig()
	config.Home = t.TempDir()
	folder := Folder(defaultSnippetFolder)
	snippets := list.New(nil, list.NewDefaultDelegate(), 0, 0)
	m := &Model{
		config:  config,
		state:   creatingState,
		Folders: list.New([]list.Item{folder}, list.NewDefaultDelegate(), 0, 0),
		Lists:   map[Folder]*list.Model{folder: &snippets},
	}
	m.createNewSnippetFile()()
	if len(snippets.Items()) != 1 {
		t.Fatalf("got %d snippets, want 1", len(snippets.Items()))
	}
	path := filepath.Join(config.Home, snippets.Items()[0].(Snippet).Path())
	if content, err := os.ReadFile(path); err != nil || len(content) != 0 {
		t.Fatalf("new snippet should be an empty file, got %q, %v", content, err)
	}
}

func TestCreateNewSnippetFileDoesNotListFailedCreation(t *testing.T) {
	config := newConfig()
	config.Home = t.TempDir()
	folder := Folder(defaultSnippetFolder)
	if err := os.WriteFile(filepath.Join(config.Home, string(folder)), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	snippets := list.New(nil, list.NewDefaultDelegate(), 0, 0)
	m := &Model{
		config:  config,
		state:   creatingState,
		Folders: list.New([]list.Item{folder}, list.NewDefaultDelegate(), 0, 0),
		Lists:   map[Folder]*list.Model{folder: &snippets},
	}
	if msg := m.createNewSnippetFile()(); len(snippets.Items()) != 0 {
		t.Fatalf("listed a snippet that could not be created")
	} else if _, ok := msg.(snippetCreationErrorMsg); !ok {
		t.Fatalf("expected a creation error, got %T", msg)
	}
}
