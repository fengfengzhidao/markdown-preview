package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

type RecentFile struct {
	ID     string `json:"id"`
	Path   string `json:"path"`
	Name   string `json:"name"`
	Pinned bool   `json:"pinned,omitempty"`
}

type RecentFileList struct {
	Revision uint64       `json:"revision"`
	Files    []RecentFile `json:"files"`
}

type recentFileStore struct {
	mu     sync.Mutex
	path   string
	loaded bool
	state  RecentFileList
}

func (s *recentFileStore) loadLocked() error {
	if s.loaded {
		return nil
	}
	if s.path == "" {
		folder, err := os.UserConfigDir()
		if err != nil {
			return fmt.Errorf("无法获取文件列表保存目录，%w", err)
		}
		s.path = filepath.Join(folder, "Moye", "recent-files.json")
	}
	data, err := os.ReadFile(s.path)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("无法读取文件列表，%w", err)
	}
	state := RecentFileList{Files: []RecentFile{}}
	if err == nil {
		if err := json.Unmarshal(data, &state); err != nil {
			return fmt.Errorf("文件列表格式无效，%w", err)
		}
	}
	state.Files = normalizeRecentFiles(state.Files)
	s.state = state
	s.loaded = true
	return nil
}

func normalizeRecentFiles(files []RecentFile) []RecentFile {
	result := make([]RecentFile, 0, len(files))
	seen := make(map[string]bool, len(files))
	for _, file := range files {
		extension := strings.ToLower(filepath.Ext(file.Path))
		if !filepath.IsAbs(file.Path) || (extension != ".md" && extension != ".markdown") {
			continue
		}
		path := filepath.Clean(file.Path)
		id := documentID(path)
		if !seen[id] {
			result = append(result, RecentFile{ID: id, Path: path, Name: filepath.Base(path), Pinned: file.Pinned})
			seen[id] = true
		}
	}
	slices.SortStableFunc(result, func(first, second RecentFile) int {
		if first.Pinned == second.Pinned {
			return 0
		}
		if first.Pinned {
			return -1
		}
		return 1
	})
	return result
}

func (s *recentFileStore) snapshotLocked() RecentFileList {
	return RecentFileList{Revision: s.state.Revision, Files: append([]RecentFile{}, s.state.Files...)}
}

func (s *recentFileStore) saveLocked(files []RecentFile) (RecentFileList, error) {
	if slices.Equal(files, s.state.Files) {
		return s.snapshotLocked(), nil
	}
	next := RecentFileList{Revision: s.state.Revision + 1, Files: files}
	data, err := json.MarshalIndent(next, "", "  ")
	if err != nil {
		return RecentFileList{}, err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0700); err != nil {
		return RecentFileList{}, fmt.Errorf("无法创建文件列表目录，%w", err)
	}
	if err := writeAtomic(s.path, data, 0600); err != nil {
		return RecentFileList{}, fmt.Errorf("文件列表保存失败，%w", err)
	}
	s.state = next
	return s.snapshotLocked(), nil
}

func (s *recentFileStore) list() (RecentFileList, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.loadLocked(); err != nil {
		return RecentFileList{}, err
	}
	return s.snapshotLocked(), nil
}

func (s *recentFileStore) remember(documents []Document, previousID string) (RecentFileList, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.loadLocked(); err != nil {
		return RecentFileList{}, err
	}
	// Keep existing entries in place so clicking a file never reshuffles the
	// list; only genuinely new files are inserted at the front.
	files := append([]RecentFile{}, s.state.Files...)
	var added []RecentFile
	for _, document := range documents {
		index := -1
		for i, file := range files {
			if file.ID == document.ID {
				index = i
				break
			}
		}
		if index < 0 && previousID != "" {
			for i, file := range files {
				if file.ID == previousID {
					index = i
					break
				}
			}
			previousID = ""
		}
		if index >= 0 {
			files[index] = RecentFile{ID: document.ID, Path: document.Path, Name: document.Name, Pinned: files[index].Pinned}
		} else {
			added = append(added, RecentFile{ID: document.ID, Path: document.Path, Name: document.Name})
		}
	}
	for index := len(added) - 1; index >= 0; index-- {
		files = append([]RecentFile{added[index]}, files...)
	}
	return s.saveLocked(normalizeRecentFiles(files))
}

func (s *recentFileStore) remove(id string) (RecentFileList, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.loadLocked(); err != nil {
		return RecentFileList{}, err
	}
	files := make([]RecentFile, 0, len(s.state.Files))
	for _, file := range s.state.Files {
		if file.ID != id {
			files = append(files, file)
		}
	}
	return s.saveLocked(files)
}

func (s *recentFileStore) pathByID(id string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.loadLocked(); err != nil {
		return "", false
	}
	for _, file := range s.state.Files {
		if file.ID == id {
			return file.Path, true
		}
	}
	return "", false
}

func (s *recentFileStore) setPinned(id string, pinned bool) (RecentFileList, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.loadLocked(); err != nil {
		return RecentFileList{}, err
	}
	var target RecentFile
	found := false
	rest := make([]RecentFile, 0, len(s.state.Files))
	for _, file := range s.state.Files {
		if file.ID == id {
			target = file
			found = true
			continue
		}
		rest = append(rest, file)
	}
	if !found {
		return RecentFileList{}, fmt.Errorf("文件不在列表中")
	}
	target.Pinned = pinned
	files := make([]RecentFile, 0, len(rest)+1)
	if pinned {
		files = append(files, target)
		files = append(files, rest...)
	} else {
		for _, file := range rest {
			if file.Pinned {
				files = append(files, file)
			}
		}
		files = append(files, target)
		for _, file := range rest {
			if !file.Pinned {
				files = append(files, file)
			}
		}
	}
	return s.saveLocked(files)
}
