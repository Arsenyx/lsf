package main

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"golang.org/x/sys/unix"
	"syscall"
)

type FileInfo struct {
	Name     string
	Perms    string
	Links    int64
	Owner    string
	Group    string
	Size     string
	Date     string
}

type ColumnWidths struct {
	Perms int
	Links int
	Owner int
	Group int
	Size  int
	Date  int
	Name  int
}

// humanReadableSize converts bytes to a human-friendly string (KB/MB/...).
func humanReadableSize(size int64) string {
	const unit = 1024
	if size < unit {
		return fmt.Sprintf("%dB", size)
	}
	div, exp := int64(unit), 0
	for n := size / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f%c", float64(size)/float64(div), "KMGTPE"[exp])
}

// getTerminalWidth tries to read terminal size via ioctl (TIOCGWINSZ).
// Falls back to 80 if it fails.
func getTerminalWidth() int {
	ws, err := unix.IoctlGetWinsize(int(os.Stdout.Fd()), unix.TIOCGWINSZ)
	if err != nil {
		// Fallback to 80 columns if ioctl fails
		return 80
	}
	if ws.Col == 0 {
		return 80
	}
	return int(ws.Col)
}

// collectAllFiles collects entries in current dir and splits them into
// dirs, hidden dirs, files, hidden files.
func collectAllFiles() ([]FileInfo, []FileInfo, []FileInfo, []FileInfo) {
	dirs := []FileInfo{}
	hiddenDirs := []FileInfo{}
	files := []FileInfo{}
	hiddenFiles := []FileInfo{}

	entries, err := os.ReadDir(".")
	if err != nil {
		return dirs, hiddenDirs, files, hiddenFiles
	}

	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			continue
		}

		// Use unix stat to get link count and uid/gid
		sys, ok := info.Sys().(*syscall.Stat_t)
		if !ok {
			continue
		}

		perms := info.Mode().String()
		links := sys.Nlink
		owner := fmt.Sprintf("%d", sys.Uid) // Simplified: numeric UID
		group := fmt.Sprintf("%d", sys.Gid) // Simplified: numeric GID
		size := humanReadableSize(info.Size())
		modTime := info.ModTime()
		date := modTime.Format("2006-01-02 15:04:05")
		name := entry.Name()
		isHidden := strings.HasPrefix(name, ".")

		fileInfo := FileInfo{
			Name:  name,
			Perms: perms,
			Links: int64(links),
			Owner: owner,
			Group: group,
			Size:  size,
			Date:  date,
		}

		if entry.IsDir() {
			if isHidden {
				hiddenDirs = append(hiddenDirs, fileInfo)
			} else {
				dirs = append(dirs, fileInfo)
			}
		} else {
			if isHidden {
				hiddenFiles = append(hiddenFiles, fileInfo)
			} else {
				files = append(files, fileInfo)
			}
		}
	}

	return dirs, hiddenDirs, files, hiddenFiles
}

// cellWidth returns the number of characters used by a single column in borders,
// accounting for the single space padding on each side inside the cell.
func cellWidth(w int) int {
	return w + 2 // one space left + one space right inside cell
}

// calculateMaxWidths computes maximal column widths across groups and clamps NAME
// based on terminal width. Note: it uses getTerminalWidth() which calls ioctl.
func calculateMaxWidths(allGroups [][]FileInfo) ColumnWidths {
	widths := ColumnWidths{
		Perms: 5,
		Links: 3,
		Owner: 5,
		Group: 5,
		Size:  4,
		Date:  19,
		Name:  4,
	}

	for _, group := range allGroups {
		for _, file := range group {
			if len(file.Perms) > widths.Perms {
				widths.Perms = len(file.Perms)
			}
			linksStr := fmt.Sprintf("%d", file.Links)
			if len(linksStr) > widths.Links {
				widths.Links = len(linksStr)
			}
			if len(file.Owner) > widths.Owner {
				widths.Owner = len(file.Owner)
			}
			if len(file.Group) > widths.Group {
				widths.Group = len(file.Group)
			}
			if len(file.Size) > widths.Size {
				widths.Size = len(file.Size)
			}
			if len(file.Date) > widths.Date {
				widths.Date = len(file.Date)
			}
			if len(file.Name) > widths.Name {
				widths.Name = len(file.Name)
			}
		}
	}

	// Calculate available width for NAME using terminal width (ioctl)
	termWidth := getTerminalWidth()

	// Number of columns
	cols := 7
	// Sum of cell widths (content + 2 spaces per cell)
	sumCells := cellWidth(widths.Perms) + cellWidth(widths.Links) + cellWidth(widths.Owner) +
		cellWidth(widths.Group) + cellWidth(widths.Size) + cellWidth(widths.Date) + cellWidth(widths.Name)

	// The inner area between outer vertical bars for title = sumCells + (cols-1)
	// because columns are separated by one vertical-bar position when drawing borders,
	// but title spans the whole inner area including those positions.
	innerWidth := sumCells + (cols - 1)

	availableForName := termWidth - (sumCells - cellWidth(widths.Name) + (cols - 1))
	// availableForName equals: termWidth - (other columns' cell widths) - (cols-1)
	// so it represents how many chars remain for the NAME content (not counting its two padding spaces).

	if availableForName < 10 {
		widths.Name = 10
	} else if widths.Name > availableForName {
		widths.Name = availableForName
	} else if widths.Name > 50 {
		widths.Name = 50
	}

	// Recompute innerWidth if NAME changed (not strictly necessary downstream but kept consistent)
	_ = innerWidth

	return widths
}

