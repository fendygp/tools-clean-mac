package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
)

type FileInfo struct {
	Path    string
	Size    int64
	SizeStr string
}

type SystemDataInfo struct {
	Category string
	Path     string
	Size     int64
	SizeStr  string
	Count    int
}

type Cleaner struct {
	dryRun  bool
	verbose bool
}

func NewCleaner(dryRun, verbose bool) *Cleaner {
	return &Cleaner{dryRun: dryRun, verbose: verbose}
}

func (c *Cleaner) CleanCache() error {
	fmt.Println("🗑️  Cleaning cache files...")
	paths := []string{
		"~/Library/Caches",
	}
	return c.cleanPathsContents(paths, "Cache")
}

func (c *Cleaner) CleanTemp() error {
	fmt.Println("🗑️  Cleaning temporary files...")
	paths := []string{
		"/tmp",
		"/var/tmp",
		"/var/folders",
	}
	return c.cleanPathsContents(paths, "Temp")
}

type LogEntry struct {
	Name    string
	Path    string
	Size    int64
	SizeStr string
	IsDir   bool
}

func (c *Cleaner) ScanLogs() ([]LogEntry, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	var entries []LogEntry

	addEntry := func(label, fullPath string, isDir bool) {
		var size int64
		if isDir {
			size, _ = dirSize(fullPath)
		} else {
			info, err := os.Stat(fullPath)
			if err == nil {
				size = info.Size()
			}
		}
		if size == 0 {
			return
		}
		entries = append(entries, LogEntry{
			Name:    fmt.Sprintf("[%s] %s", label, filepath.Base(fullPath)),
			Path:    fullPath,
			Size:    size,
			SizeStr: formatSize(size),
			IsDir:   isDir,
		})
	}

	// 1. ~/Library/Logs — system-level user logs
	scanDir(filepath.Join(homeDir, "Library/Logs"), "~/Library/Logs", addEntry)

	// 2. /var/log — system logs
	scanDir("/var/log", "/var/log", addEntry)

	// 3. ~/Library/Application Support/<App>/Logs — app logs
	appSupport := filepath.Join(homeDir, "Library/Application Support")
	if apps, err := os.ReadDir(appSupport); err == nil {
		for _, app := range apps {
			logPath := filepath.Join(appSupport, app.Name(), "Logs")
			if info, err := os.Stat(logPath); err == nil && info.IsDir() {
				addEntry("AppSupport/"+app.Name(), logPath, true)
			}
		}
	}

	// 4. ~/Library/Containers/<bundle>/Data/Library/Logs — sandboxed app logs
	containers := filepath.Join(homeDir, "Library/Containers")
	if bundles, err := os.ReadDir(containers); err == nil {
		for _, bundle := range bundles {
			logPath := filepath.Join(containers, bundle.Name(), "Data/Library/Logs")
			if info, err := os.Stat(logPath); err == nil && info.IsDir() {
				addEntry("Container/"+bundle.Name(), logPath, true)
			}
		}
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Size > entries[j].Size
	})

	return entries, nil
}

func scanDir(dir, label string, add func(label, path string, isDir bool)) {
	items, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, item := range items {
		add(label, filepath.Join(dir, item.Name()), item.IsDir())
	}
}

func (c *Cleaner) deleteLogEntry(entry LogEntry) error {
	if entry.IsDir {
		// Delete contents only, not the folder itself (macOS protects some log dirs)
		items, err := os.ReadDir(entry.Path)
		if err != nil {
			return err
		}
		for _, item := range items {
			if err := os.RemoveAll(filepath.Join(entry.Path, item.Name())); err != nil {
				fmt.Printf("    ✗ Could not remove %s: %v\n", item.Name(), err)
			}
		}
		return nil
	}
	return os.Remove(entry.Path)
}

func (c *Cleaner) CleanLogs() error {
	fmt.Println("🗑️  Cleaning application logs...")
	paths := []string{
		"~/Library/Logs",
	}
	return c.cleanPathsContents(paths, "Logs")
}

