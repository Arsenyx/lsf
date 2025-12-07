package main

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"syscall"

	"golang.org/x/sys/unix"
)

type FileInfo struct {
	Name  string
	Perms string
	Links int64
	Owner string
	Group string
	Size  string
	Date  string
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

// humanReadableSize converts bytes to human-readable string.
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
	if err != nil || ws.Col == 0 {
		return 80
	}
	return int(ws.Col)
}

// collectAllFiles walks current directory entries and splits into:
// dirs, hiddenDirs, files, hiddenFiles, links, hiddenLinks
// For symlinks we read the target and get real target size if possible.
// The Name field for symlinks becomes "linkname → target".
func collectAllFiles() (
	[]FileInfo, []FileInfo,
	[]FileInfo, []FileInfo,
	[]FileInfo, []FileInfo,
) {
	dirs := []FileInfo{}
	hiddenDirs := []FileInfo{}
	files := []FileInfo{}
	hiddenFiles := []FileInfo{}
	links := []FileInfo{}
	hiddenLinks := []FileInfo{}

	entries, err := os.ReadDir(".")
	if err != nil {
		return dirs, hiddenDirs, files, hiddenFiles, links, hiddenLinks
	}

	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			continue
		}

		sys, ok := info.Sys().(*syscall.Stat_t)
		if !ok {
			continue
		}

		name := entry.Name()
		isHidden := strings.HasPrefix(name, ".")
		perms := info.Mode().String()
		linksCount := int64(sys.Nlink)
		owner := fmt.Sprintf("%d", sys.Uid)
		group := fmt.Sprintf("%d", sys.Gid)
		modTime := info.ModTime().Format("2006-01-02 15:04:05")

		// If this entry is a symlink, handle separately
		if info.Mode()&os.ModeSymlink != 0 {
			target, err := os.Readlink(name)
			displayName := name
			if err == nil && target != "" {
				displayName = fmt.Sprintf("%s → %s", name, target)
			}

			// Try to stat the target to get real size
			sizeStr := "???"
			if err == nil {
				// If target is relative, os.Stat resolves relative to cwd.
				if st, err := os.Stat(target); err == nil {
					sizeStr = humanReadableSize(st.Size())
				}
			}

			fi := FileInfo{
				Name:  displayName,
				Perms: perms,
				Links: linksCount,
				Owner: owner,
				Group: group,
				Size:  sizeStr,
				Date:  modTime,
			}

			if isHidden {
				hiddenLinks = append(hiddenLinks, fi)
			} else {
				links = append(links, fi)
			}
			continue
		}

		// Normal file or directory
		sizeStr := humanReadableSize(info.Size())
		fi := FileInfo{
			Name:  name,
			Perms: perms,
			Links: linksCount,
			Owner: owner,
			Group: group,
			Size:  sizeStr,
			Date:  modTime,
		}

		if entry.IsDir() {
			if isHidden {
				hiddenDirs = append(hiddenDirs, fi)
			} else {
				dirs = append(dirs, fi)
			}
		} else {
			if isHidden {
				hiddenFiles = append(hiddenFiles, fi)
			} else {
				files = append(files, fi)
			}
		}
	}

	return dirs, hiddenDirs, files, hiddenFiles, links, hiddenLinks
}

// cellWidth returns column cell width including the two interior spaces.
func cellWidth(w int) int { return w + 2 }

// calculateMaxWidths computes maximal widths across all groups and clamps NAME.
func calculateMaxWidths(allGroups [][]FileInfo) ColumnWidths {
	w := ColumnWidths{
		Perms: 5,
		Links: 3,
		Owner: 5,
		Group: 5,
		Size:  4,
		Date:  19,
		Name:  4,
	}

	for _, group := range allGroups {
		for _, f := range group {
			if len(f.Perms) > w.Perms {
				w.Perms = len(f.Perms)
			}
			ln := len(fmt.Sprintf("%d", f.Links))
			if ln > w.Links {
				w.Links = ln
			}
			if len(f.Owner) > w.Owner {
				w.Owner = len(f.Owner)
			}
			if len(f.Group) > w.Group {
				w.Group = len(f.Group)
			}
			if len(f.Size) > w.Size {
				w.Size = len(f.Size)
			}
			if len(f.Date) > w.Date {
				w.Date = len(f.Date)
			}
			if len(f.Name) > w.Name {
				w.Name = len(f.Name)
			}
		}
	}

	term := getTerminalWidth()

	cols := 7
	sumCells := cellWidth(w.Perms) +
		cellWidth(w.Links) +
		cellWidth(w.Owner) +
		cellWidth(w.Group) +
		cellWidth(w.Size) +
		cellWidth(w.Date) +
		cellWidth(w.Name)

	availableForName := term - (sumCells - cellWidth(w.Name) + (cols - 1))

	if availableForName < 10 {
		w.Name = 10
	} else if w.Name > availableForName {
		w.Name = availableForName
	} else if w.Name > 50 {
		w.Name = 50
	}

	return w
}

