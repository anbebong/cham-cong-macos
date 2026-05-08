package main

import (
	"fmt"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type AppUI struct {
	window      fyne.Window
	statusLabel *widget.Label
	timeLabel   *widget.Label
	todayLabel  *widget.Label
	actionBtn   *widget.Button
}

func newAppUI(w fyne.Window) *AppUI {
	ui := &AppUI{window: w}
	ui.build()
	return ui
}

func (ui *AppUI) build() {
	ui.statusLabel = widget.NewLabelWithStyle("Trạng thái: Chưa vào", fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	ui.timeLabel = widget.NewLabelWithStyle("", fyne.TextAlignCenter, fyne.TextStyle{})
	ui.todayLabel = widget.NewLabelWithStyle("Hôm nay: 0h 0m", fyne.TextAlignCenter, fyne.TextStyle{})

	ui.actionBtn = widget.NewButtonWithIcon("CHECK IN", theme.ConfirmIcon(), ui.onAction)
	ui.actionBtn.Importance = widget.HighImportance

	title := widget.NewLabelWithStyle("Chấm Công", fyne.TextAlignCenter, fyne.TextStyle{Bold: true})

	content := container.NewVBox(
		widget.NewSeparator(),
		title,
		widget.NewSeparator(),
		ui.statusLabel,
		ui.timeLabel,
		widget.NewSeparator(),
		container.NewCenter(ui.actionBtn),
		widget.NewSeparator(),
		ui.todayLabel,
		widget.NewSeparator(),
	)

	ui.window.SetContent(content)
	ui.refresh()

	go ui.ticker()
}

func (ui *AppUI) onAction() {
	checkedIn, _, _ := todayStatus()
	if checkedIn {
		_ = checkOut()
	} else {
		_ = checkIn()
	}
	ui.refresh()
}

func (ui *AppUI) refresh() {
	checkedIn, checkInTime, totalMinutes := todayStatus()

	if checkedIn {
		ui.statusLabel.SetText("Trạng thái: Đang làm việc")
		ui.timeLabel.SetText(fmt.Sprintf("Vào lúc: %s", checkInTime.Format("15:04")))
		ui.actionBtn.SetText("CHECK OUT")
		ui.actionBtn.SetIcon(theme.CancelIcon())
		ui.actionBtn.Importance = widget.DangerImportance
	} else {
		ui.statusLabel.SetText("Trạng thái: Chưa vào")
		ui.timeLabel.SetText("")
		ui.actionBtn.SetText("CHECK IN")
		ui.actionBtn.SetIcon(theme.ConfirmIcon())
		ui.actionBtn.Importance = widget.HighImportance
	}

	h := totalMinutes / 60
	m := totalMinutes % 60
	ui.todayLabel.SetText(fmt.Sprintf("Hôm nay: %dh %dm", h, m))
	ui.actionBtn.Refresh()
}

func (ui *AppUI) ticker() {
	for range time.Tick(30 * time.Second) {
		checkedIn, _, _ := todayStatus()
		if checkedIn {
			ui.refresh()
		}
	}
}