// cleanPathsContents deletes the *contents* of each path, not the path itself.
// This avoids "exit status 1" when macOS protects the folder from being removed.
func (c *Cleaner) cleanPathsContents(paths []string, category string) error {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	for _, path := range paths {
		expanded := strings.ReplaceAll(path, "~", homeDir)
		expanded = strings.ReplaceAll(expanded, "\\ ", " ")

		if _, err := os.Stat(expanded); os.IsNotExist(err) {
			if c.verbose {
				fmt.Printf("  ⊘ Path does not exist: %s\n", expanded)
			}
			continue
		}

		if c.verbose {
			size, _ := dirSize(expanded)
			fmt.Printf("  → Cleaning contents of %s (%s)\n", expanded, formatSize(size))
		}

		items, err := os.ReadDir(expanded)
		if err != nil {
			return fmt.Errorf("failed to read %s: %w", expanded, err)
		}

		freed := int64(0)
		for _, item := range items {
			fullPath := filepath.Join(expanded, item.Name())
			size, _ := dirSize(fullPath)
			if c.dryRun {
				fmt.Printf("  [DRY RUN] Would remove: %s (%s)\n", fullPath, formatSize(size))
				continue
			}
			if err := os.RemoveAll(fullPath); err != nil {
				fmt.Printf("  ✗ Could not remove %s: %v\n", item.Name(), err)
			} else {
				freed += size
				if c.verbose {
					fmt.Printf("  ✓ Removed: %s (%s)\n", item.Name(), formatSize(size))
				}
			}
		}

		if !c.dryRun {
			fmt.Printf("✓ %s cleaned — freed %s\n", category, formatSize(freed))
		}
	}

	return nil
}

func (c *Cleaner) EmptyTrash() error {
	fmt.Println("🗑️  Emptying trash...")

	if c.dryRun {
		fmt.Println("[DRY RUN] Would empty: ~/.Trash")
		return nil
	}

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	trashPath := filepath.Join(homeDir, ".Trash")

	items, err := os.ReadDir(trashPath)
	if err != nil {
		// macOS blocks direct access to ~/.Trash without Full Disk Access
		fmt.Println("  ⚠ Tidak bisa akses Trash langsung (macOS TCC protection)")
		fmt.Println("  → Cara manual: klik kanan icon Trash di Dock → Empty Trash")
		fmt.Println("  → Atau: Finder menu → Empty Trash (Shift+Cmd+Delete)")
		fmt.Println("  → Atau grant Full Disk Access ke Terminal di System Settings → Privacy & Security")
		return nil
	}

	if len(items) == 0 {
		fmt.Println("✓ Trash sudah kosong.")
		return nil
	}

	freed := int64(0)
	for _, item := range items {
		fullPath := filepath.Join(trashPath, item.Name())
		size, _ := dirSize(fullPath)
		if err := os.RemoveAll(fullPath); err != nil {
			fmt.Printf("  ✗ Could not remove %s: %v\n", item.Name(), err)
		} else {
			freed += size
			if c.verbose {
				fmt.Printf("  ✓ Removed: %s (%s)\n", item.Name(), formatSize(size))
			}
		}
	}
	fmt.Printf("✓ Trash emptied — freed %s\n", formatSize(freed))
	return nil
}

func (c *Cleaner) CleanXcode() error {
	fmt.Println("🗑️  Cleaning Xcode data...")
	paths := []string{
		"~/Library/Developer/Xcode/DerivedData",
		"~/Library/Developer/Xcode/iOS\\ DeviceSupport",
		"~/Library/Developer/Xcode/macOS\\ DeviceSupport",
		"~/Library/Caches/com.apple.dt.Xcode",
	}
	return c.cleanPaths(paths, "Xcode")
}

type browserDef struct {
	name      string
	appPath   string   // path to .app bundle to detect if installed
	caches    []string // cache paths to clean (~ expanded)
	protected bool     // true if macOS SIP/TCC blocks direct rm, needs special handling
}

