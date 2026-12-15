package main

import (
	"fmt"
	"os"
	"os/user"
	"strconv"
	"strings"
	"syscall"
)

type Entry struct {
	name string
	info os.FileInfo
}

func main() {
	showAll := false
	longFormat := false
	reverse := false
	sortByTime := false
	recursive := false

	// Read command-line flags
	for _, arg := range os.Args[1:] {
		if strings.HasPrefix(arg, "-") {
			for _, flag := range arg[1:] {
				switch flag {
				case 'a':
					showAll = true
				case 'l':
					longFormat = true
				case 'r':
					reverse = true
				case 't':
					sortByTime = true
				case 'R':
					recursive = true
				}
			}
		}
	}

	path := "."
	for _, arg := range os.Args[1:] {
		if !strings.HasPrefix(arg, "-") {
			path = arg
		}
	}

	info, err := os.Lstat(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return
	}

	if !info.IsDir() {
		if longFormat {
			stat := info.Sys().(*syscall.Stat_t)

			owner, _ := user.LookupId(strconv.FormatUint(uint64(stat.Uid), 10))
			group, _ := user.LookupGroupId(strconv.FormatUint(uint64(stat.Gid), 10))

			fmt.Printf("%s %d %s %s %d %s %s",
				strings.ToLower(info.Mode().String()),
				stat.Nlink,
				owner.Username,
				group.Name,
				info.Size(),
				info.ModTime().Format("Jan 02 15:04"),
				path,
			)
			if info.Mode()&os.ModeSymlink != 0 {
				target, err := os.Readlink(path)
				if err == nil {
					fmt.Print(" -> ", target)
				}
			}
			fmt.Println()
		} else {
			fmt.Println(path)
		}
		return
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return
	}
	var allEntries []Entry

	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return
		}

		allEntries = append(allEntries, Entry{
			name: entry.Name(),
			info: info,
		})
	}
	if showAll {
		for _, name := range []string{".", ".."} {
			info, err := os.Stat(path + "/" + name)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				return
			}

			allEntries = append(allEntries, Entry{
				name: name,
				info: info,
			})
		}
	}

	// Check recursion after reading flags
	if recursive {
		path := "."

		for _, arg := range os.Args[1:] {
			if !strings.HasPrefix(arg, "-") {
				path = arg
			}
		}

		listDirectory(path, showAll, longFormat, reverse, sortByTime, recursive)
		return
	}

	maxSizeWidth := 0

	for _, entry := range allEntries {
		if !showAll && strings.HasPrefix(entry.name, ".") {
			continue
		}

		width := len(strconv.FormatInt(entry.info.Size(), 10))
		if width > maxSizeWidth {
			maxSizeWidth = width
		}
	}

	sortEntries(allEntries, reverse, sortByTime)
	for _, entry := range allEntries {
		if !showAll && strings.HasPrefix(entry.name, ".") {
			continue
		}

		info := entry.info

		if longFormat {
			stat := info.Sys().(*syscall.Stat_t)

			owner, err := user.LookupId(strconv.FormatUint(uint64(stat.Uid), 10))
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				return
			}

			group, err := user.LookupGroupId(strconv.FormatUint(uint64(stat.Gid), 10))
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				return
			}

			fmt.Printf("%s %d %s %s %s %s %s",
				strings.ToLower(info.Mode().String()),
				stat.Nlink,
				owner.Username,
				group.Name,
				fmt.Sprintf("%*d", maxSizeWidth, info.Size()),
				info.ModTime().Format("Jan 02 15:04"),
				entry.name,
			)

			if info.Mode()&os.ModeSymlink != 0 {
				target, err := os.Readlink(path + "/" + entry.name)
				if err == nil {
					fmt.Print(" -> ", target)
				}
			}

			fmt.Println()
		} else {
			fmt.Println(entry.name)
		}
	}
}
func listDirectory(path string, showAll bool, longFormat bool, reverse bool, sortByTime bool, recursive bool) {

	entries, err := os.ReadDir(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return
	}
	var allEntries []Entry

	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			return
		}

		allEntries = append(allEntries, Entry{
			name: entry.Name(),
			info: info,
		})
	}

	if showAll {
		for _, name := range []string{".", ".."} {
			info, err := os.Stat(path + "/" + name)
			if err != nil {
				fmt.Fprintln(os.Stderr, "error:", err)
				return
			}

			allEntries = append(allEntries, Entry{
				name: name,
				info: info,
			})
		}
	}
	sortEntries(allEntries, reverse, sortByTime)
	maxSizeWidth := 0

	for _, entry := range allEntries {
		if !showAll && strings.HasPrefix(entry.name, ".") {
			continue
		}

		width := len(strconv.FormatInt(entry.info.Size(), 10))
		if width > maxSizeWidth {
			maxSizeWidth = width
		}
	}

	fmt.Println(path + ":")

	totalBlocks := int64(0)

	for _, entry := range allEntries {
		if !showAll && strings.HasPrefix(entry.name, ".") {
			continue
		}

		stat := entry.info.Sys().(*syscall.Stat_t)
		totalBlocks += stat.Blocks
	}
	if longFormat {
		fmt.Println("total", totalBlocks/2)
	}

	for _, entry := range allEntries {
		if !showAll && strings.HasPrefix(entry.name, ".") {
			continue
		}

		info := entry.info

		if longFormat {
			stat := info.Sys().(*syscall.Stat_t)

			owner, err := user.LookupId(strconv.FormatUint(uint64(stat.Uid), 10))
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				continue
			}

			group, err := user.LookupGroupId(strconv.FormatUint(uint64(stat.Gid), 10))
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				continue
			}

			fmt.Printf("%s %d %s %s %s %s %s",
				strings.ToLower(info.Mode().String()),
				stat.Nlink,
				owner.Username,
				group.Name,
				fmt.Sprintf("%*d", maxSizeWidth, info.Size()),
				info.ModTime().Format("Jan 02 15:04"),
				entry.name,
			)

			if info.Mode()&os.ModeSymlink != 0 {
				target, err := os.Readlink(path + "/" + entry.name)
				if err == nil {
					fmt.Print(" -> ", target)
				}
			}

			fmt.Println()
		} else {
			fmt.Println(entry.name)
		}
	}
	//if no entry.IsDir() (base case) is loop controls recursion
	if recursive {
		for _, entry := range allEntries {
			if entry.info.IsDir() &&
				entry.name != "." &&
				entry.name != ".." &&
				(showAll || !strings.HasPrefix(entry.name, ".")) {
				fmt.Println()
				listDirectory(path+"/"+entry.name, showAll, longFormat, reverse, sortByTime, recursive)
			}
		}
	}
}
func sortEntries(entries []Entry, reverse bool, sortByTime bool) {
	for i := 1; i < len(entries); i++ {
		current := entries[i]
		j := i - 1

		for j >= 0 {
			previous := entries[j]
			shouldMove := false

			if sortByTime {
				timeCurrent := current.info.ModTime()
				timePrevious := previous.info.ModTime()

				if timeCurrent.Equal(timePrevious) {
					if reverse {
						shouldMove = current.name > previous.name
					} else {
						shouldMove = current.name < previous.name
					}
				} else if reverse {
					shouldMove = timeCurrent.Before(timePrevious)
				} else {
					shouldMove = timeCurrent.After(timePrevious)
				}
			} else {
				nameCurrent := strings.ToLower(strings.TrimPrefix(current.name, "."))
				namePrevious := strings.ToLower(strings.TrimPrefix(previous.name, "."))

				if reverse {
					shouldMove = nameCurrent > namePrevious
				} else {
					shouldMove = nameCurrent < namePrevious
				}
			}

			if !shouldMove {
				break
			}

			entries[j+1] = entries[j]
			j--
		}

		entries[j+1] = current
	}
}
