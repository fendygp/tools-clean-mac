package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

func main() {
	dryRun := flag.Bool("dry-run", false, "Preview what will be deleted without actually deleting")
	verbose := flag.Bool("verbose", false, "Show detailed output")
	version := flag.Bool("version", false, "Show version")
	start := flag.Bool("start", false, "Launch interactive menu")
	sizeThreshold := flag.String("size", "100M", "Minimum file size for large file search (e.g., 100M, 1G)")
	searchDir := flag.String("dir", "", "Directory to search for large files (default: home directory)")

	flag.Parse()

	if *version {
		fmt.Println("clean-mac v1.0.0")
		os.Exit(0)
	}

	if *start {
		runInteractiveMenu(*dryRun, *verbose, *sizeThreshold, *searchDir)
		os.Exit(0)
	}

	if flag.NArg() == 0 {
		printUsage()
		os.Exit(0)
	}

	command := flag.Arg(0)
	cleaner := NewCleaner(*dryRun, *verbose)

	switch command {
	case "cache":
		if err := cleaner.CleanCache(); err != nil {
			log.Fatalf("Error cleaning cache: %v", err)
		}
	case "temp":
		if err := cleaner.CleanTemp(); err != nil {
			log.Fatalf("Error cleaning temp files: %v", err)
		}
	case "logs":
		if err := logsInteractive(cleaner, *dryRun); err != nil {
			log.Fatalf("Error cleaning logs: %v", err)
		}
	case "trash":
		if err := cleaner.EmptyTrash(); err != nil {
			log.Fatalf("Error emptying trash: %v", err)
		}
	case "xcode":
		if err := cleaner.CleanXcode(); err != nil {
			log.Fatalf("Error cleaning Xcode data: %v", err)
		}
	case "browser":
		if err := cleaner.CleanBrowser(); err != nil {
			log.Fatalf("Error cleaning browser data: %v", err)
		}
	case "disk":
		if err := diskInteractive(cleaner, *dryRun); err != nil {
			log.Fatalf("Error checking disk usage: %v", err)
		}
	case "wa-media":
		if err := waMediaInteractive(*dryRun); err != nil {
			log.Fatalf("Error cleaning WhatsApp media: %v", err)
		}
	case "large":
		if err := findAndDeleteLargeFiles(cleaner, *sizeThreshold, *searchDir, *dryRun); err != nil {
			log.Fatalf("Error finding large files: %v", err)
		}
	case "sysdata":
		if err := analyzeSystemData(cleaner); err != nil {
			log.Fatalf("Error analyzing system data: %v", err)
		}
	case "all":
		fmt.Println("🧹 Starting full Mac cleanup...")
		cleaners := []func() error{
			cleaner.CleanCache,
			cleaner.CleanTemp,
			cleaner.CleanLogs,
			cleaner.CleanXcode,
			cleaner.CleanBrowser,
			cleaner.EmptyTrash,
		}
		for _, c := range cleaners {
			if err := c(); err != nil {
				log.Printf("Warning: %v", err)
			}
		}
		fmt.Println("✅ Cleanup complete!")
	case "help":
		printUsage()
	default:
		fmt.Printf("Unknown command: %s\n", command)
		printUsage()
		os.Exit(1)
	}
}