func (c *Cleaner) CleanBrowser() error {
	fmt.Println("🌐 Detecting installed browsers & apps...")
	fmt.Println()

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	browsers := []browserDef{
		{
			// Safari cache is protected by macOS TCC — can only be cleared via Safari menu
			// or with Full Disk Access granted to terminal
			name:      "Safari",
			appPath:   "/Applications/Safari.app",
			protected: true,
			caches:    []string{},
		},
		{
			name:    "Google Chrome",
			appPath: "/Applications/Google Chrome.app",
			caches: []string{
				"~/Library/Caches/Google/Chrome",
				"~/Library/Application Support/Google/Chrome/Default/Cache",
				"~/Library/Application Support/Google/Chrome/Default/Code Cache",
				"~/Library/Application Support/Google/Chrome/Default/GPUCache",
			},
		},
		{
			name:    "Firefox",
			appPath: "/Applications/Firefox.app",
			caches: []string{
				"~/Library/Caches/Firefox",
			},
		},
		{
			name:    "Arc",
			appPath: "/Applications/Arc.app",
			caches: []string{
				"~/Library/Application Support/Arc/User Data/Default/Cache",
				"~/Library/Application Support/Arc/User Data/Default/Code Cache",
				"~/Library/Application Support/Arc/User Data/Default/GPUCache",
				"~/Library/Application Support/Arc/User Data/Default/Service Worker",
				"~/Library/Application Support/Arc/User Data/Default/Session Storage",
				"~/Library/Application Support/Arc/User Data/Profile 1/Cache",
				"~/Library/Application Support/Arc/User Data/Profile 1/Code Cache",
				"~/Library/Application Support/Arc/User Data/Profile 1/GPUCache",
				"~/Library/Application Support/Arc/User Data/Profile 1/Service Worker",
				"~/Library/Application Support/Arc/User Data/GrShaderCache",
				"~/Library/Application Support/Arc/User Data/GraphiteDawnCache",
				"~/Library/Application Support/Arc/SidebarItemsFaviconCache",
				"~/Library/Application Support/Arc/ArchiveItemsFaviconCache",
				"~/Library/Application Support/Arc/ArchiveSnapshotCache",
				"~/Library/Application Support/Arc/BoostsImageCache",
			},
		},
		{
			name:    "Microsoft Edge",
			appPath: "/Applications/Microsoft Edge.app",
			caches: []string{
				"~/Library/Application Support/Microsoft Edge/Default/Cache",
				"~/Library/Application Support/Microsoft Edge/Default/Code Cache",
				"~/Library/Application Support/Microsoft Edge/Default/GPUCache",
				"~/Library/Application Support/Microsoft Edge/Default/Service Worker",
			},
		},
		{
			name:    "Brave Browser",
			appPath: "/Applications/Brave Browser.app",
			caches: []string{
				"~/Library/Application Support/BraveSoftware/Brave-Browser/Default/Cache",
				"~/Library/Application Support/BraveSoftware/Brave-Browser/Default/Code Cache",
				"~/Library/Application Support/BraveSoftware/Brave-Browser/Default/GPUCache",
				"~/Library/Application Support/BraveSoftware/Brave-Browser/Default/Service Worker",
			},
		},
		{
			name:    "Opera",
			appPath: "/Applications/Opera.app",
			caches: []string{
				"~/Library/Caches/com.operasoftware.Opera",
				"~/Library/Application Support/com.operasoftware.Opera/Default/Cache",
			},
		},
		{
			name:    "Vivaldi",
			appPath: "/Applications/Vivaldi.app",
			caches: []string{
				"~/Library/Application Support/Vivaldi/Default/Cache",
				"~/Library/Application Support/Vivaldi/Default/Code Cache",
				"~/Library/Application Support/Vivaldi/Default/GPUCache",
			},
		},
		{
			name:    "WhatsApp",
			appPath: "/Applications/WhatsApp.app",
			caches: []string{
				// Electron-based cache (~/Library/Application Support/WhatsApp)
				"~/Library/Application Support/WhatsApp/Cache",
				"~/Library/Application Support/WhatsApp/GPUCache",
				"~/Library/Application Support/WhatsApp/Session Storage",
				// Container-based cache
				"~/Library/Containers/net.whatsapp.WhatsApp/Data/Library/Caches/ChatMedia",
				"~/Library/Containers/net.whatsapp.WhatsApp/Data/Library/Caches/LinkThumbnail",
				"~/Library/Containers/net.whatsapp.WhatsApp/Data/Library/Caches/GalleryMedia",
				"~/Library/Containers/net.whatsapp.WhatsApp/Data/Library/Caches/spotlight-profile-v2",
				"~/Library/Containers/net.whatsapp.WhatsApp/Data/Library/Caches/net.whatsapp.WhatsApp",
				"~/Library/Containers/net.whatsapp.WhatsApp/Data/tmp",
			},
		},
	}

	found := false
	for _, b := range browsers {
		if _, err := os.Stat(b.appPath); os.IsNotExist(err) {
			if c.verbose {
				fmt.Printf("  ⊘ Not installed: %s\n", b.name)
			}
			continue
		}

		found = true

		// Safari and other TCC-protected browsers cannot be cleaned directly
		if b.protected {
			fmt.Printf("  ⚠ %s  —  protected by macOS (TCC)\n", b.name)
			fmt.Printf("    → To clear Safari cache: Safari menu → Clear History...\n")
			fmt.Printf("    → Or grant Full Disk Access to Terminal in System Settings → Privacy\n")
			continue
		}

		// Calculate total cache size for this browser
		totalSize := int64(0)
		var existingPaths []string
		for _, p := range b.caches {
			expanded := strings.ReplaceAll(p, "~", homeDir)
			if _, err := os.Stat(expanded); err == nil {
				size, _ := dirSize(expanded)
				totalSize += size
				existingPaths = append(existingPaths, expanded)
			}
		}

		fmt.Printf("  ✓ %s  —  cache size: %s\n", b.name, formatSize(totalSize))

		if len(existingPaths) == 0 {
			fmt.Printf("    (no cache folders found)\n")
			continue
		}

		if c.dryRun {
			for _, p := range existingPaths {
				size, _ := dirSize(p)
				fmt.Printf("    [DRY RUN] Would remove: %s (%s)\n", p, formatSize(size))
			}
			continue
		}

		cleaned := int64(0)
		for _, p := range existingPaths {
			size, _ := dirSize(p)
			if err := c.removeDirectory(p); err != nil {
				fmt.Printf("    ✗ Error cleaning %s: %v\n", p, err)
			} else {
				cleaned += size
				if c.verbose {
					fmt.Printf("    ✓ Cleaned: %s (%s)\n", p, formatSize(size))
				}
			}
		}
		fmt.Printf("    → Freed: %s\n", formatSize(cleaned))
	}

	if !found {
		fmt.Println("No supported browsers detected.")
	}

	fmt.Println()
	return nil
}

