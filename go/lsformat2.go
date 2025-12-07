package main

import (
	"fmt"
	"os"
	"sort"
	"strings"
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
	Perms  int
	Links  int
	Owner  int
	Group  int
	Size   int
	Date   int
	Name   int
}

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
		
		sys, ok := info.Sys().(*syscall.Stat_t)
		if !ok {
			continue
		}
		
		// Получаем данные файла
		perms := info.Mode().String()
		links := sys.Nlink
		
		// Получаем владельца и группу (упрощённо)
		owner := fmt.Sprintf("%d", sys.Uid)
		group := fmt.Sprintf("%d", sys.Gid)
		
		size := humanReadableSize(info.Size())
		
		// Дата изменения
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
	
	// Находим максимальные значения во всех группах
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
	
	// Ограничиваем ширину NAME
	termWidth := 80 // Можно получить реальную ширину терминала
	requiredWithoutName := widths.Perms + widths.Links + widths.Owner + 
		widths.Group + widths.Size + widths.Date + 7*3 + 4*2
	
	availableForName := termWidth - requiredWithoutName
	
	if availableForName < 10 {
		widths.Name = 10
	} else if widths.Name > availableForName {
		widths.Name = availableForName
	} else if widths.Name > 50 {
		widths.Name = 50
	}
	
	return widths
}

func printTable(title string, files []FileInfo, widths ColumnWidths) {
	if len(files) == 0 {
		return
	}
	
	// Сортируем по имени
	sort.Slice(files, func(i, j int) bool {
		return strings.ToLower(files[i].Name) < strings.ToLower(files[j].Name)
	})
	
	// Верхняя граница
	fmt.Print("╭")
	fmt.Print(strings.Repeat("─", widths.Perms))
	fmt.Print("┬")
	fmt.Print(strings.Repeat("─", widths.Links))
	fmt.Print("┬")
	fmt.Print(strings.Repeat("─", widths.Owner))
	fmt.Print("┬")
	fmt.Print(strings.Repeat("─", widths.Group))
	fmt.Print("┬")
	fmt.Print(strings.Repeat("─", widths.Size))
	fmt.Print("┬")
	fmt.Print(strings.Repeat("─", widths.Date))
	fmt.Print("┬")
	fmt.Print(strings.Repeat("─", widths.Name))
	fmt.Println("╮")
	
	// Заголовок таблицы
	totalWidth := widths.Perms + widths.Links + widths.Owner + widths.Group + 
		widths.Size + widths.Date + widths.Name + 7*3 + 4*2
	
	titlePadding := (totalWidth - len(title) - 2) / 2
	rightPadding := totalWidth - len(title) - 2 - titlePadding
	
	fmt.Printf("│%*s%s%*s│\n", 
		titlePadding, " ", 
		title, 
		rightPadding, " ")
	
	// Разделитель
	fmt.Print("├")
	fmt.Print(strings.Repeat("─", widths.Perms))
	fmt.Print("┼")
	fmt.Print(strings.Repeat("─", widths.Links))
	fmt.Print("┼")
	fmt.Print(strings.Repeat("─", widths.Owner))
	fmt.Print("┼")
	fmt.Print(strings.Repeat("─", widths.Group))
	fmt.Print("┼")
	fmt.Print(strings.Repeat("─", widths.Size))
	fmt.Print("┼")
	fmt.Print(strings.Repeat("─", widths.Date))
	fmt.Print("┼")
	fmt.Print(strings.Repeat("─", widths.Name))
	fmt.Println("┤")
	
	// Заголовки колонок
	fmt.Printf("│ %-*s │ %*s │ %-*s │ %-*s │ %*s │ %-*s │ %-*s │\n",
		widths.Perms, "PERMS",
		widths.Links, "LNK",
		widths.Owner, "OWNER",
		widths.Group, "GROUP",
		widths.Size, "SIZE",
		widths.Date, "DATE",
		widths.Name, "NAME")
	
	// Разделитель
	fmt.Print("├")
	fmt.Print(strings.Repeat("─", widths.Perms))
	fmt.Print("┼")
	fmt.Print(strings.Repeat("─", widths.Links))
	fmt.Print("┼")
	fmt.Print(strings.Repeat("─", widths.Owner))
	fmt.Print("┼")
	fmt.Print(strings.Repeat("─", widths.Group))
	fmt.Print("┼")
	fmt.Print(strings.Repeat("─", widths.Size))
	fmt.Print("┼")
	fmt.Print(strings.Repeat("─", widths.Date))
	fmt.Print("┼")
	fmt.Print(strings.Repeat("─", widths.Name))
	fmt.Println("┤")
	
	// Данные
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
	
	// Нижняя граница
	fmt.Print("╰")
	fmt.Print(strings.Repeat("─", widths.Perms))
	fmt.Print("┴")
	fmt.Print(strings.Repeat("─", widths.Links))
	fmt.Print("┴")
	fmt.Print(strings.Repeat("─", widths.Owner))
	fmt.Print("┴")
	fmt.Print(strings.Repeat("─", widths.Group))
	fmt.Print("┴")
	fmt.Print(strings.Repeat("─", widths.Size))
	fmt.Print("┴")
	fmt.Print(strings.Repeat("─", widths.Date))
	fmt.Print("┴")
	fmt.Print(strings.Repeat("─", widths.Name))
	fmt.Println("╯")
	fmt.Println()
}

func main() {
	// Собираем все данные
	dirs, hiddenDirs, files, hiddenFiles := collectAllFiles()
	
	// Группируем все данные для расчёта ширины
	allGroups := [][]FileInfo{dirs, hiddenDirs, files, hiddenFiles}
	
	// Вычисляем ширины ОДИН РАЗ
	widths := calculateMaxWidths(allGroups)
	
	// Выводим все таблицы с одинаковыми ширинами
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