// Helper: printTopBorder prints the top border using the box-drawing characters.
func printTopBorder(w ColumnWidths) {
	fmt.Print("╭")
	fmt.Print(strings.Repeat("─", cellWidth(w.Perms)))
	fmt.Print("┬")
	fmt.Print(strings.Repeat("─", cellWidth(w.Links)))
	fmt.Print("┬")
	fmt.Print(strings.Repeat("─", cellWidth(w.Owner)))
	fmt.Print("┬")
	fmt.Print(strings.Repeat("─", cellWidth(w.Group)))
	fmt.Print("┬")
	fmt.Print(strings.Repeat("─", cellWidth(w.Size)))
	fmt.Print("┬")
	fmt.Print(strings.Repeat("─", cellWidth(w.Date)))
	fmt.Print("┬")
	fmt.Print(strings.Repeat("─", cellWidth(w.Name)))
	fmt.Println("╮")
}

// Helper: printMiddleSeparator prints a separator used between header and rows.
func printMiddleSeparator(w ColumnWidths) {
	fmt.Print("├")
	fmt.Print(strings.Repeat("─", cellWidth(w.Perms)))
	fmt.Print("┼")
	fmt.Print(strings.Repeat("─", cellWidth(w.Links)))
	fmt.Print("┼")
	fmt.Print(strings.Repeat("─", cellWidth(w.Owner)))
	fmt.Print("┼")
	fmt.Print(strings.Repeat("─", cellWidth(w.Group)))
	fmt.Print("┼")
	fmt.Print(strings.Repeat("─", cellWidth(w.Size)))
	fmt.Print("┼")
	fmt.Print(strings.Repeat("─", cellWidth(w.Date)))
	fmt.Print("┼")
	fmt.Print(strings.Repeat("─", cellWidth(w.Name)))
	fmt.Println("┤")
}

// Helper: printBottomBorder prints the bottom border of the table.
func printBottomBorder(w ColumnWidths) {
	fmt.Print("╰")
	fmt.Print(strings.Repeat("─", cellWidth(w.Perms)))
	fmt.Print("┴")
	fmt.Print(strings.Repeat("─", cellWidth(w.Links)))
	fmt.Print("┴")
	fmt.Print(strings.Repeat("─", cellWidth(w.Owner)))
	fmt.Print("┴")
	fmt.Print(strings.Repeat("─", cellWidth(w.Group)))
	fmt.Print("┴")
	fmt.Print(strings.Repeat("─", cellWidth(w.Size)))
	fmt.Print("┴")
	fmt.Print(strings.Repeat("─", cellWidth(w.Date)))
	fmt.Print("┴")
	fmt.Print(strings.Repeat("─", cellWidth(w.Name)))
	fmt.Println("╯")
}

// printTable prints one category (title + header + rows) using separated border helpers.
func printTable(title string, files []FileInfo, widths ColumnWidths) {
	if len(files) == 0 {
		return
	}

	// Sort files by name (case-insensitive)
	sort.Slice(files, func(i, j int) bool {
		return strings.ToLower(files[i].Name) < strings.ToLower(files[j].Name)
	})

	// Top border
	printTopBorder(widths)

	// Compute inner width for title centering:
	cols := 7
	sumCells := cellWidth(widths.Perms) + cellWidth(widths.Links) + cellWidth(widths.Owner) +
		cellWidth(widths.Group) + cellWidth(widths.Size) + cellWidth(widths.Date) + cellWidth(widths.Name)
	innerWidth := sumCells + (cols - 1) // see notes in calculateMaxWidths

	// Center the title in the inner area
	if len(title) > innerWidth {
		title = title[:innerWidth]
	}
	leftPad := (innerWidth - len(title)) / 2
	rightPad := innerWidth - len(title) - leftPad
	fmt.Printf("│%s%s%s│\n", strings.Repeat(" ", leftPad), title, strings.Repeat(" ", rightPad))

	// Separator under title
	printMiddleSeparator(widths)

	// Column headers (we keep same spacing scheme used in rows)
	fmt.Printf("│ %-*s │ %*s │ %-*s │ %-*s │ %*s │ %-*s │ %-*s │\n",
		widths.Perms, "PERMS",
		widths.Links, "LNK",
		widths.Owner, "OWNER",
		widths.Group, "GROUP",
		widths.Size, "SIZE",
		widths.Date, "DATE",
		widths.Name, "NAME")

	// Separator after headers
	printMiddleSeparator(widths)

	// Rows
	for _, file := range files {
		displayName := file.Name
		if len(displayName) > widths.Name {
			displayName = displayName[:widths.Name-1] + "…"
		}

		fmt.Printf("│ %-*s │ %*d │ %-*s │ %-*s │ %*s │ %-*s │ %-*s │\n",
			widths.Perms, file.Perms,
			widths.Links, file.Links,
			widths.Owner, file.Owner,
			widths.Group, file.Group,
			widths.Size, file.Size,
			widths.Date, file.Date,
			widths.Name, displayName)
	}

	// Bottom border
	printBottomBorder(widths)
	fmt.Println()
}

func main() {
	// Gather file lists
	dirs, hiddenDirs, files, hiddenFiles := collectAllFiles()

	allGroups := [][]FileInfo{dirs, hiddenDirs, files, hiddenFiles}

	// Compute widths once (uses ioctl internally)
	widths := calculateMaxWidths(allGroups)

	// Print all categories using the same widths
	if len(dirs) > 0 {
		printTable("Directories", dirs, widths)
	}
	if len(hiddenDirs) > 0 {
		printTable("Hidden Directories", hiddenDirs, widths)
	}
	if len(files) > 0 {
		printTable("Files", files, widths)
	}
	if len(hiddenFiles) > 0 {
		printTable("Hidden Files", hiddenFiles, widths)
	}

	if len(dirs) == 0 && len(hiddenDirs) == 0 && len(files) == 0 && len(hiddenFiles) == 0 {
		fmt.Println("No files or directories found.")
	}
}

