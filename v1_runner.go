//go:build windows
// +build windows

package main

import (
	"fmt"
	"os/exec"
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
	procShowWindow       = user32.NewProc("ShowWindow")
	procSetForeground    = user32.NewProc("SetForegroundWindow")
)

const (
	WM_LBUTTONDOWN = 0x0201
	WM_LBUTTONUP   = 0x0202
	WM_CHAR        = 0x0102

	SW_RESTORE = 9
)

type RECT struct {
	Left, Top, Right, Bottom int32
}

type HWNDHolder struct {
	h syscall.Handle
}

type V1Options struct {
	GridSize        int
	BetweenClickMs  int
	Click1          string
	Click2          string
	LoginUserCell   string
	LoginPassCell   string
	LoginButtonCell string
	AccountUsername string
	AccountPassword string
}

func (a *App) StartV1(opts V1Options) string {

	go func() {

		logInfo("runner", "Closing league...")
		closeLeague()

		logInfo("runner", "Starting riot client...")
		startRiotClient()

		logInfo("runner", "Waiting for riot window...")
		hwnd := waitForRiotClientWindow()

		restoreWindow(hwnd)

		logInfo("runner", "Waiting for UI to load...")
		time.Sleep(6 * time.Second)

		logInfo("runner", "Running login automation...")
		err := runLogin(opts)
		if err != nil {
			logErrorf("runner", "Login failed: %v", err)
			return
		}

		time.Sleep(12 * time.Second)
		logInfo("runner", "Launching league...")
		startLeague()

		logInfo("runner", "Done")

	}()

	return "started"
}

func closeLeague() {

	killProcess("LeagueClientUx.exe")
	killProcess("LeagueClient.exe")

	for processExists("LeagueClientUx.exe") || processExists("LeagueClient.exe") {
		time.Sleep(500 * time.Millisecond)
	}
}

func startRiotClient() {

	cmd := exec.Command(
		`C:\Riot Games\Riot Client\RiotClientServices.exe`,
	)

	cmd.Start()
}

func startLeague() {

	cmd := exec.Command(
		`C:\Riot Games\Riot Client\RiotClientServices.exe`,
		"--launch-product=league_of_legends",
		"--launch-patchline=live",
	)

	cmd.Start()
}

func waitForRiotClientWindow() syscall.Handle {

	for {

		hwnd, err := findWindow("Riot Client")

		if err == nil {
			return hwnd
		}

		time.Sleep(1 * time.Second)
	}
}

func restoreWindow(hwnd syscall.Handle) {

	procShowWindow.Call(uintptr(hwnd), SW_RESTORE)
	procSetForeground.Call(uintptr(hwnd))

	time.Sleep(2 * time.Second)
}

func killProcess(name string) {

	snap, _ := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	defer syscall.CloseHandle(snap)

	var proc syscall.ProcessEntry32
	proc.Size = uint32(unsafe.Sizeof(proc))

	err := syscall.Process32First(snap, &proc)

	for err == nil {

		exe := syscall.UTF16ToString(proc.ExeFile[:])

		if strings.EqualFold(exe, name) {

			h, err := syscall.OpenProcess(syscall.PROCESS_TERMINATE, false, proc.ProcessID)
			if err == nil {
				syscall.TerminateProcess(h, 0)
				syscall.CloseHandle(h)
			}

		}

		err = syscall.Process32Next(snap, &proc)
	}
}

func processExists(name string) bool {

	snap, _ := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	defer syscall.CloseHandle(snap)

	var proc syscall.ProcessEntry32
	proc.Size = uint32(unsafe.Sizeof(proc))

	err := syscall.Process32First(snap, &proc)

	for err == nil {

		exe := syscall.UTF16ToString(proc.ExeFile[:])

		if strings.EqualFold(exe, name) {
			return true
		}

		err = syscall.Process32Next(snap, &proc)
	}

	return false
}

func runLogin(opts V1Options) error {

	hwnd, err := findWindow("Riot Client")
	if err != nil {
		return err
	}

	rc, err := getWindowRect(hwnd)
	if err != nil {
		return err
	}

	grid := opts.GridSize
	if grid == 0 {
		grid = 30
	}

	w := int(rc.Right - rc.Left)
	h := int(rc.Bottom - rc.Top)

	cellW := w / grid
	cellH := h / grid

	clickCell(hwnd, rc, cellW, cellH, opts.Click1)

	time.Sleep(time.Duration(opts.BetweenClickMs) * time.Millisecond)

	clickCell(hwnd, rc, cellW, cellH, opts.Click2)

	time.Sleep(800 * time.Millisecond)

	clickCell(hwnd, rc, cellW, cellH, opts.LoginUserCell)
	postString(hwnd, opts.AccountUsername)

	clickCell(hwnd, rc, cellW, cellH, opts.LoginPassCell)
	postString(hwnd, opts.AccountPassword)

	clickCell(hwnd, rc, cellW, cellH, opts.LoginButtonCell)

	return nil
}

func findWindow(substr string) (syscall.Handle, error) {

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

	procEnumWindows.Call(cb, 0)

	if found.h == 0 {
		return 0, fmt.Errorf("riot client window not found")
	}

	return found.h, nil
}

func getWindowRect(hwnd syscall.Handle) (RECT, error) {

	var rc RECT

	r, _, err := procGetWindowRect.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&rc)))

	if r == 0 {
		return rc, err
	}

	return rc, nil
}

func clickCell(hwnd syscall.Handle, rc RECT, cellW, cellH int, cell string) {

	col, row, err := parseCell(cell)
	if err != nil {
		return
	}

	x := col*cellW + cellW/2
	y := row*cellH + cellH/2

	postClick(hwnd, x, y)

	time.Sleep(250 * time.Millisecond)
}

func parseCell(s string) (int, int, error) {

	parts := strings.Split(s, ",")

	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("invalid cell")
	}

	c, _ := strconv.Atoi(strings.TrimSpace(parts[0]))
	r, _ := strconv.Atoi(strings.TrimSpace(parts[1]))

	return c - 1, r - 1, nil
}

func postClick(hwnd syscall.Handle, x, y int) {

	l := uintptr((y<<16)&0xffff0000 | (x & 0xffff))

	procPostMessage.Call(uintptr(hwnd), WM_LBUTTONDOWN, 1, l)

	time.Sleep(40 * time.Millisecond)

	procPostMessage.Call(uintptr(hwnd), WM_LBUTTONUP, 0, l)
}

func postString(hwnd syscall.Handle, s string) {

	for _, r := range s {

		procPostMessage.Call(uintptr(hwnd), WM_CHAR, uintptr(r), 0)

		time.Sleep(20 * time.Millisecond)
	}
}