func (c *Cleaner) cleanPaths(paths []string, category string) error {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	for _, path := range paths {
		// Replace ~ with home directory
		expandedPath := strings.ReplaceAll(path, "~", homeDir)
		expandedPath = strings.ReplaceAll(expandedPath, "\\ ", " ")

		// Check if path exists
		if _, err := os.Stat(expandedPath); os.IsNotExist(err) {
			if c.verbose {
				fmt.Printf("  ⊘ Path does not exist: %s\n", expandedPath)
			}
			continue
		}

		if c.verbose {
			size, _ := dirSize(expandedPath)
			fmt.Printf("  → Cleaning %s (%s)\n", expandedPath, formatSize(size))
		}

		if c.dryRun {
			fmt.Printf("  [DRY RUN] Would remove: %s\n", expandedPath)
		} else {
			if err := c.removeDirectory(expandedPath); err != nil {
				return fmt.Errorf("failed to remove %s: %w", expandedPath, err)
			}
			if c.verbose {
				fmt.Printf("  ✓ Cleaned: %s\n", expandedPath)
			}
		}
	}

	if !c.dryRun && !c.verbose {
		fmt.Printf("✓ %s cleaned successfully\n", category)
	}

	return nil
}

func (c *Cleaner) removeDirectory(path string) error {
	// Use rm -rf for efficiency
	cmd := exec.Command("rm", "-rf", path)
	if err := cmd.Run(); err != nil {
		return err
	}

	// Recreate directory if it's a system directory that should exist
	if err := os.MkdirAll(path, 0755); err != nil {
		return err
	}

	return nil
}

func dirSize(path string) (int64, error) {
	var size int64
	err := filepath.Walk(path, func(_ string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			size += info.Size()
		}
		return err
	})
	return size, err
}

func formatSize(bytes int64) string {
	units := []string{"B", "KB", "MB", "GB"}
	size := float64(bytes)
	unitIndex := 0

	for size >= 1024 && unitIndex < len(units)-1 {
		size /= 1024
		unitIndex++
	}

	return fmt.Sprintf("%.2f %s", size, units[unitIndex])
}

