package main

import (
	"bytes"
	"context"
	"embed"
	"fmt"
	"html/template"
	"path/filepath"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed *.tmpl
var templateFiles embed.FS

type App struct {
	ctx context.Context

	FileA *LoadedFile
	FileB *LoadedFile

	FileAResults map[string]DiffRow
	FileBResults map[string]DiffRow

	Err error
}

type LoadedFile struct {
	Path string
	Name string
	Data map[string]string
}

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *App) RenderApp() string {
	return a.renderTemplate()
}

func (a *App) renderTemplate() string {
	var buf bytes.Buffer

	if err := ts.ExecuteTemplate(&buf, "app", a); err != nil {
		return `<p>Could not render App.</p>`
	}

	return buf.String()
}

// Parse the templates once and reuse them.
// This is the same idea as template
// caching on a web server,
// but much simpler.
var ts = template.Must(template.ParseFS(templateFiles, "*.tmpl"))

func (a *App) LoadFileA() string {
	a.Err = nil

	// open dialog
	p, err := openFileDialog(a.ctx)
	if err != nil {
		a.FileA = nil
		a.Err = fmt.Errorf("open file a: %w", err)
		return a.renderTemplate()
	}

	// read file
	dat, err := parseFile(p)
	if err != nil {
		a.FileA = nil
		a.Err = fmt.Errorf("read file a: %w", err)
		return a.renderTemplate()
	}

	// then save it on the App struct
	a.FileA = &LoadedFile{
		Path: p,
		Name: filepath.Base(p),
		Data: dat,
	}

	if a.FileA != nil && a.FileB != nil {
		a.FileAResults, a.FileBResults = compareFiles(a.FileA.Data, a.FileB.Data)
	}

	return a.renderTemplate()
}

func (a *App) LoadFileB() string {
	a.Err = nil

	// open dialog
	p, err := openFileDialog(a.ctx)
	if err != nil {
		// reset file
		a.FileB = nil
		a.Err = fmt.Errorf("open file b: %w", err)
		return a.renderTemplate()
	}

	// read file
	dat, err := parseFile(p)
	if err != nil {
		a.FileB = nil
		a.Err = fmt.Errorf("read file b: %w", err)
		return a.renderTemplate()
	}

	// then save it on the App struct
	a.FileB = &LoadedFile{
		Path: p,
		Name: filepath.Base(p),
		Data: dat,
	}

	if a.FileA != nil && a.FileB != nil {
		a.FileAResults, a.FileBResults = compareFiles(a.FileA.Data, a.FileB.Data)
	}

	return a.renderTemplate()
}

func openFileDialog(ctx context.Context) (string, error) {
	p, err := runtime.OpenFileDialog(ctx, runtime.OpenDialogOptions{
		Title: "Select file to compare",
		Filters: []runtime.FileFilter{
			{
				DisplayName: "Text or dat files",
				Pattern:     "*.TXT;*.txt;*.DAT;*.dat",
			},
		},
	})

	if err != nil {
		return "", fmt.Errorf("open file dialog: %w", err)
	}
	return p, nil
}