// printColumnsTop prints the top border of the multi-column area (╭─┬─╮).
func printColumnsTop(w ColumnWidths) {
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

// printColumnsMid prints the separator between header and rows (├─┼─┤).
func printColumnsMid(w ColumnWidths) {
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

// printColumnsBottom prints the bottom border of the multi-column area (╰─┴─╯).
func printColumnsBottom(w ColumnWidths) {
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

// printTable prints a table with a single-cell title (no 'fangs') and then a
// multi-column section for headers and rows.
func printTable(title string, files []FileInfo, w ColumnWidths) {
	if len(files) == 0 {
		return
	}

	// sort by name case-insensitive
	sort.Slice(files, func(i, j int) bool {
		return strings.ToLower(files[i].Name) < strings.ToLower(files[j].Name)
	})

	// compute inner width that equals the whole multi-column area
	cols := 7
	sumCells := cellWidth(w.Perms) +
		cellWidth(w.Links) +
		cellWidth(w.Owner) +
		cellWidth(w.Group) +
		cellWidth(w.Size) +
		cellWidth(w.Date) +
		cellWidth(w.Name)
	inner := sumCells + (cols - 1)

	// --- single-cell top border (for title)
	fmt.Print("╭")
	fmt.Print(strings.Repeat("─", inner))
	fmt.Println("╮")

	// --- title row (single cell, left-aligned)
	if len(title) > inner {
		title = title[:inner]
	}
	fmt.Printf("│ %-*s │\n", inner, title)

	// --- single-cell separator under title
	fmt.Print("├")
	fmt.Print(strings.Repeat("─", inner))
	fmt.Println("┤")

	// --- now print the multi-column top border and header + rows
	printColumnsTop(w)

	// headers
	fmt.Printf("│ %-*s │ %*s │ %-*s │ %-*s │ %*s │ %-*s │ %-*s │\n",
		w.Perms, "PERMS",
		w.Links, "LNK",
		w.Owner, "OWNER",
		w.Group, "GROUP",
		w.Size, "SIZE",
		w.Date, "DATE",
		w.Name, "NAME",
	)

	// header-row separator
	printColumnsMid(w)

	// data rows
	for _, f := range files {
		name := f.Name
		if len(name) > w.Name {
			name = name[:w.Name-1] + "…"
		}
		fmt.Printf("│ %-*s │ %*d │ %-*s │ %-*s │ %*s │ %-*s │ %-*s │\n",
			w.Perms, f.Perms,
			w.Links, f.Links,
			w.Owner, f.Owner,
			w.Group, f.Group,
			w.Size, f.Size,
			w.Date, f.Date,
			w.Name, name,
		)
	}

	// bottom border for columns
	printColumnsBottom(w)
	fmt.Println()
}

func main() {
	dirs, hiddenDirs, files, hiddenFiles, links, hiddenLinks := collectAllFiles()

	// For width calculation include all groups so columns are consistent
	allGroups := [][]FileInfo{dirs, hiddenDirs, files, hiddenFiles, links, hiddenLinks}

	w := calculateMaxWidths(allGroups)

	if len(dirs) > 0 {
		printTable("Directories", dirs, w)
	}
	if len(hiddenDirs) > 0 {
		printTable("Hidden Directories", hiddenDirs, w)
	}
	if len(files) > 0 {
		printTable("Files", files, w)
	}
	if len(hiddenFiles) > 0 {
		printTable("Hidden Files", hiddenFiles, w)
	}
	if len(links) > 0 {
		printTable("Symlinks", links, w)
	}
	if len(hiddenLinks) > 0 {
		printTable("Hidden Symlinks", hiddenLinks, w)
	}

	total := len(dirs) + len(hiddenDirs) + len(files) + len(hiddenFiles) + len(links) + len(hiddenLinks)
	if total == 0 {
		fmt.Println("No files or directories found.")
	}
}