func parseSizeThreshold(sizeStr string) (int64, error) {
	sizeStr = strings.ToUpper(strings.TrimSpace(sizeStr))

	// Parse size with suffix (e.g., "100M", "1G", "512K")
	re := regexp.MustCompile(`^(\d+(?:\.\d+)?)\s*([KMGT]?)B?$`)
	matches := re.FindStringSubmatch(sizeStr)

	if len(matches) != 3 {
		return 0, fmt.Errorf("invalid size format: %s", sizeStr)
	}

	var size float64
	fmt.Sscanf(matches[1], "%f", &size)

	switch matches[2] {
	case "K":
		size *= 1024
	case "M":
		size *= 1024 * 1024
	case "G":
		size *= 1024 * 1024 * 1024
	case "T":
		size *= 1024 * 1024 * 1024 * 1024
	}

	return int64(size), nil
}

func (c *Cleaner) FindLargeFiles(rootDir, sizeThreshold string) ([]FileInfo, error) {
	threshold, err := parseSizeThreshold(sizeThreshold)
	if err != nil {
		return nil, err
	}

	var files []FileInfo
	var mu sync.Mutex
	var filesCount int64

	excludeDirs := map[string]bool{
		"/System":          true,
		"/Library":         true,
		"/.Spotlight-V100": true,
		"/.Trash":          true,
		"/Volumes":         true,
		"/.TemporaryItems": true,
		"/private/var/tmp": true,
		"/private/tmp":     true,
	}

	// Additional directories to skip (case-insensitive)
	skipDirPatterns := []string{
		"node_modules", ".git", ".svn", ".hg", "__pycache__",
		".pytest_cache", "build", "dist", "target", ".gradle",
		".m2", "venv", ".venv", ".env", "env",
		".idea", ".vscode", "xcuserdata", "DerivedData",
		".cargo", ".npm", ".cocoapods",
	}

	shouldSkip := func(path string) bool {
		// Check exact paths
		for excludeDir := range excludeDirs {
			if path == excludeDir || strings.HasPrefix(path, excludeDir+"/") {
				return true
			}
		}

		// Check pattern matches
		base := filepath.Base(path)
		for _, pattern := range skipDirPatterns {
			if strings.EqualFold(base, pattern) {
				return true
			}
		}

		return false
	}

	err = filepath.Walk(rootDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // Skip inaccessible files
		}

		// Skip directories
		if info.IsDir() {
			if shouldSkip(path) {
				return filepath.SkipDir
			}
			return nil
		}

		// Check if file is large enough
		if info.Size() >= threshold {
			mu.Lock()
			files = append(files, FileInfo{
				Path:    path,
				Size:    info.Size(),
				SizeStr: formatSize(info.Size()),
			})
			mu.Unlock()

			atomic.AddInt64(&filesCount, 1)
			if c.verbose && filesCount%50 == 0 {
				fmt.Printf("  ⏳ Scanned %d large files...\n", filesCount)
			}
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	// Sort by size descending
	sort.Slice(files, func(i, j int) bool {
		return files[i].Size > files[j].Size
	})

	return files, nil
}

type DiskDirEntry struct {
	Name    string
	Path    string
	Size    int64
	SizeStr string
}

func GetDiskInfo() (filesystem, total, used, avail, capacity string, err error) {
	cmd := exec.Command("df", "-h", "/")
	out, err := cmd.Output()
	if err != nil {
		return "", "", "", "", "", fmt.Errorf("failed to get disk info: %w", err)
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) >= 2 {
		fields := strings.Fields(lines[1])
		if len(fields) >= 5 {
			return fields[0], fields[1], fields[2], fields[3], fields[4], nil
		}
	}
	return "", "", "", "", "", fmt.Errorf("unexpected df output")
}

func GetHomeDirs() ([]DiskDirEntry, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	entries, err := os.ReadDir(homeDir)
	if err != nil {
		return nil, err
	}

	var dirs []DiskDirEntry
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".") {
			continue
		}
		fullPath := filepath.Join(homeDir, e.Name())
		size, _ := dirSize(fullPath)
		if size > 0 {
			dirs = append(dirs, DiskDirEntry{
				Name:    e.Name(),
				Path:    fullPath,
				Size:    size,
				SizeStr: formatSize(size),
			})
		}
	}

	sort.Slice(dirs, func(i, j int) bool {
		return dirs[i].Size > dirs[j].Size
	})

	return dirs, nil
}

