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

// Windows API procs we use
var (
	user32               = syscall.NewLazyDLL("user32.dll")
	procEnumWindows      = user32.NewProc("EnumWindows")
	procGetWindowTextW   = user32.NewProc("GetWindowTextW")
	procGetWindowTextLen = user32.NewProc("GetWindowTextLengthW")
	procIsWindowVisible  = user32.NewProc("IsWindowVisible")
	procGetWindowRect    = user32.NewProc("GetWindowRect")
	procPostMessage      = user32.NewProc("PostMessageW")
)

const SRCCOPY = 0x00CC0020

// RECT mirrors the Windows RECT structure.
type RECT struct{ Left, Top, Right, Bottom int32 }

type HWNDHolder struct{ h syscall.Handle }

// findWindowByTitleContains enumerates top-level windows and returns
// the first visible window whose title contains the provided substring.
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

// getWindowRect retrieves the window rectangle.
func getWindowRect(hwnd syscall.Handle) (RECT, error) {
	var rc RECT
	r, _, err := procGetWindowRect.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&rc)))
	if r == 0 {
		return rc, fmt.Errorf("GetWindowRect failed: %v", err)
	}
	return rc, nil
}

// postClick posts WM_LBUTTONDOWN/UP to the window's client coordinates
func postClick(hwnd syscall.Handle, x, y int) {
	const WM_LBUTTONDOWN = 0x0201
	const WM_LBUTTONUP = 0x0202
	lParam := uint32((y<<16)&0xffff0000 | (x & 0xffff))
	procPostMessage.Call(uintptr(hwnd), uintptr(WM_LBUTTONDOWN), uintptr(1), uintptr(lParam))
	time.Sleep(40 * time.Millisecond)
	procPostMessage.Call(uintptr(hwnd), uintptr(WM_LBUTTONUP), uintptr(0), uintptr(lParam))
}

// postString sends WM_CHAR messages to the target window (background typing).
func postString(hwnd syscall.Handle, s string) {
	const WM_CHAR = 0x0102
	for _, r := range s {
		procPostMessage.Call(uintptr(hwnd), uintptr(WM_CHAR), uintptr(r), 0)
		time.Sleep(30 * time.Millisecond)
	}
}

// postKey sends WM_KEYDOWN/UP (for keys like TAB/RETURN)
func postKey(hwnd syscall.Handle, vk uint32) {
	const WM_KEYDOWN = 0x0100
	const WM_KEYUP = 0x0101
	procPostMessage.Call(uintptr(hwnd), uintptr(WM_KEYDOWN), uintptr(vk), 0)
	time.Sleep(20 * time.Millisecond)
	procPostMessage.Call(uintptr(hwnd), uintptr(WM_KEYUP), uintptr(vk), 0)
}

