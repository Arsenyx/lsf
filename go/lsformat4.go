package main

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"syscall"

	"golang.org/x/sys/unix"
)

const ansiReset = "\x1b[0m"

type FileInfo struct {
	Name  string
	Perms string
	Links int64
	Owner string
	Group string
	Size  string
	Date  string
	Type  string // "di","ln","ex","fi" - used for LS_COLORS lookup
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

// parseLSColors parses $LS_COLORS into a map like {"di":"\x1b[01;34m", ...}
// If env is empty or a token is missing, that key will be absent.
func parseLSColors() map[string]string {
	out := map[string]string{}
	raw := os.Getenv("LS_COLORS")
	if raw == "" {
		return out
	}
	parts := strings.Split(raw, ":")
	for _, p := range parts {
		if p == "" {
			continue
		}
		kv := strings.SplitN(p, "=", 2)
		if len(kv) != 2 {
			continue
		}
		k := kv[0]
		v := kv[1]
		if v == "" {
			continue
		}
		out[k] = "\x1b[" + v + "m"
	}
	return out
}

var lsColors = parseLSColors()

// getColorForType returns ANSI prefix for given file type according to LS_COLORS
// type keys: "di" (directory), "ln" (link), "ex" (executable), "fi" (regular file)
func getColorForType(t string) string {
	// prefer exact type token
	if c, ok := lsColors[t]; ok {
		return c
	}
	// fallback rules
	switch t {
	case "di":
		if c, ok := lsColors["di"]; ok {
			return c
		}
	case "ln":
		if c, ok := lsColors["ln"]; ok {
			return c
		}
	case "ex":
		if c, ok := lsColors["ex"]; ok {
			return c
		}
	}
	// final fallback: "fi" if present
	if c, ok := lsColors["fi"]; ok {
		return c
	}
	return ""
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

		// symlink handling
		if info.Mode()&os.ModeSymlink != 0 {
			target, err := os.Readlink(name)
			displayName := name
			if err == nil && target != "" {
				displayName = fmt.Sprintf("%s → %s", name, target)
			}
			// try to stat target to get real size
			sizeStr := "???"
			if err == nil {
				if st, err := os.Stat(target); err == nil {
					sizeStr = humanReadableSize(st.Size())
				}
			}
			t := "ln"
			// if link points to executable maybe mark ex? keep ln as primary
			fi := FileInfo{
				Name:  displayName,
				Perms: perms,
				Links: linksCount,
				Owner: owner,
				Group: group,
				Size:  sizeStr,
				Date:  modTime,
				Type:  t,
			}
			if isHidden {
				hiddenLinks = append(hiddenLinks, fi)
			} else {
				links = append(links, fi)
			}
			continue
		}

		// normal file or directory
		sizeStr := humanReadableSize(info.Size())
		t := "fi"
		if entry.IsDir() {
			t = "di"
		} else if info.Mode()&0111 != 0 {
			// any execute bit set --> executable
			t = "ex"
		}

		fi := FileInfo{
			Name:  name,
			Perms: perms,
			Links: linksCount,
			Owner: owner,
			Group: group,
			Size:  sizeStr,
			Date:  modTime,
			Type:  t,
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

// printColumnsBottom prints the multi-column bottom border (╰─┴─╯).
// We'll NOT use this as the outer bottom; instead we'll draw the single outer bottom.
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

// printTable prints a table with a single outer frame (so title is not detached)
// and then prints column headers and rows. PERMS are colorized per LS_COLORS.
func printTable(title string, files []FileInfo, w ColumnWidths) {
	if len(files) == 0 {
		return
	}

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

	// --- outer top border (single)
	fmt.Print("╭")
	fmt.Print(strings.Repeat("─", inner))
	fmt.Println("╮")

	// --- title row inside same outer border (left-aligned)
	if len(title) > inner {
		title = title[:inner]
	}
	fmt.Printf("│ %-*s │\n", inner, title)

	// --- a SINGLE full-width separator under title (no 'klyki')
	fmt.Print("├")
	fmt.Print(strings.Repeat("─", inner))
	fmt.Println("┤")

	// --- Now print column header row (using vertical separators)
	fmt.Printf("│ %-*s │ %*s │ %-*s │ %-*s │ %*s │ %-*s │ %-*s │\n",
		w.Perms, "PERMS",
		w.Links, "LNK",
		w.Owner, "OWNER",
		w.Group, "GROUP",
		w.Size, "SIZE",
		w.Date, "DATE",
		w.Name, "NAME",
	)

	// --- separator under header that uses column joints
	printColumnsMid(w)

	// --- data rows
	for _, f := range files {
		// Build line manually to avoid ANSI length-breaking column alignment.
		var b strings.Builder
		// PERMS with color (but alignment based on uncolored length)
		color := getColorForType(f.Type)
		perms := f.Perms
		// left cell: "│ " + perms + padding + " │ "
		b.WriteString("│ ")
		// write colored perms
		if color != "" {
			b.WriteString(color)
		}
		b.WriteString(perms)
		if color != "" {
			b.WriteString(ansiReset)
		}
		// pad to width w.Perms
		if pad := w.Perms - len(perms); pad > 0 {
			b.WriteString(strings.Repeat(" ", pad))
		}
		b.WriteString(" │ ")

		// LINKS (right aligned)
		b.WriteString(fmt.Sprintf("%*d", w.Links, f.Links))
		b.WriteString(" │ ")

		// OWNER (left)
		b.WriteString(fmt.Sprintf("%-*s", w.Owner, f.Owner))
		b.WriteString(" │ ")

		// GROUP (left)
		b.WriteString(fmt.Sprintf("%-*s", w.Group, f.Group))
		b.WriteString(" │ ")

		// SIZE (right)
		b.WriteString(fmt.Sprintf("%*s", w.Size, f.Size))
		b.WriteString(" │ ")

		// DATE (left)
		b.WriteString(fmt.Sprintf("%-*s", w.Date, f.Date))
		b.WriteString(" │ ")

		// NAME (left, truncated if needed)
		name := f.Name
		if len(name) > w.Name {
			name = name[:w.Name-1] + "…"
		}
		b.WriteString(fmt.Sprintf("%-*s", w.Name, name))
		b.WriteString(" │")

		// print built line
		fmt.Println(b.String())
	}

	// --- outer bottom border (single)
	fmt.Print("╰")
	fmt.Print(strings.Repeat("─", inner))
	fmt.Println("╯")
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

