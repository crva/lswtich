package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"io/ioutil"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

// Minimal, self-contained Windows automation for Riot Client.
// - Uses PostMessage for background clicks/typing where possible.
// - Provides calibration and a grid helper to pick click cells.
// - Grid-based commands allow specifying cells (col,row) on an N×N grid.

// Default click offsets expressed as fractions of client width/height.
var (
	iconOffsetXPerc    = 0.92
	iconOffsetYPerc    = 0.06
	signOutOffsetXPerc = 0.92
	signOutOffsetYPerc = 0.18

	shortDelay = 600 * time.Millisecond
	longDelay  = 1500 * time.Millisecond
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

var (
	gdi32                      = syscall.NewLazyDLL("gdi32.dll")
	procCreateCompatibleDC     = gdi32.NewProc("CreateCompatibleDC")
	procCreateCompatibleBitmap = gdi32.NewProc("CreateCompatibleBitmap")
	procSelectObject           = gdi32.NewProc("SelectObject")
	procBitBlt                 = gdi32.NewProc("BitBlt")
	procGetDIBits              = gdi32.NewProc("GetDIBits")
	procDeleteObject           = gdi32.NewProc("DeleteObject")
	procDeleteDC               = gdi32.NewProc("DeleteDC")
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

// postClick posts WM_LBUTTONDOWN/UP to the window's client coordinates so the
// real cursor is not moved.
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

// captureWindowImage captures a screenshot of the given window RECT and
// returns it as an *image.RGBA.
func captureWindowImage(hwnd syscall.Handle, rc RECT) (*image.RGBA, error) {
	width := int(rc.Right - rc.Left)
	height := int(rc.Bottom - rc.Top)
	if width <= 0 || height <= 0 {
		return nil, fmt.Errorf("invalid window size")
	}

	// Get screen DC and create a compatible memory DC and bitmap
	hdcScreen, _, _ := user32.NewProc("GetDC").Call(0)
	memDC, _, _ := procCreateCompatibleDC.Call(hdcScreen)
	hbmp, _, _ := procCreateCompatibleBitmap.Call(hdcScreen, uintptr(width), uintptr(height))
	oldObj, _, _ := procSelectObject.Call(memDC, hbmp)
	// Copy the window area from screen into our bitmap
	procBitBlt.Call(memDC, 0, 0, uintptr(width), uintptr(height), hdcScreen, uintptr(rc.Left), uintptr(rc.Top), SRCCOPY)

	// Prepare BITMAPINFOHEADER for GetDIBits
	type BIH struct {
		BiSize          uint32
		BiWidth         int32
		BiHeight        int32
		BiPlanes        uint16
		BiBitCount      uint16
		BiCompression   uint32
		BiSizeImage     uint32
		BiXPelsPerMeter int32
		BiYPelsPerMeter int32
		BiClrUsed       uint32
		BiClrImportant  uint32
	}
	var bi BIH
	bi.BiSize = uint32(unsafe.Sizeof(bi))
	bi.BiWidth = int32(width)
	bi.BiHeight = int32(-height) // top-down
	bi.BiPlanes = 1
	bi.BiBitCount = 32

	rowBytes := width * 4
	buf := make([]byte, rowBytes*height)
	ret, _, err := procGetDIBits.Call(memDC, hbmp, 0, uintptr(height), uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&bi)), 0)
	if ret == 0 {
		procSelectObject.Call(memDC, oldObj)
		procDeleteObject.Call(hbmp)
		procDeleteDC.Call(memDC)
		user32.NewProc("ReleaseDC").Call(0, hdcScreen)
		return nil, fmt.Errorf("GetDIBits failed: %v", err)
	}

	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			i := y*rowBytes + x*4
			b := buf[i+0]
			g := buf[i+1]
			r := buf[i+2]
			a := buf[i+3]
			img.SetRGBA(x, y, color.RGBA{r, g, b, a})
		}
	}

	// cleanup
	procSelectObject.Call(memDC, oldObj)
	procDeleteObject.Call(hbmp)
	procDeleteDC.Call(memDC)
	user32.NewProc("ReleaseDC").Call(0, hdcScreen)
	return img, nil
}

