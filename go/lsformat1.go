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

// Human readable size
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

// Detect terminal width
func getTerminalWidth() int {
	ws, err := unix.IoctlGetWinsize(int(os.Stdout.Fd()), unix.TIOCGWINSZ)
	if err != nil || ws.Col == 0 {
		return 80
	}
	return int(ws.Col)
}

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

		// SYMLINK HANDLING
		if info.Mode()&os.ModeSymlink != 0 {
			linkTarget, err := os.Readlink(name)

			size := "???"
			if err == nil {
				st, err := os.Stat(linkTarget)
				if err == nil {
					size = humanReadableSize(st.Size())
				}
			}

			fi := FileInfo{name, perms, linksCount, owner, group, size, modTime}

			if isHidden {
				hiddenLinks = append(hiddenLinks, fi)
			} else {
				links = append(links, fi)
			}

			continue
		}

		// NON-SYMLINK FILES & DIRECTORIES
		size := humanReadableSize(info.Size())
		fi := FileInfo{name, perms, linksCount, owner, group, size, modTime}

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

func cellWidth(w int) int { return w + 2 }

// Calculate column widths
func calculateMaxWidths(groups [][]FileInfo) ColumnWidths {

	w := ColumnWidths{5, 3, 5, 5, 4, 19, 4}

	for _, g := range groups {
		for _, f := range g {
			if len(f.Perms) > w.Perms {
				w.Perms = len(f.Perms)
			}
			l := len(fmt.Sprintf("%d", f.Links))
			if l > w.Links {
				w.Links = l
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

	sumCells :=
		cellWidth(w.Perms) +
			cellWidth(w.Links) +
			cellWidth(w.Owner) +
			cellWidth(w.Group) +
			cellWidth(w.Size) +
			cellWidth(w.Date) +
			cellWidth(w.Name)

	available :=
		term - (sumCells - cellWidth(w.Name) + (cols - 1))

	if available < 10 {
		w.Name = 10
	} else if w.Name > available {
		w.Name = available
	} else if w.Name > 50 {
		w.Name = 50
	}

	return w
}

// Borders
func printTop(w ColumnWidths) {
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

func printMid(w ColumnWidths) {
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

func printBottom(w ColumnWidths) {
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

func printTable(title string, files []FileInfo, w ColumnWidths) {
	if len(files) == 0 {
		return
	}

	sort.Slice(files, func(i, j int) bool {
		return strings.ToLower(files[i].Name) < strings.ToLower(files[j].Name)
	})

	printTop(w)

	cols := 7
	sumCells :=
		cellWidth(w.Perms) +
			cellWidth(w.Links) +
			cellWidth(w.Owner) +
			cellWidth(w.Group) +
			cellWidth(w.Size) +
			cellWidth(w.Date) +
			cellWidth(w.Name)

	inner := sumCells + (cols - 1)

	lp := (inner - len(title)) / 2
	rp := inner - len(title) - lp

	fmt.Printf("│%s%s%s│\n", strings.Repeat(" ", lp), title, strings.Repeat(" ", rp))

	printMid(w)

	fmt.Printf(
		"│ %-*s │ %*s │ %-*s │ %-*s │ %*s │ %-*s │ %-*s │\n",
		w.Perms, "PERMS",
		w.Links, "LNK",
		w.Owner, "OWNER",
		w.Group, "GROUP",
		w.Size, "SIZE",
		w.Date, "DATE",
		w.Name, "NAME",
	)

	printMid(w)

	for _, f := range files {
		n := f.Name
		if len(n) > w.Name {
			n = n[:w.Name-1] + "…"
		}

		fmt.Printf(
			"│ %-*s │ %*d │ %-*s │ %-*s │ %*s │ %-*s │ %-*s │\n",
			w.Perms, f.Perms,
			w.Links, f.Links,
			w.Owner, f.Owner,
			w.Group, f.Group,
			w.Size, f.Size,
			w.Date, f.Date,
			w.Name, n,
		)
	}

	printBottom(w)
	fmt.Println()
}

func main() {
	dirs, hiddenDirs, files, hiddenFiles, links, hiddenLinks :=
		collectAllFiles()

	groups := [][]FileInfo{
		dirs, hiddenDirs,
		files, hiddenFiles,
		links, hiddenLinks,
	}

	w := calculateMaxWidths(groups)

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

	if len(dirs)+len(hiddenDirs)+len(files)+len(hiddenFiles)+len(links)+len(hiddenLinks) == 0 {
		fmt.Println("No files or directories found.")
	}
}