func runInteractiveMenu(dryRun, verbose bool, sizeThreshold, searchDir string) {
	cleaner := NewCleaner(dryRun, verbose)
	reader := bufio.NewReader(os.Stdin)

	type menuItem struct {
		key   string
		label string
		desc  string
	}

	menu := []menuItem{
		{"1", "disk", "Cek sisa disk & top folder terbesar"},
		{"2", "cache", "Bersihkan application cache"},
		{"3", "temp", "Bersihkan temporary files"},
		{"4", "logs", "Lihat & hapus log files"},
		{"5", "trash", "Kosongkan Trash"},
		{"6", "xcode", "Bersihkan Xcode derived data"},
		{"7", "browser", "Bersihkan cache browser & apps"},
		{"8", "wa-media", "Lihat & hapus media WhatsApp"},
		{"9", "large", "Cari & hapus file besar (>" + sizeThreshold + ")"},
		{"10", "sysdata", "Analisis system data & large data"},
		{"11", "all", "Jalankan semua cleaning tasks"},
	}

	for {
		fmt.Println()
		fmt.Println("╔══════════════════════════════════════════╗")
		fmt.Println("║          🍎 clean-mac v1.0.0             ║")
		fmt.Println("╚══════════════════════════════════════════╝")
		if dryRun {
			fmt.Println("  [DRY RUN MODE]")
		}
		fmt.Println()

		for _, m := range menu {
			fmt.Printf("  [%2s] %-10s — %s\n", m.key, m.label, m.desc)
		}
		fmt.Println("  [ q] Keluar")
		fmt.Println()
		fmt.Print("Pilih menu: ")

		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		if input == "q" {
			fmt.Println("Bye!")
			return
		}

		fmt.Println()

		var err error
		switch input {
		case "1":
			err = diskInteractive(cleaner, dryRun)
		case "2":
			err = cleaner.CleanCache()
		case "3":
			err = cleaner.CleanTemp()
		case "4":
			err = logsInteractive(cleaner, dryRun)
		case "5":
			err = cleaner.EmptyTrash()
		case "6":
			err = cleaner.CleanXcode()
		case "7":
			err = cleaner.CleanBrowser()
		case "8":
			err = waMediaInteractive(dryRun)
		case "9":
			err = findAndDeleteLargeFiles(cleaner, sizeThreshold, searchDir, dryRun)
		case "10":
			err = analyzeSystemData(cleaner)
		case "11":
			fmt.Println("🧹 Starting full Mac cleanup...")
			for _, fn := range []func() error{
				cleaner.CleanCache,
				cleaner.CleanTemp,
				cleaner.CleanLogs,
				cleaner.CleanXcode,
				cleaner.CleanBrowser,
				cleaner.EmptyTrash,
			} {
				if e := fn(); e != nil {
					fmt.Printf("Warning: %v\n", e)
				}
			}
			fmt.Println("✅ Cleanup complete!")
		default:
			fmt.Println("Pilihan tidak valid.")
		}

		if err != nil {
			fmt.Printf("Error: %v\n", err)
		}

		fmt.Print("\nTekan Enter untuk kembali ke menu...")
		reader.ReadString('\n')
	}
}

func printUsage() {
	fmt.Println(`clean-mac - A command-line tool to clean your Mac

Usage:
  clean-mac [flags] <command>

Commands:
  cache       Clean application caches (~/Library/Caches)
  temp        Clean temporary files (/tmp, /var/tmp)
  logs        Clean application logs
  trash       Empty trash/recycle bin
  xcode       Clean Xcode derived data
  browser     Clean browser cache and history
  disk        Show disk usage and top folders by size
  large       Find and delete large files interactively
  sysdata     Analyze and cleanup system data (with large data detection)
  wa-media    Browse and delete WhatsApp downloaded media files
  all         Run all cleaning tasks
  help        Show this help message

Flags:
  -start      Launch interactive menu (semua perintah dalam satu tampilan)
  -dry-run    Preview what will be deleted without actually deleting
  -verbose    Show detailed output
  -version    Show version information
  -size       Minimum file size for large file search (default: 100M)
  -dir        Directory to search for large files (default: home directory)

Examples:
  clean-mac cache                    # Clean application caches
  clean-mac -dry-run all             # Preview all cleanup tasks
  clean-mac -verbose logs            # Clean logs with detailed output
  clean-mac disk                     # Check disk free space and top folders
  clean-mac large                    # Find files larger than 100MB
  clean-mac -size 500M large         # Find files larger than 500MB
  clean-mac sysdata                  # Analyze system data + large data usage
`)
}

