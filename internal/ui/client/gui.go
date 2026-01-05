package client

import (
	"fmt"
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"seedbox/internal/sync"
)

type GUI struct {
	app       fyne.App
	window    fyne.Window
	syncClient *sync.SyncClient
	fileList  *widget.List
	files     []map[string]interface{}
}

func NewGUI(serverURL, token, clientID string) *GUI {
	a := app.New()
	w := a.NewWindow("SeedBox Client")

	sc := sync.NewSyncClient(serverURL, token, clientID)

	g := &GUI{
		app:       a,
		window:    w,
		syncClient: sc,
	}

	g.createUI()
	return g
}

func (g *GUI) createUI() {
	g.fileList = widget.NewList(
		func() int {
			return len(g.files)
		},
		func() fyne.CanvasObject {
			return widget.NewLabel("File")
		},
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			obj.(*widget.Label).SetText(fmt.Sprintf("%s - %s", g.files[id]["name"], g.files[id]["category"]))
		},
	)

	refreshBtn := widget.NewButton("Refresh List", g.refreshList)
	downloadBtn := widget.NewButton("Download Selected", g.downloadSelected)

	content := container.NewBorder(
		container.NewHBox(refreshBtn, downloadBtn),
		nil, nil, nil,
		g.fileList,
	)

	g.window.SetContent(content)
	g.window.Resize(fyne.NewSize(600, 400))
}

func (g *GUI) refreshList() {
	files, err := g.syncClient.ListFiles(1, 20, "")
	if err != nil {
		log.Println("Error listing files:", err)
		return
	}
	g.files = files
	g.fileList.Refresh()
}

func (g *GUI) downloadSelected() {
	selected := g.fileList.SelectedIndex()
	if selected < 0 || selected >= len(g.files) {
		return
	}
	fileID := int(g.files[selected]["id"].(float64))
	localPath := fmt.Sprintf("./downloads/%s.7z", g.files[selected]["name"])
	if err := g.syncClient.DownloadFile(fileID, localPath); err != nil {
		log.Println("Error downloading file:", err)
	}
}

func (g *GUI) Run() {
	g.window.ShowAndRun()
}