// runV1 performs the default sign-out and sign-in flow using defaults
func runV1(opts V1Options) error {
	// Credentials are provided via opts (frontend) using AccountUsername/AccountPassword.
	// Do not read credentials from disk.
	username, password := opts.AccountUsername, opts.AccountPassword

	hwnd, err := findWindowByTitleContains("Riot Client")
	if err != nil {
		return fmt.Errorf("could not find Riot window: %v", err)
	}

	rc, err := getWindowRect(hwnd)
	if err != nil {
		return fmt.Errorf("could not get window rect: %v", err)
	}

	// apply defaults (1080p presets) when fields are zero/empty
	applyDefaults(&opts)

	// username/password already taken from opts; no file fallback.

	// If click1/click2 are provided, do grid-based clicks (preferred)
	if opts.Click1 != "" || opts.Click2 != "" {
		size := opts.GridSize
		if size <= 0 {
			size = 30
		}
		betweenMs := opts.BetweenClickMs
		if betweenMs <= 0 {
			betweenMs = 1000
		}

		w := int(rc.Right - rc.Left)
		h := int(rc.Bottom - rc.Top)
		cellW := w / size
		cellH := h / size

		doClick := func(col, row int) {
			if col < 0 || col >= size || row < 0 || row >= size {
				fmt.Printf("cell %d,%d out of range for grid size %d\n", col+1, row+1, size)
				return
			}
			cx := int(rc.Left) + col*cellW + cellW/2
			cy := int(rc.Top) + row*cellH + cellH/2
			fmt.Printf("Posting click to cell %d,%d -> absolute %d,%d\n", col+1, row+1, cx, cy)
			postClick(hwnd, cx-int(rc.Left), cy-int(rc.Top))
			time.Sleep(300 * time.Millisecond)
		}

		if opts.Click1 != "" {
			ci, ri, err := parseCell(opts.Click1)
			if err != nil {
				return fmt.Errorf("invalid click1: %v", err)
			}
			doClick(ci, ri)
			if opts.Click2 != "" {
				time.Sleep(time.Duration(betweenMs) * time.Millisecond)
			}
		}
		if opts.Click2 != "" {
			ci, ri, err := parseCell(opts.Click2)
			if err != nil {
				return fmt.Errorf("invalid click2: %v", err)
			}
			doClick(ci, ri)
		}

		fmt.Println("Done: performed grid-based clicks.")

		if opts.LoginUserCell != "" || opts.LoginPassCell != "" || opts.LoginButtonCell != "" {
			time.Sleep(1000 * time.Millisecond)

			if opts.LoginUserCell != "" {
				ci, ri, err := parseCell(opts.LoginUserCell)
				if err != nil {
					return fmt.Errorf("invalid login-user-cell: %v", err)
				}
				ux := int(rc.Left) + ci*cellW + cellW/2
				uy := int(rc.Top) + ri*cellH + cellH/2
				fmt.Printf("Click username cell %d,%d -> %d,%d\n", ci+1, ri+1, ux, uy)
				postClick(hwnd, ux-int(rc.Left), uy-int(rc.Top))
				time.Sleep(300 * time.Millisecond)
				if username != "" {
					postString(hwnd, username)
				}
			}

			if opts.LoginPassCell != "" {
				ci, ri, err := parseCell(opts.LoginPassCell)
				if err != nil {
					return fmt.Errorf("invalid login-pass-cell: %v", err)
				}
				px := int(rc.Left) + ci*cellW + cellW/2
				py := int(rc.Top) + ri*cellH + cellH/2
				fmt.Printf("Click password cell %d,%d -> %d,%d\n", ci+1, ri+1, px, py)
				postClick(hwnd, px-int(rc.Left), py-int(rc.Top))
				time.Sleep(300 * time.Millisecond)
				if password != "" {
					postString(hwnd, password)
				}
			}

			if opts.LoginButtonCell != "" {
				ci, ri, err := parseCell(opts.LoginButtonCell)
				if err != nil {
					return fmt.Errorf("invalid login-button-cell: %v", err)
				}
				bx := int(rc.Left) + ci*cellW + cellW/2
				by := int(rc.Top) + ri*cellH + cellH/2
				fmt.Printf("Click login button cell %d,%d -> %d,%d\n", ci+1, ri+1, bx, by)
				postClick(hwnd, bx-int(rc.Left), by-int(rc.Top))
			}
		}

		return nil
	}

	// fallback: percentage-based offsets
	iconOffsetXPerc := opts.IconOffsetXPerc
	iconOffsetYPerc := opts.IconOffsetYPerc
	signOutOffsetXPerc := opts.SignOutOffsetXPerc
	signOutOffsetYPerc := opts.SignOutOffsetYPerc

	w := int(rc.Right - rc.Left)
	h := int(rc.Bottom - rc.Top)
	absIconX := int(float64(int(rc.Left)) + iconOffsetXPerc*float64(w))
	absIconY := int(float64(int(rc.Top)) + iconOffsetYPerc*float64(h))
	postClick(hwnd, absIconX-int(rc.Left), absIconY-int(rc.Top))
	time.Sleep(600 * time.Millisecond)
	absSignX := int(float64(int(rc.Left)) + signOutOffsetXPerc*float64(w))
	absSignY := int(float64(int(rc.Top)) + signOutOffsetYPerc*float64(h))
	postClick(hwnd, absSignX-int(rc.Left), absSignY-int(rc.Top))
	time.Sleep(1500 * time.Millisecond)

	if username != "" {
		postString(hwnd, username)
		time.Sleep(100 * time.Millisecond)
		postKey(hwnd, 0x09) // TAB
		time.Sleep(120 * time.Millisecond)
		postString(hwnd, password)
		time.Sleep(120 * time.Millisecond)
		postKey(hwnd, 0x0D) // ENTER
	}

	return nil
}

// parseCell parses "col,row" (1-based) into zero-based indices.
func parseCell(s string) (int, int, error) {
	parts := strings.Split(s, ",")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("invalid cell format: %s", s)
	}
	c := strings.TrimSpace(parts[0])
	r := strings.TrimSpace(parts[1])
	ci, err := strconv.Atoi(c)
	if err != nil {
		return 0, 0, err
	}
	ri, err := strconv.Atoi(r)
	if err != nil {
		return 0, 0, err
	}
	return ci - 1, ri - 1, nil
}

type gridConfig struct {
	GridSize        int
	BetweenClickMs  int
	Click1          string
	Click2          string
	LoginUserCell   string
	LoginPassCell   string
	LoginButtonCell string
}

// V1Options represents configuration passed from the frontend.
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
	// Optional override: credentials provided from frontend
	AccountUsername    string  `json:"accountUsername,omitempty"`
	AccountPassword    string  `json:"accountPassword,omitempty"`
}

// applyDefaults fills zero-value fields with the 1080p defaults.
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

// StartV1 is exposed to the frontend; it launches the v1 flow in background.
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