func waMediaInteractive(dryRun bool) error {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	waDownloads := filepath.Join(homeDir, "Library/Containers/net.whatsapp.WhatsApp/Data/Downloads")
	waWallpaper := filepath.Join(homeDir, "Library/Containers/net.whatsapp.WhatsApp/Data/Pictures/wallpaper")

	if _, err := os.Stat(waDownloads); os.IsNotExist(err) {
		fmt.Println("WhatsApp tidak terinstall atau belum ada media yang di-download.")
		return nil
	}

	fmt.Println("📱 WhatsApp Media Scanner")
	fmt.Println()

	// Scan downloaded files
	items, err := os.ReadDir(waDownloads)
	if err != nil {
		return err
	}

	type MediaFile struct {
		Name    string
		Path    string
		Size    int64
		SizeStr string
		IsDir   bool
	}

	var files []MediaFile
	totalSize := int64(0)

	for _, item := range items {
		fullPath := filepath.Join(waDownloads, item.Name())
		var size int64
		if item.IsDir() {
			size, _ = dirSize(fullPath)
		} else {
			info, _ := item.Info()
			if info != nil {
				size = info.Size()
			}
		}
		files = append(files, MediaFile{
			Name:    item.Name(),
			Path:    fullPath,
			Size:    size,
			SizeStr: formatSize(size),
			IsDir:   item.IsDir(),
		})
		totalSize += size
	}

	// Sort by size desc
	sort.Slice(files, func(i, j int) bool {
		return files[i].Size > files[j].Size
	})

	// Wallpaper size
	wallpaperSize, _ := dirSize(waWallpaper)

	fmt.Printf("📂 Downloaded files dari WhatsApp (%s total):\n\n", formatSize(totalSize))
	for i, f := range files {
		flag := ""
		if f.IsDir {
			flag = "/"
		}
		fmt.Printf("  [%2d] %-50s %s\n", i+1, f.Name+flag, f.SizeStr)
	}

	if wallpaperSize > 0 {
		fmt.Printf("\n  [W]  Wallpaper chat                                    %s\n", formatSize(wallpaperSize))
	}

	fmt.Printf("\n⚠️  Perhatian: file di atas adalah yang sudah kamu download dari WA.\n")
	fmt.Printf("   Pastikan sudah di-backup sebelum dihapus!\n")

	reader := bufio.NewReader(os.Stdin)
	fmt.Print("\nOptions:\n")
	fmt.Print("  a           - Hapus semua downloaded files\n")
	fmt.Print("  s <numbers> - Pilih file yang dihapus (e.g., s 1,3,5)\n")
	if wallpaperSize > 0 {
		fmt.Print("  w           - Hapus wallpaper chat\n")
	}
	fmt.Print("  q           - Keluar\n")
	fmt.Print("\nChoose option: ")

	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)

	deleteFiles := func(targets []MediaFile) {
		freed := int64(0)
		for _, f := range targets {
			if err := os.RemoveAll(f.Path); err != nil {
				fmt.Printf("  ✗ Error: %s: %v\n", f.Name, err)
			} else {
				freed += f.Size
				fmt.Printf("  ✓ Deleted: %s (%s)\n", f.Name, f.SizeStr)
			}
		}
		fmt.Printf("\n✅ Done — freed %s\n", formatSize(freed))
	}

	switch {
	case input == "q":
		fmt.Println("Cancelled.")

	case input == "a":
		fmt.Printf("\nWill delete %d files (%s).\n", len(files), formatSize(totalSize))
		if dryRun {
			fmt.Println("[DRY RUN] No files deleted.")
			return nil
		}
		if confirmDeletion("Hapus semua downloaded files WhatsApp?", reader) {
			deleteFiles(files)
		} else {
			fmt.Println("Cancelled.")
		}

	case input == "w":
		fmt.Printf("\nWill delete wallpaper (%s).\n", formatSize(wallpaperSize))
		if dryRun {
			fmt.Println("[DRY RUN] No files deleted.")
			return nil
		}
		if confirmDeletion("Hapus wallpaper chat?", reader) {
			if err := os.RemoveAll(waWallpaper); err != nil {
				fmt.Printf("  ✗ Error: %v\n", err)
			} else {
				fmt.Printf("  ✓ Deleted wallpaper (%s)\n", formatSize(wallpaperSize))
			}
		}

	case strings.HasPrefix(input, "s "):
		selection := strings.TrimPrefix(input, "s ")
		indices := parseSelection(strings.TrimSpace(selection), len(files))
		if len(indices) == 0 {
			fmt.Println("No valid selections.")
			return nil
		}
		var selected []MediaFile
		selSize := int64(0)
		fmt.Printf("\nSelected %d file(s):\n", len(indices))
		for _, idx := range indices {
			fmt.Printf("  - %s (%s)\n", files[idx].Name, files[idx].SizeStr)
			selSize += files[idx].Size
			selected = append(selected, files[idx])
		}
		fmt.Printf("Total: %s\n\n", formatSize(selSize))
		if dryRun {
			fmt.Println("[DRY RUN] No files deleted.")
			return nil
		}
		if confirmDeletion("Hapus file terpilih?", reader) {
			deleteFiles(selected)
		} else {
			fmt.Println("Cancelled.")
		}

	default:
		fmt.Println("Invalid option.")
	}

	return nil
}

