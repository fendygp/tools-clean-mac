# clean-mac

A fast and efficient command-line tool to clean your Mac.

## Features

- 🗑️ **Cache Cleaning** - Remove application caches
- 🗑️ **Temp Files** - Clean /tmp and /var/tmp
- 🗑️ **Logs** - Remove application logs
- 🗑️ **Trash** - Empty the trash bin
- 🗑️ **Xcode** - Clean Xcode derived data and device support files
- 🗑️ **Browser** - Clean browser cache and history
- 💾 **Disk Check** - Show sisa disk, kapasitas, dan top folder terbesar
- 🔍 **Find Large Files** - Scan dan hapus file besar secara interaktif
- 📊 **System Data Analysis** - Deteksi large data (>100MB) di Library + cleanup
- 🔍 **Dry Run** - Preview what will be deleted before executing
- 📋 **Verbose** - Detailed output with file sizes

## Installation

### From Source

```bash
cd /Users/fendypradana/go/src/github.com/tools-clean-mac
make install
```

### Manual Build

```bash
go build -o clean-mac .
sudo cp clean-mac /usr/local/bin/
```

### Using Homebrew (coming soon)

```bash
brew install clean-mac
```

## Usage

```bash
# Clean application caches
clean-mac cache

# Clean temporary files
clean-mac temp

# Clean application logs
clean-mac logs

# Empty trash
clean-mac trash

# Clean Xcode data
clean-mac xcode

# Clean browser cache
clean-mac browser

# Find and delete large files (interactive menu)
clean-mac large

# Cek sisa disk dan top folder terbesar
clean-mac disk

# Analyze system data usage + large data detection
clean-mac sysdata

# Run all cleaning tasks
clean-mac all

# Preview changes without executing (dry-run)
clean-mac -dry-run all

# Get detailed output
clean-mac -verbose logs

# Show help
clean-mac help

# Show version
clean-mac -version
```

## Flags

- `-size` - Minimum file size for large file search (default: 100M, examples: 500M, 1G, 2G)
- `-dir` - Directory to search for large files (default: home directory)
- `-dry-run` - Preview what will be deleted without actually deleting
- `-verbose` - Show detailed output including file sizes
- `-version` - Display version information

## Examples

```bash
# Check what will be cleaned before running
clean-mac -dry-run all

# Clean everything with detailed output
clean-mac -verbose all

# Clean specific category
clean-mac cache

# Find and delete large files
clean-mac large                    # Find files > 100MB in home directory
clean-mac -size 500M large         # Find files > 500MB
clean-mac -size 1G large           # Find files > 1GB
clean-mac -dir /Applications large # Search in /Applications
clean-mac -dir / -size 2G large    # Search entire system for files > 2GB
```

## Interactive Large File Menu

When running `clean-mac large`, you'll see:
```
🔍 Scanning /Users/username for large files (threshold: 100M)...

📊 Found 3 large file(s):

[1] /Users/username/Downloads/large-video.mp4 (1.50 GB)
[2] /Users/username/Documents/archive.zip (850.00 MB)
[3] /Users/username/Library/Caches/old-cache (120.00 MB)

Total size: 2.47 GB

Options:
  a - Delete all
  s - Select specific files (e.g., 1,3,5)
  q - Quit without deleting

Choose option:
```

Select files by:
- `a` - Delete all files
- `s` - Select specific files (e.g., enter `1,3` to delete files 1 and 3)
- `q` - Quit without deleting

## System Data Analysis

The `clean-mac sysdata` command analyzes what's taking up space in System Data:

```
📊 Analyzing System Data usage...

Found 3 system data categories:

[1] Old System Caches
    Size: 4.76 GB (141004 files)
    Path: /Users/username/Library/Caches

[2] System Logs
    Size: 2.55 GB (7909 files)
    Path: /Users/username/Library/Logs

[3] Crash Reports
    Size: 12.27 KB (1 files)
    Path: /Users/username/Library/Logs/CrashReporter

Total System Data: 7.31 GB
```

Options:
- `a` - Cleanup all categories
- `s` - Select specific categories (e.g., enter `1,3` to cleanup caches and crash reports)
- `q` - Quit without cleaningan-mac logs
clean-mac browser
```

## Caution

This tool permanently deletes files. Always use `-dry-run` first to preview changes.

## Uninstall

```bash
make uninstall
```

Or manually:

```bash
sudo rm /usr/local/bin/clean-mac
```

## License

MIT

## Contributing

Contributions are welcome! Feel free to submit issues and pull requests.
