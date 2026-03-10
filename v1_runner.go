//go:build windows
// +build windows

package main

import (
	"fmt"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var (
	user32               = syscall.NewLazyDLL("user32.dll")
	procEnumWindows      = user32.NewProc("EnumWindows")
	procGetWindowTextW   = user32.NewProc("GetWindowTextW")
	procGetWindowTextLen = user32.NewProc("GetWindowTextLengthW")
	procIsWindowVisible  = user32.NewProc("IsWindowVisible")
	procGetWindowRect    = user32.NewProc("GetWindowRect")
	procPostMessage      = user32.NewProc("PostMessageW")
)

const (
	WM_LBUTTONDOWN = 0x0201
	WM_LBUTTONUP   = 0x0202
	WM_CHAR        = 0x0102
	WM_KEYDOWN     = 0x0100
	WM_KEYUP       = 0x0101

	VK_TAB   = 0x09
	VK_ENTER = 0x0D
)

type RECT struct{ Left, Top, Right, Bottom int32 }
type HWNDHolder struct{ h syscall.Handle }

func findWindowByTitleContains(substr string) (syscall.Handle, error) {
	var found HWNDHolder

	cb := syscall.NewCallback(func(hwnd uintptr, lparam uintptr) uintptr {
		vis, _, _ := procIsWindowVisible.Call(hwnd)
		if vis == 0 {
			return 1
		}

		length, _, _ := procGetWindowTextLen.Call(hwnd)
		if length == 0 {
			return 1
		}

		buf := make([]uint16, length+1)
		procGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
		title := syscall.UTF16ToString(buf)

		if strings.Contains(title, substr) {
			found.h = syscall.Handle(hwnd)
			return 0
		}
		return 1
	})

	ret, _, err := procEnumWindows.Call(cb, 0)
	if ret == 0 && err != nil && found.h == 0 {
		return 0, fmt.Errorf("EnumWindows failed: %v", err)
	}

	if found.h == 0 {
		return 0, fmt.Errorf("no window contains title %q", substr)
	}

	return found.h, nil
}

func getWindowRect(hwnd syscall.Handle) (RECT, error) {
	var rc RECT
	r, _, err := procGetWindowRect.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&rc)))
	if r == 0 {
		return rc, fmt.Errorf("GetWindowRect failed: %v", err)
	}
	return rc, nil
}

func postClick(hwnd syscall.Handle, x, y int) {
	lParam := uint32((y<<16)&0xffff0000 | (x & 0xffff))
	procPostMessage.Call(uintptr(hwnd), WM_LBUTTONDOWN, 1, uintptr(lParam))
	time.Sleep(40 * time.Millisecond)
	procPostMessage.Call(uintptr(hwnd), WM_LBUTTONUP, 0, uintptr(lParam))
}

func postString(hwnd syscall.Handle, s string) {
	for _, r := range s {
		procPostMessage.Call(uintptr(hwnd), WM_CHAR, uintptr(r), 0)
		time.Sleep(20 * time.Millisecond)
	}
}

func postKey(hwnd syscall.Handle, vk uint32) {
	procPostMessage.Call(uintptr(hwnd), WM_KEYDOWN, uintptr(vk), 0)
	time.Sleep(15 * time.Millisecond)
	procPostMessage.Call(uintptr(hwnd), WM_KEYUP, uintptr(vk), 0)
}

func clickCell(hwnd syscall.Handle, rc RECT, cellW, cellH, col, row int) {
	cx := int(rc.Left) + col*cellW + cellW/2
	cy := int(rc.Top) + row*cellH + cellH/2
	postClick(hwnd, cx-int(rc.Left), cy-int(rc.Top))
	time.Sleep(250 * time.Millisecond)
}