func logsInteractive(cleaner *Cleaner, dryRun bool) error {
	fmt.Println("📋 Scanning log files...")
	fmt.Println()

	entries, err := cleaner.ScanLogs()
	if err != nil {
		return err
	}

	if len(entries) == 0 {
		fmt.Println("✓ No log files found.")
		return nil
	}

	totalSize := int64(0)
	fmt.Printf("Found %d log entries:\n\n", len(entries))
	for i, e := range entries {
		fmt.Printf("  [%2d] %-60s %s\n", i+1, e.Name, e.SizeStr)
		totalSize += e.Size
	}
	fmt.Printf("\nTotal: %s\n", formatSize(totalSize))

	reader := bufio.NewReader(os.Stdin)
	fmt.Print("\nOptions:\n")
	fmt.Print("  a           - Delete all logs\n")
	fmt.Print("  s <numbers> - Select entries to delete (e.g., s 1,3,5)\n")
	fmt.Print("  q           - Quit without deleting\n")
	fmt.Print("\nChoose option: ")

	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)

	switch {
	case input == "q":
		fmt.Println("Cancelled.")

	case input == "a":
		fmt.Printf("\nWill delete all %d log entries (%s).\n", len(entries), formatSize(totalSize))
		if dryRun {
			fmt.Println("[DRY RUN] No files deleted.")
			return nil
		}
		if confirmDeletion("Delete all logs?", reader) {
			freed := int64(0)
			for _, e := range entries {
				if err := cleaner.deleteLogEntry(e); err != nil {
					fmt.Printf("  ✗ Error deleting %s: %v\n", e.Name, err)
				} else {
					freed += e.Size
					fmt.Printf("  ✓ Deleted: %s\n", e.Name)
				}
			}
			fmt.Printf("\n✅ Done — freed %s\n", formatSize(freed))
		} else {
			fmt.Println("Cancelled.")
		}

	case strings.HasPrefix(input, "s "):
		selection := strings.TrimPrefix(input, "s ")
		indices := parseSelection(strings.TrimSpace(selection), len(entries))
		if len(indices) == 0 {
			fmt.Println("No valid selections.")
			return nil
		}

		selectedSize := int64(0)
		fmt.Printf("\nSelected %d entries:\n", len(indices))
		for _, idx := range indices {
			fmt.Printf("  - %s (%s)\n", entries[idx].Name, entries[idx].SizeStr)
			selectedSize += entries[idx].Size
		}
		fmt.Printf("Total: %s\n\n", formatSize(selectedSize))

		if dryRun {
			fmt.Println("[DRY RUN] No files deleted.")
			return nil
		}
		if confirmDeletion("Delete selected logs?", reader) {
			freed := int64(0)
			for _, idx := range indices {
				e := entries[idx]
				if err := cleaner.deleteLogEntry(e); err != nil {
					fmt.Printf("  ✗ Error deleting %s: %v\n", e.Name, err)
				} else {
					freed += e.Size
					fmt.Printf("  ✓ Deleted: %s\n", e.Name)
				}
			}
			fmt.Printf("\n✅ Done — freed %s\n", formatSize(freed))
		} else {
			fmt.Println("Cancelled.")
		}

	default:
		fmt.Println("Invalid option.")
	}

	return nil
}

