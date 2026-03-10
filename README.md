# Riot Client quick-login MVP

This minimal MVP automates signing out and signing back into the Riot Client on Windows using only the Go executable (no external tools required).

Setup

- Provide credentials via the frontend UI (Accounts) or extend the frontend to pass `accountUsername` and `accountPassword` in the `StartV1` options.

Quick run

```powershell
go run .
```

This runs the default sign-out flow (percentage-based offsets). If the frontend provides credentials via the `StartV1` options, they will be used for login.

All flags

- `--calibrate` : Print the Riot client window rectangle and the absolute coordinates computed from the current percentage offsets. Use this to verify where percentage-based clicks will land.
- `--icon-offset-x-pct` `--icon-offset-y-pct` : Icon click as fraction of client width/height (0..1). Defaults match the values in `main.go`.
- `--signout-offset-x-pct` `--signout-offset-y-pct` : Sign out menu click as fraction of client width/height (0..1).
- `--grid N` : Capture the client window and save an N×N grid overlay as `grid.png` (helpful for manual calibration). Example: `--grid 30`.
- `--grid-size` : Grid size used when interpreting `--click1`/`--click2` and login cell flags (default 30).
- `--between-click-delay-ms` : Milliseconds to wait between `--click1` and `--click2` (default 1000).
- `--click1` / `--click2` : Specify first and second clicks as `col,row` (1-based) on an N×N grid. Useful when percentage offsets are unreliable. Example: `--click1 25,3 --click2 21,11`.
- `--login-user-cell` / `--login-pass-cell` / `--login-button-cell` : Cells for username field, password field, and login button (each as `col,row`, 1-based). When provided, the program will click these cells and send the credentials provided via the frontend options (if any).

Examples

- Default sign-out and automatic typing (uses percentage offsets):

```powershell
go run .
```

- Use grid-based clicks for sign-out then sign-in (30×30 grid example):

```powershell
go run . --grid-size 30 --click1 25,3 --click2 21,11 --login-user-cell 2,10 --login-pass-cell 2,12 --login-button-cell 4,25
```

- Generate a visual grid to inspect cell positions (saves `grid.png` and attempts to open it):

```powershell
go run . --grid 30
```

Manual calibration (step-by-step)

1. Start the Riot Client and make sure the window is fully visible on your screen.
2. Run the grid capture at the grid size you plan to use (common: 30):

```powershell
go run . --grid 30
```

3. Open `grid.png` and count columns and rows from the top-left as 1..N. Each cell's center is where the program will click when you specify `col,row`.

4. Identify the control you need to click (profile icon, Sign Out menu item, username field, password field, login button) and note the column and row numbers shown on the image.

5. Re-run the program with `--click1`/`--click2` and/or `--login-*` flags using the observed cell coordinates. Example (using numbers from step 3):

```powershell
go run . --grid-size 30 --click1 25,3 --click2 21,11 --login-user-cell 2,10 --login-pass-cell 2,12 --login-button-cell 4,25
```

6. If the second sign-out click is too quick for your client, increase the delay with `--between-click-delay-ms` (for example 1200).

When to use percentage offsets vs grid cells

- Percentage offsets (`--icon-offset-*`, `--signout-offset-*`) are a simple default and often work across typical client sizes.
- Grid-based clicks are more robust when the client uses custom UI scaling or when exact control placement varies between versions. Generating `grid.png` is the recommended first step for manual tuning.

Troubleshooting

- If `--calibrate` shows coordinates that don't match visual controls, either adjust the percentage offsets or use `--grid` to choose cells instead.
- If posted messages (background input) have no effect, try running the program while the Riot client is focused — some controls require focus to accept input.
- Ensure the window title contains `Riot Client` (the code searches for that substring). If your client uses a different title, update the search string in `main.go`.

Notes and safety

- This tool uses Windows message posting to simulate clicks and typing. It is intended as a minimal automation helper; use responsibly.
  -- Credentials should be provided securely; avoid storing them in plaintext files in the project repository.

If you want, I can also add example wrapper scripts or a small PowerShell helper to run common flows (sign-out + sign-in), or add a `--foreground` mode to explicitly focus the Riot window.
