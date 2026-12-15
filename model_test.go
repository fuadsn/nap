package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/charmbracelet/bubbles/list"
)

func TestCreateNewSnippetFileInMissingFolder(t *testing.T) {
	home := t.TempDir()
	folder := Folder(defaultSnippetFolder)
	folders := list.New([]list.Item{folder}, list.NewDefaultDelegate(), 80, 20)
	snippets := list.New(nil, list.NewDefaultDelegate(), 80, 20)
	m := &Model{
		config:  Config{Home: home, DefaultLanguage: "go"},
		Folders: folders,
		Lists:   map[Folder]*list.Model{folder: &snippets},
	}

	m.createNewSnippetFile()()
	if len(snippets.Items()) != 1 {
		t.Fatalf("got %d snippets, want 1", len(snippets.Items()))
	}
	snippet := snippets.Items()[0].(Snippet)
	if _, err := os.Stat(filepath.Join(home, snippet.Path())); err != nil {
		t.Fatal(err)
	}
}

func TestCreateNewSnippetFileDoesNotListFailedCreation(t *testing.T) {
	home := t.TempDir()
	folder := Folder(defaultSnippetFolder)
	if err := os.WriteFile(filepath.Join(home, string(folder)), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	folders := list.New([]list.Item{folder}, list.NewDefaultDelegate(), 80, 20)
	snippets := list.New(nil, list.NewDefaultDelegate(), 80, 20)
	m := &Model{
		config:  Config{Home: home, DefaultLanguage: "go"},
		Folders: folders,
		Lists:   map[Folder]*list.Model{folder: &snippets},
	}
	if msg := m.createNewSnippetFile()(); len(snippets.Items()) != 0 {
		t.Fatal("failed creation was listed")
	} else if _, ok := msg.(createSnippetErrorMsg); !ok {
		t.Fatalf("got message %T, want createSnippetErrorMsg", msg)
	}
}