func diskInteractive(cleaner *Cleaner, dryRun bool) error {
	// Print disk info
	filesystem, total, used, avail, capacity, err := GetDiskInfo()
	if err != nil {
		return err
	}

	fmt.Println("💾 Disk Usage Info:")
	fmt.Println()
	fmt.Printf("  Filesystem : %s\n", filesystem)
	fmt.Printf("  Total Size : %s\n", total)
	fmt.Printf("  Used       : %s\n", used)
	fmt.Printf("  Available  : %s\n", avail)
	fmt.Printf("  Capacity   : %s\n", capacity)
	fmt.Println()

	reader := bufio.NewReader(os.Stdin)
	currentPath := ""

	for {
		var dirs []DiskDirEntry
		var label string

		if currentPath == "" {
			dirs, err = GetHomeDirs()
			homeDir, _ := os.UserHomeDir()
			label = fmt.Sprintf("📂 Top folders in home (%s)", homeDir)
		} else {
			dirs, err = GetSubDirs(currentPath)
			label = fmt.Sprintf("📂 Contents of %s", currentPath)
		}
		if err != nil {
			return err
		}

		fmt.Println(label + ":\n")

		limit := 20
		if len(dirs) < limit {
			limit = len(dirs)
		}
		for i, d := range dirs[:limit] {
			fmt.Printf("  [%2d] %-35s %s\n", i+1, d.Name, d.SizeStr)
		}
		fmt.Println()

		fmt.Println("Options:")
		if currentPath != "" {
			fmt.Println("  b           - Back to parent folder")
		}
		fmt.Println("  <number>    - Drill into folder to see detail")
		fmt.Println("  d <numbers> - Delete selected folders (e.g., d 1,3,5)")
		fmt.Println("  q           - Quit")
		fmt.Print("\nChoose option: ")

		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		if input == "q" {
			fmt.Println("Cancelled.")
			return nil
		}

		if input == "b" {
			if currentPath == "" {
				continue
			}
			currentPath = filepath.Dir(currentPath)
			homeDir, _ := os.UserHomeDir()
			if currentPath == homeDir || currentPath == filepath.Dir(homeDir) {
				currentPath = ""
			}
			fmt.Println()
			continue
		}

		// Delete: "d 1,3,5"
		if strings.HasPrefix(input, "d ") {
			selection := strings.TrimPrefix(input, "d ")
			indices := parseSelection(strings.TrimSpace(selection), limit)
			if len(indices) == 0 {
				fmt.Println("No valid selections.\n")
				continue
			}

			fmt.Printf("\nSelected %d folder(s) for deletion:\n", len(indices))
			totalSize := int64(0)
			for _, idx := range indices {
				fmt.Printf("  - %s (%s)\n", dirs[idx].Path, dirs[idx].SizeStr)
				totalSize += dirs[idx].Size
			}
			fmt.Printf("Total: %s\n\n", formatSize(totalSize))

			if dryRun {
				fmt.Println("[DRY RUN] These folders would be deleted.")
				fmt.Println()
				continue
			}

			if confirmDeletion("Delete selected folders?", reader) {
				for _, idx := range indices {
					if err := os.RemoveAll(dirs[idx].Path); err != nil {
						fmt.Printf("✗ Error deleting %s: %v\n", dirs[idx].Name, err)
					} else {
						fmt.Printf("✓ Deleted: %s\n", dirs[idx].Path)
					}
				}
				fmt.Println()
				// stay on same level to refresh
			} else {
				fmt.Println("Cancelled.\n")
			}
			continue
		}

		// Drill into folder
		if num, err := strconv.Atoi(input); err == nil && num >= 1 && num <= limit {
			selected := dirs[num-1]
			info, statErr := os.Stat(selected.Path)
			if statErr == nil && info.IsDir() {
				currentPath = selected.Path
				fmt.Println()
			} else {
				fmt.Printf("  %s is a file (%s), cannot drill into it.\n\n", selected.Name, selected.SizeStr)
			}
			continue
		}

		fmt.Println("Invalid option.\n")
	}
}

