package main


import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"sort"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
)


// Scan


func scanGitFolders(folders []string, folder string) []string {
	folder = strings.TrimSuffix(folder, "/")

	f, err := os.Open(folder)
	if err != nil {
		log.Fatal(err)
	}

	files, err := f.Readdir(-1)
	f.Close()
	if err != nil {
		log.Fatal(err)
	}

	var path string

	for _, file := range files {
		if file.IsDir() {
			path = folder + "/" + file.Name()
			if file.Name() == ".git" {
				path = strings.TrimSuffix(path, "/.git")
				fmt.Println(path)
				folders = append(folders, path)
				continue
			}

			if file.Name() == "vendor" || file.Name() == "node_modules" {
				continue
			}

			folders = scanGitFolders(folders, path)
		}
	}

	return folders
}


func recursiveScanFolder(folder string) []string {
	return scanGitFolders(make([]string, 0), folder)
}


func getDotFilePath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		log.Fatal(err)
	}

	dotFile := home + "/.gogitlocalstats"

	return dotFile
}


func openFile(filePath string) *os.File {
	f, err := os.OpenFile(filePath, os.O_APPEND|os.O_RDWR, 0755)
	if err != nil {
		if os.IsNotExist(err) {
			f, err = os.Create(filePath)
			if err != nil {
				panic(err)
			}
		} else {
			panic(err)
		}
	}

	return f
}


func parseFileLinesToSlice(filePath string) []string {
	f := openFile(filePath)
	defer f.Close()

	var lines []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		if line := strings.TrimSpace(scanner.Text()); line != "" {
			lines = append(lines, line)
		}
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return lines
}


func joinSlices(new []string, existing []string) []string {
	for _, i := range new {
		if !sliceContains(existing, i) {
			existing = append(existing, i)
		}
	}

	return existing
}


func sliceContains(slice []string, value string) bool {
	for _, v := range slice {
		if v == value {
			return true
		}
	}

	return false
}


func dumpStringsSliceToFile(repos []string, filePath string) {
	content := strings.Join(repos, "\n")
	if err := os.WriteFile(filePath, []byte(content), 0755); err != nil {
		panic(err)
	}
}


func addNewSliceElementsToFile(filePath string, newRepos []string) {
	existingRepos := parseFileLinesToSlice(filePath)
	repos := joinSlices(newRepos, existingRepos)
	dumpStringsSliceToFile(repos, filePath)
}

func scan(path string) {
	fmt.Printf("Found folders:\n\n")
	repositories := recursiveScanFolder(path)
	filePath := getDotFilePath()
	addNewSliceElementsToFile(filePath, repositories)

	fmt.Printf("\n\nSuccessfully added\n\n")
}


// Stats


type column []int


const outOfRange = 99999
const daysInLastSixMonths = 183
const weeksInLastSixMonths = 26


func sortMapIntoSlice(m map[int]int) []int {
	var keys []int
	for k := range m {
		keys = append(keys, k)
	}

	sort.Ints(keys)

	return keys
}


func buildCols(keys []int, commits map[int]int) map[int]column {
	cols := make(map[int]column)
	col := column{}

	for _, k := range keys {
		week := int(k / 7)
		daysinweek := k % 7

		if daysinweek == 0 {
			col = column{}
		}

		col = append(col, commits[k])

		if daysinweek == 6 {
			cols[week] = col
		}
	}

	return cols
}


func printMonths() {
	week := getBegginningOfDay(time.Now()).Add(-(daysInLastSixMonths * time.Hour * 24))
	month := week.Month()
	fmt.Printf("         ")

	for {
		if week.Month() != month {
			fmt.Printf("%s ", week.Month().String()[:3])
			month = week.Month()
		} else {
			fmt.Printf("         ")
		}

		week = week.Add(7 * time.Hour * 24)

		if week.After(time.Now()) {
			break
		}
	}

	fmt.Printf("\n")
}