// drawGridAndSave overlays an N×N grid and simple markers and saves grid.png
func drawGridAndSave(img *image.RGBA, n int) error {
	bounds := img.Bounds()
	w := bounds.Dx()
	h := bounds.Dy()
	out := image.NewRGBA(bounds)
	draw.Draw(out, bounds, img, image.Point{0, 0}, draw.Src)

	gray := color.RGBA{200, 200, 200, 180}
	// vertical lines
	for i := 0; i <= n; i++ {
		x := i * w / n
		for y := 0; y < h; y++ {
			out.SetRGBA(x, y, gray)
		}
	}
	// horizontal lines
	for j := 0; j <= n; j++ {
		y := j * h / n
		for x := 0; x < w; x++ {
			out.SetRGBA(x, y, gray)
		}
	}

	red := color.RGBA{220, 40, 40, 255}
	blue := color.RGBA{40, 120, 220, 255}
	for j := 0; j < n; j++ {
		for i := 0; i < n; i++ {
			cx := i*w/n + w/(2*n)
			cy := j*h/n + h/(2*n)
			for dx := -3; dx <= 3; dx++ {
				if cx+dx >= 0 && cx+dx < w && cy >= 0 && cy < h {
					out.SetRGBA(cx+dx, cy, blue)
				}
			}
			for dy := -3; dy <= 3; dy++ {
				if cy+dy >= 0 && cy+dy < h && cx >= 0 && cx < w {
					out.SetRGBA(cx, cy+dy, blue)
				}
			}
			tx := i*w/n + 5
			ty := j*h/n + 5
			if tx >= 0 && tx < w && ty >= 0 && ty < h {
				out.SetRGBA(tx, ty, red)
			}
		}
	}

	f, err := os.Create("grid.png")
	if err != nil {
		return err
	}
	defer f.Close()
	if err := png.Encode(f, out); err != nil {
		return err
	}
	fmt.Println("Saved grid.png")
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

func main() {
	// CLI flags
	calibrate := flag.Bool("calibrate", false, "print window rect and computed click coordinates")
	fIconXPerc := flag.Float64("icon-offset-x-pct", iconOffsetXPerc, "icon X offset as fraction of width (0..1)")
	fIconYPerc := flag.Float64("icon-offset-y-pct", iconOffsetYPerc, "icon Y offset as fraction of height (0..1)")
	fSignXPerc := flag.Float64("signout-offset-x-pct", signOutOffsetXPerc, "sign out X offset as fraction of width (0..1)")
	fSignYPerc := flag.Float64("signout-offset-y-pct", signOutOffsetYPerc, "sign out Y offset as fraction of height (0..1)")
	grid := flag.Int("grid", 0, "capture window and draw NxN grid image (save as grid.png)")
	gridSize := flag.Int("grid-size", 30, "grid size used when interpreting --click1/--click2 (default 30)")
	betweenClickMs := flag.Int("between-click-delay-ms", 1000, "milliseconds to wait between click1 and click2")
	click1 := flag.String("click1", "", "first click cell as 'col,row' (1-based) relative to top-left")
	click2 := flag.String("click2", "", "second click cell as 'col,row' (1-based) relative to top-left")
	loginUserCell := flag.String("login-user-cell", "", "cell 'col,row' for username field (1-based)")
	loginPassCell := flag.String("login-pass-cell", "", "cell 'col,row' for password field (1-based)")
	loginButtonCell := flag.String("login-button-cell", "", "cell 'col,row' for login button (1-based)")
	flag.Parse()

	// apply flags
	dicon := *fIconXPerc
	iconOffsetXPerc = dicon
	iconOffsetYPerc = *fIconYPerc
	signOutOffsetXPerc = *fSignXPerc
	signOutOffsetYPerc = *fSignYPerc

	// read credentials (not required for calibrate/grid)
	data, err := ioutil.ReadFile("credentials.txt")
	if err != nil && !*calibrate && *grid == 0 {
		fmt.Println("could not read credentials.txt:", err)
		os.Exit(1)
	}
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	username, password := "", ""
	if len(lines) >= 2 {
		username = strings.TrimSpace(lines[0])
		password = strings.TrimSpace(lines[1])
	}

	// find Riot Client window
	hwnd, err := findWindowByTitleContains("Riot Client")
	if err != nil {
		fmt.Println("could not find Riot window:", err)
		os.Exit(1)
	}

	// get window rect early
	rc, err := getWindowRect(hwnd)
	if err != nil {
		fmt.Println("could not get window rect:", err)
		os.Exit(1)
	}

	// calibrate
	if *calibrate {
		w := int(rc.Right - rc.Left)
		h := int(rc.Bottom - rc.Top)
		fmt.Println("Window rect:")
		fmt.Printf("  Left=%d Top=%d Right=%d Bottom=%d\n", rc.Left, rc.Top, rc.Right, rc.Bottom)
		absIconX := int(float64(int(rc.Left)) + iconOffsetXPerc*float64(w))
		absIconY := int(float64(int(rc.Top)) + iconOffsetYPerc*float64(h))
		fmt.Println("Icon click:")
		fmt.Printf("  percentage: x=%.3f y=%.3f\n", iconOffsetXPerc, iconOffsetYPerc)
		fmt.Printf("  absolute: %d,%d\n", absIconX, absIconY)
		absSignX := int(float64(int(rc.Left)) + signOutOffsetXPerc*float64(w))
		absSignY := int(float64(int(rc.Top)) + signOutOffsetYPerc*float64(h))
		fmt.Println("Sign out click:")
		fmt.Printf("  percentage: x=%.3f y=%.3f\n", signOutOffsetXPerc, signOutOffsetYPerc)
		fmt.Printf("  absolute: %d,%d\n", absSignX, absSignY)
		if username != "" {
			fmt.Println("Typing will send username and password to the window (background).")
		} else {
			fmt.Println("No credentials found; calibrate only.")
		}
		return
	}

	// grid image helper
	if *grid > 0 {
		img, err := captureWindowImage(hwnd, rc)
		if err != nil {
			fmt.Println("capture failed:", err)
			os.Exit(1)
		}
		drawGridAndSave(img, *grid)
		cmd := exec.Command("cmd", "/C", "start", "", "grid.png")
		if err := cmd.Run(); err != nil {
			fmt.Println("saved grid.png but failed to open automatically:", err)
			fmt.Println("Open grid.png in your image viewer.")
		}
		return
	}

	// grid-based clicks (sign out flow)
	if *click1 != "" || *click2 != "" {
		size := *gridSize
		if size <= 0 {
			fmt.Println("invalid --grid-size")
			os.Exit(1)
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
			// small settle
			time.Sleep(300 * time.Millisecond)
		}

		if *click1 != "" {
			ci, ri, err := parseCell(*click1)
			if err != nil {
				fmt.Println("invalid --click1:", err)
				os.Exit(1)
			}
			doClick(ci, ri)
			if *click2 != "" {
				time.Sleep(time.Duration(*betweenClickMs) * time.Millisecond)
			}
		}
		if *click2 != "" {
			ci, ri, err := parseCell(*click2)
			if err != nil {
				fmt.Println("invalid --click2:", err)
				os.Exit(1)
			}
			doClick(ci, ri)
		}

		fmt.Println("Done: performed grid-based clicks.")

		// perform sign-in clicks/typing if requested
		if *loginUserCell != "" || *loginPassCell != "" || *loginButtonCell != "" {
			// allow UI to settle after sign out
			time.Sleep(1000 * time.Millisecond)

			if *loginUserCell != "" {
				ci, ri, err := parseCell(*loginUserCell)
				if err != nil {
					fmt.Println("invalid --login-user-cell:", err)
					os.Exit(1)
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

			if *loginPassCell != "" {
				ci, ri, err := parseCell(*loginPassCell)
				if err != nil {
					fmt.Println("invalid --login-pass-cell:", err)
					os.Exit(1)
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

			if *loginButtonCell != "" {
				ci, ri, err := parseCell(*loginButtonCell)
				if err != nil {
					fmt.Println("invalid --login-button-cell:", err)
					os.Exit(1)
				}
				bx := int(rc.Left) + ci*cellW + cellW/2
				by := int(rc.Top) + ri*cellH + cellH/2
				fmt.Printf("Click login button cell %d,%d -> %d,%d\n", ci+1, ri+1, bx, by)
				postClick(hwnd, bx-int(rc.Left), by-int(rc.Top))
			}
		}

		return
	}

	// Default sign-out flow using percentage offsets
	w := int(rc.Right - rc.Left)
	h := int(rc.Bottom - rc.Top)
	absIconX := int(float64(int(rc.Left)) + iconOffsetXPerc*float64(w))
	absIconY := int(float64(int(rc.Top)) + iconOffsetYPerc*float64(h))
	postClick(hwnd, absIconX-int(rc.Left), absIconY-int(rc.Top))
	time.Sleep(shortDelay)
	absSignX := int(float64(int(rc.Left)) + signOutOffsetXPerc*float64(w))
	absSignY := int(float64(int(rc.Top)) + signOutOffsetYPerc*float64(h))
	postClick(hwnd, absSignX-int(rc.Left), absSignY-int(rc.Top))
	time.Sleep(longDelay)

	// After sign-out attempt, type creds using POST messages and press Enter
	if username != "" {
		postString(hwnd, username)
		time.Sleep(100 * time.Millisecond)
		postKey(hwnd, 0x09) // TAB
		time.Sleep(120 * time.Millisecond)
		postString(hwnd, password)
		time.Sleep(120 * time.Millisecond)
		postKey(hwnd, 0x0D) // ENTER
	}

	fmt.Println("Done: attempted disconnect and login (adjust offsets if needed).")
}
