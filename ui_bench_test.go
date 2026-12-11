package main

import (
	"fmt"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// syntheticModel builds a git-free model so the benchmark measures rendering only.
func syntheticModel(nFiles int) model {
	files := make([]FileEntry, 0, nFiles)
	for i := 0; i < nFiles; i++ {
		files = append(files, FileEntry{
			Path:  fmt.Sprintf("pkg%02d/sub%d/file_%03d.go", i%17, i%5, i),
			Added: i % 7, Deleted: i % 3,
		})
	}
	m := model{files: files, width: 120, height: 40}
	m.rebuild()
	return m
}

func BenchmarkTreeMove(b *testing.B) {
	for _, n := range []int{21, 200, 2000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			m := syntheticModel(n)
			b.ReportAllocs()
			b.ResetTimer()
			var tm tea.Model = m
			for i := 0; i < b.N; i++ {
				tm, _ = tm.Update(tea.KeyMsg{Type: tea.KeyDown})
				_ = tm.View()
			}
		})
	}
}

func BenchmarkTreeView(b *testing.B) {
	m := syntheticModel(2000)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = m.View()
	}
}