func analyzeSystemData(cleaner *Cleaner) error {
	// Show disk info first
	if err := cleaner.DiskUsage(); err != nil {
		fmt.Printf("Warning: could not get disk info: %v\n", err)
	}

	fmt.Println("📊 Analyzing System Data usage...")
	fmt.Println("(This may take a moment...)")
	fmt.Println()

	results, err := cleaner.AnalyzeSystemData()
	if err != nil {
		return err
	}

	if len(results) == 0 {
		fmt.Println("✓ No system data found to analyze")
		return nil
	}

	fmt.Printf("Found %d system data categories:\n\n", len(results))

	totalSize := int64(0)
	for i, info := range results {
		fmt.Printf("[%d] %s\n", i+1, info.Category)
		fmt.Printf("    Size: %s (%d files)\n", info.SizeStr, info.Count)
		fmt.Printf("    Path: %s\n\n", info.Path)
		totalSize += info.Size
	}

	fmt.Printf("Total System Data: %s\n\n", formatSize(totalSize))

	// Interactive menu
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Options:\n")
	fmt.Print("  a - Cleanup all\n")
	fmt.Print("  s - Select specific categories (e.g., 1,3,5)\n")
	fmt.Print("  q - Quit without cleaning\n")
	fmt.Print("\nChoose option: ")

	choice, _ := reader.ReadString('\n')
	choice = strings.TrimSpace(choice)

	switch choice {
	case "a":
		if confirmDeletion("Cleanup all system data categories?", reader) {
			for _, info := range results {
				if err := os.RemoveAll(info.Path); err != nil {
					fmt.Printf("✗ Error cleaning %s: %v\n", info.Category, err)
				} else {
					fmt.Printf("✓ Cleaned: %s\n", info.Category)
				}
			}
			fmt.Println("\n✅ System data cleanup complete!")
		}

	case "s":
		fmt.Print("Enter category numbers to cleanup (comma-separated, e.g., 1,3,5): ")
		selection, _ := reader.ReadString('\n')
		selection = strings.TrimSpace(selection)

		indices := parseSelection(selection, len(results))
		if len(indices) == 0 {
			fmt.Println("No valid selections")
			return nil
		}

		fmt.Printf("\nSelected %d categor(ies) for cleanup:\n", len(indices))
		selectedSize := int64(0)
		for _, idx := range indices {
			fmt.Printf("  - %s (%s)\n", results[idx].Category, results[idx].SizeStr)
			selectedSize += results[idx].Size
		}
		fmt.Printf("Total: %s\n\n", formatSize(selectedSize))

		if confirmDeletion("Cleanup selected categories?", reader) {
			for _, idx := range indices {
				info := results[idx]
				if err := os.RemoveAll(info.Path); err != nil {
					fmt.Printf("✗ Error cleaning %s: %v\n", info.Category, err)
				} else {
					fmt.Printf("✓ Cleaned: %s\n", info.Category)
				}
			}
			fmt.Println("\n✅ System data cleanup complete!")
		}

	case "q":
		fmt.Println("Cancelled.")

	default:
		fmt.Println("Invalid option. Please choose a, s, or q.")
	}

	return nil
}

