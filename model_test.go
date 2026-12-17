package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/viewport"
)

func TestCreateNewSnippetFile(t *testing.T) {
	for _, blocked := range []bool{false, true} {
		name := "fresh snippet folder"
		if blocked {
			name = "path blocked by a file"
		}
		t.Run(name, func(t *testing.T) {
			cfg := newConfig()
			cfg.Home = t.TempDir()
			folder := Folder(defaultSnippetFolder)
			if blocked {
				if err := os.WriteFile(filepath.Join(cfg.Home, string(folder)), []byte("keep me"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			styles := DefaultStyles(cfg)
			m := &Model{
				config: cfg, state: creatingState, keys: DefaultKeyMap,
				Code: viewport.New(60, 5), LineNumbers: viewport.New(5, 5),
				ContentStyle: styles.Content.Blurred,
				Folders:      list.New([]list.Item{folder}, folderDelegate{styles.Folders.Blurred}, 20, 10),
				Lists:        map[Folder]*list.Model{folder: newList(nil, 10, styles.Snippets.Focused)},
			}

			msg := m.createNewSnippetFile()()
			if blocked {
				m.Update(msg)
				if m.state != navigatingState || len(m.List().Items()) != 0 {
					t.Fatalf("failed creation left state %v with %d entries", m.state, len(m.List().Items()))
				}
				data, err := os.ReadFile(filepath.Join(cfg.Home, string(folder)))
				if err != nil || string(data) != "keep me" {
					t.Fatalf("blocking file changed: %q, %v", data, err)
				}
				return
			}
			if len(m.List().Items()) != 1 {
				t.Fatalf("wanted one new entry, got %d", len(m.List().Items()))
			}
			snippet := m.List().Items()[0].(Snippet)
			info, err := os.Stat(filepath.Join(cfg.Home, snippet.Path()))
			if err != nil || !info.Mode().IsRegular() || info.Size() != 0 {
				t.Fatalf("wanted an empty snippet file, got %v, %v", info, err)
			}
		})
	}
}