func runV1(opts V1Options) error {
	username := strings.TrimSpace(opts.AccountUsername)
	password := strings.TrimSpace(opts.AccountPassword)

	hwnd, err := findWindowByTitleContains("Riot Client")
	if err != nil {
		return err
	}

	rc, err := getWindowRect(hwnd)
	if err != nil {
		return err
	}

	applyDefaults(&opts)

	size := opts.GridSize
	if size <= 0 {
		size = 30
	}

	w := int(rc.Right - rc.Left)
	h := int(rc.Bottom - rc.Top)
	cellW := w / size
	cellH := h / size

	if opts.Click1 != "" {
		c, r, err := parseCell(opts.Click1)
		if err != nil {
			return err
		}
		clickCell(hwnd, rc, cellW, cellH, c, r)
	}

	if opts.Click2 != "" {
		time.Sleep(time.Duration(opts.BetweenClickMs) * time.Millisecond)
		c, r, err := parseCell(opts.Click2)
		if err != nil {
			return err
		}
		clickCell(hwnd, rc, cellW, cellH, c, r)
	}

	time.Sleep(900 * time.Millisecond)

	if opts.LoginUserCell != "" {
		c, r, err := parseCell(opts.LoginUserCell)
		if err != nil {
			return err
		}

		clickCell(hwnd, rc, cellW, cellH, c, r)

		if username != "" {
			postString(hwnd, username)
		}
	}

	if opts.LoginPassCell != "" {
		c, r, err := parseCell(opts.LoginPassCell)
		if err != nil {
			return err
		}

		clickCell(hwnd, rc, cellW, cellH, c, r)

		if password != "" {
			postString(hwnd, password)
		}
	}

	if opts.LoginButtonCell != "" {
		c, r, err := parseCell(opts.LoginButtonCell)
		if err != nil {
			return err
		}
		clickCell(hwnd, rc, cellW, cellH, c, r)
	}

	return nil
}

func parseCell(s string) (int, int, error) {
	parts := strings.Split(s, ",")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("invalid cell: %s", s)
	}

	ci, err := strconv.Atoi(strings.TrimSpace(parts[0]))
	if err != nil {
		return 0, 0, err
	}

	ri, err := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err != nil {
		return 0, 0, err
	}

	return ci - 1, ri - 1, nil
}

type V1Options struct {
	GridSize           int     `json:"gridSize"`
	BetweenClickMs     int     `json:"betweenClickMs"`
	Click1             string  `json:"click1"`
	Click2             string  `json:"click2"`
	LoginUserCell      string  `json:"loginUserCell"`
	LoginPassCell      string  `json:"loginPassCell"`
	LoginButtonCell    string  `json:"loginButtonCell"`
	IconOffsetXPerc    float64 `json:"iconOffsetXPerc"`
	IconOffsetYPerc    float64 `json:"iconOffsetYPerc"`
	SignOutOffsetXPerc float64 `json:"signOutOffsetXPerc"`
	SignOutOffsetYPerc float64 `json:"signOutOffsetYPerc"`
	AccountUsername    string  `json:"accountUsername,omitempty"`
	AccountPassword    string  `json:"accountPassword,omitempty"`
}

func applyDefaults(o *V1Options) {
	if o.GridSize == 0 {
		o.GridSize = 30
	}
	if o.BetweenClickMs == 0 {
		o.BetweenClickMs = 1500
	}
	if o.Click1 == "" {
		o.Click1 = "25,3"
	}
	if o.Click2 == "" {
		o.Click2 = "21,12"
	}
	if o.LoginUserCell == "" {
		o.LoginUserCell = "2,10"
	}
	if o.LoginPassCell == "" {
		o.LoginPassCell = "2,12"
	}
	if o.LoginButtonCell == "" {
		o.LoginButtonCell = "4,25"
	}
	if o.IconOffsetXPerc == 0 {
		o.IconOffsetXPerc = 0.92
	}
	if o.IconOffsetYPerc == 0 {
		o.IconOffsetYPerc = 0.06
	}
	if o.SignOutOffsetXPerc == 0 {
		o.SignOutOffsetXPerc = 0.92
	}
	if o.SignOutOffsetYPerc == 0 {
		o.SignOutOffsetYPerc = 0.18
	}
}

func (a *App) StartV1(opts V1Options) string {
	go func() {
		if err := runV1(opts); err != nil {
			fmt.Println("v1 runner error:", err)
		} else {
			fmt.Println("v1 runner: completed")
		}
	}()
	return "started"
}