func findAndDeleteLargeFiles(cleaner *Cleaner, sizeThreshold, searchDir string, dryRun bool) error {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	if searchDir == "" {
		searchDir = homeDir
	}

	fmt.Printf("🔍 Scanning %s for large files (threshold: %s)...\n", searchDir, sizeThreshold)
	if !strings.Contains(searchDir, homeDir) || strings.HasPrefix(searchDir, "/") {
		fmt.Println("   (This may take a moment, skipping system & build directories)")
	}

	files, err := cleaner.FindLargeFiles(searchDir, sizeThreshold)
	if err != nil {
		return err
	}

	if len(files) == 0 {
		fmt.Println("✓ No large files found!")
		return nil
	}

	fmt.Printf("\n📊 Found %d large file(s):\n\n", len(files))

	totalSize := int64(0)
	for i, file := range files {
		fmt.Printf("[%d] %s (%s)\n", i+1, file.Path, file.SizeStr)
		totalSize += file.Size
	}

	fmt.Printf("\nTotal size: %s\n", formatSize(totalSize))

	// Interactive menu
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("\nOptions:\n")
		fmt.Print("  a - Delete all\n")
		fmt.Print("  s - Select specific files (e.g., 1,3,5)\n")
		fmt.Print("  q - Quit without deleting\n")
		fmt.Print("\nChoose option: ")

		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)

		switch choice {
		case "a":
			if dryRun {
				fmt.Println("\n[DRY RUN] Would delete:")
				for _, file := range files {
					fmt.Printf("  - %s (%s)\n", file.Path, file.SizeStr)
				}
			} else {
				if confirmDeletion("Delete all files?", reader) {
					for _, file := range files {
						if err := os.RemoveAll(file.Path); err != nil {
							fmt.Printf("Error deleting %s: %v\n", file.Path, err)
						} else {
							fmt.Printf("✓ Deleted: %s\n", file.Path)
						}
					}
					fmt.Println("✅ Deletion complete!")
				}
			}
			return nil

		case "s":
			fmt.Print("Enter file numbers to delete (comma-separated, e.g., 1,3,5): ")
			selection, _ := reader.ReadString('\n')
			selection = strings.TrimSpace(selection)

			indices := parseSelection(selection, len(files))
			if len(indices) == 0 {
				fmt.Println("No valid selections")
				continue
			}

			selectedFiles := make([]FileInfo, 0)
			for _, idx := range indices {
				selectedFiles = append(selectedFiles, files[idx])
			}

			fmt.Printf("\nSelected %d file(s) for deletion:\n", len(selectedFiles))
			selectedSize := int64(0)
			for _, file := range selectedFiles {
				fmt.Printf("  - %s (%s)\n", file.Path, file.SizeStr)
				selectedSize += file.Size
			}
			fmt.Printf("Total: %s\n", formatSize(selectedSize))

			if dryRun {
				fmt.Println("[DRY RUN] These files would be deleted")
			} else {
				if confirmDeletion("Delete selected files?", reader) {
					for _, file := range selectedFiles {
						if err := os.RemoveAll(file.Path); err != nil {
							fmt.Printf("Error deleting %s: %v\n", file.Path, err)
						} else {
							fmt.Printf("✓ Deleted: %s\n", file.Path)
						}
					}
					fmt.Println("✅ Deletion complete!")
				}
			}
			return nil

		case "q":
			fmt.Println("Cancelled.")
			return nil

		default:
			fmt.Println("Invalid option. Please choose a, s, or q.")
		}
	}
}

func confirmDeletion(prompt string, reader *bufio.Reader) bool {
	fmt.Printf("%s (yes/no): ", prompt)
	response, _ := reader.ReadString('\n')
	response = strings.TrimSpace(strings.ToLower(response))
	return response == "yes" || response == "y"
}

func parseSelection(selection string, maxFiles int) []int {
	var indices []int
	parts := strings.Split(selection, ",")

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if num, err := strconv.Atoi(part); err == nil && num > 0 && num <= maxFiles {
			indices = append(indices, num-1) // Convert to 0-indexed
		}
	}

	return indices
}