func GetSubDirs(parentPath string) ([]DiskDirEntry, error) {
	entries, err := os.ReadDir(parentPath)
	if err != nil {
		return nil, err
	}

	var dirs []DiskDirEntry
	for _, e := range entries {
		fullPath := filepath.Join(parentPath, e.Name())
		size, _ := dirSize(fullPath)
		if size > 0 {
			dirs = append(dirs, DiskDirEntry{
				Name:    e.Name(),
				Path:    fullPath,
				Size:    size,
				SizeStr: formatSize(size),
			})
		}
	}

	sort.Slice(dirs, func(i, j int) bool {
		return dirs[i].Size > dirs[j].Size
	})

	return dirs, nil
}

func (c *Cleaner) DiskUsage() error {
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

	dirs, err := GetHomeDirs()
	if err != nil {
		return err
	}

	homeDir, _ := os.UserHomeDir()
	fmt.Printf("📂 Top folders in home (%s):\n\n", homeDir)

	limit := 10
	if len(dirs) < limit {
		limit = len(dirs)
	}
	for i, d := range dirs[:limit] {
		fmt.Printf("  [%2d] %-30s %s\n", i+1, d.Name, d.SizeStr)
	}

	fmt.Println()
	return nil
}

func (c *Cleaner) AnalyzeSystemData() ([]SystemDataInfo, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	var results []SystemDataInfo
	var mu sync.Mutex

	// System Data locations and categories
	systemDataPaths := map[string]string{
		"Language Files":    filepath.Join(homeDir, "Library/Language"),
		"Old System Caches": filepath.Join(homeDir, "Library/Caches"),
		"System Logs":       filepath.Join(homeDir, "Library/Logs"),
		"Temporary Files":   filepath.Join(homeDir, "Library/Application Support/.TemporaryItems"),
		"Spotlight Cache":   "/.Spotlight-V100",
		"Trash":             filepath.Join(homeDir, ".Trash"),
		"Crash Reports":     filepath.Join(homeDir, "Library/Logs/CrashReporter"),
		"Diagnostic Data":   filepath.Join(homeDir, "Library/Logs/DiagnosticMessages"),
		"System Extensions": filepath.Join(homeDir, "Library/System/Extensions"),
		"Old Kernels":       "/Library/Kernels",
	}

	for category, path := range systemDataPaths {
		// Check if path exists
		if _, err := os.Stat(path); os.IsNotExist(err) {
			continue
		}

		var totalSize int64
		var fileCount int

		filepath.Walk(path, func(filePath string, info os.FileInfo, err error) error {
			if err != nil {
				return nil
			}

			if !info.IsDir() {
				totalSize += info.Size()
				fileCount++
			}

			return nil
		})

		if totalSize > 0 {
			mu.Lock()
			results = append(results, SystemDataInfo{
				Category: category,
				Path:     path,
				Size:     totalSize,
				SizeStr:  formatSize(totalSize),
				Count:    fileCount,
			})
			mu.Unlock()
		}
	}

	// Also scan ~/Library for large folders not in the predefined list
	libraryPath := filepath.Join(homeDir, "Library")
	entries, err := os.ReadDir(libraryPath)
	if err == nil {
		knownPaths := make(map[string]bool)
		for _, p := range systemDataPaths {
			knownPaths[p] = true
		}

		const largeDataThreshold = 100 * 1024 * 1024 // 100MB

		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			fullPath := filepath.Join(libraryPath, entry.Name())
			if knownPaths[fullPath] {
				continue
			}

			var totalSize int64
			var fileCount int
			filepath.Walk(fullPath, func(filePath string, info os.FileInfo, err error) error {
				if err != nil {
					return nil
				}
				if !info.IsDir() {
					totalSize += info.Size()
					fileCount++
				}
				return nil
			})

			if totalSize >= largeDataThreshold {
				mu.Lock()
				results = append(results, SystemDataInfo{
					Category: "Large Data: " + entry.Name(),
					Path:     fullPath,
					Size:     totalSize,
					SizeStr:  formatSize(totalSize),
					Count:    fileCount,
				})
				mu.Unlock()
			}
		}
	}

	// Sort by size descending
	sort.Slice(results, func(i, j int) bool {
		return results[i].Size > results[j].Size
	})

	return results, nil
}