func prinDayCol(day int) {
	out := "         "

	switch day {
	case 1:
		out = " Mon "
	case 3:
		out = " Wed "
	case 5:
		out = " Fri "
	}

	fmt.Printf(out)
}


func printCell(val int, today bool) {
	escape := "\033[0;37;30m"

	switch {
	case val > 0 && val < 5:
		escape = "\033[1;30;47m"
	case val >= 5 && val < 10:
		escape = "\033[1;30;43m"
	case val >= 10:
		escape = "\033[1;30;42m"
	}

	if today {
		escape = "\033[1;37;45m"
	}

	if val == 0 {
		fmt.Print(escape + "  - " + "\033[0m")
		return
	}

	str := "  %d "

	switch {
	case val >= 100:
		str = "%d "
	case val >= 10:
		str = " %d "
	}

	fmt.Printf(escape+str+"\033[0m", val)
}


func printCells(cols map[int]column) {
	printMonths()

	for i := 6; i >= 0; i-- {
		for j := weeksInLastSixMonths + 1; j >= 0; j-- {
			if j == weeksInLastSixMonths+1 {
				prinDayCol(i)
			}

			if col, ok := cols[i]; ok && len(col) > j {
				if j == 0 && i == calcOffset()-1 {
					printCell(col[j], true)
					continue
				}

				printCell(col[j], false)
				continue
			}

			printCell(0, false)
		}

		fmt.Printf("\n")
	}
}


func printCommitStats(commits map[int]int) {
	key := sortMapIntoSlice(commits)
	cols := buildCols(key, commits)

	printCells(cols)
}


func calcOffset() int {
	var offset int
	weekday := time.Now().Weekday()

	switch weekday {
	case time.Sunday:
		offset = 7
	case time.Monday:
		offset = 6
	case time.Tuesday:
		offset = 5
	case time.Wednesday:
		offset = 4
	case time.Thursday:
		offset = 3
	case time.Friday:
		offset = 2
	case time.Saturday:
		offset = 1
	}

	return offset
}


func getBegginningOfDay(t time.Time) time.Time {
	year, month, day := t.Date()
	startOfDay := time.Date(year, month, day, 0, 0, 0, 0, t.Location())

	return startOfDay
}


func countDaysSinceDate(date time.Time) int {
	days := 0
	now := getBegginningOfDay(time.Now())

	for date.Before(now) {
		date = date.Add(time.Hour * 24)
		days++

		if days > daysInLastSixMonths {
			return outOfRange
		}
	}

	return days
}


func fillCommits(email string, path string, commits map[int]int) map[int]int {
	repo, err := git.PlainOpen(path)
	if err != nil {
		panic(err)
	}

	ref, err := repo.Head()
	if err != nil {
		return commits
	}

	iterator, err := repo.Log(&git.LogOptions{From: ref.Hash()})
	if err != nil {
		panic(err)
	}

	offset := calcOffset()
	err = iterator.ForEach(func(c *object.Commit) error {
		if c.Author.Email != email {
			return nil
		}

		daysAgo := countDaysSinceDate(c.Author.When)
		if daysAgo == outOfRange {
			return nil
		}

		commits[daysAgo+offset]++

		return nil
	})

	if err != nil {
		panic(err)
	}

	return commits
}


func processRepositories(email string) map[int]int {
	filePath := getDotFilePath()
	repos := parseFileLinesToSlice(filePath)
	daysInMap := daysInLastSixMonths

	commits := make(map[int]int, daysInMap+1)

	for i := daysInMap; i >= 0; i-- {
		commits[i] = 0
	}

	for _, path := range repos {
		commits = fillCommits(email, path, commits)
	}

	return commits
}


func stats(email string) {
	commits := processRepositories(email)
	printCommitStats(commits)
}


// Main


func main() {
	var folder string
	var email string

	flag.StringVar(&folder, "add", "", "add a new folder to scan for Git repositories")
	flag.StringVar(&email, "email", "your@email.com", "the email to scan")
	flag.Parse()

	if folder != "" {
		scan(folder)
		return
	}

	stats(email)
}
