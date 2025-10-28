package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

type ShellEntroy struct {
	cmd  string
	time time.Time
}

type Shellhistory []ShellEntroy

type Shellog struct {
	entory ShellEntroy
	count  int
}

func comparess(history Shellhistory) []Shellog {
	var loglog []Shellog
	for _, v := range history {
		found := false
		for i, vv := range loglog {
			if v.cmd == vv.entory.cmd && within30Min(v.time, vv.entory.time) {
				loglog[i].count += 1
				loglog[i].entory.time = v.time
				found = true
				break
			}
		}
		if !found {
			// 新しい要素として追加
			loglog = append(loglog, Shellog{
				entory: v,
				count:  1,
			})
		}
	}
	return loglog
}

func within30Min(a, b time.Time) bool {
	diff := a.Sub(b)
	if diff < 0 {
		diff = -diff // 絶対値
	}
	return diff <= 30*time.Minute
}

func sameDate(t1, t2 time.Time) bool {
	return t1.Year() == t2.Year() &&
		t1.Month() == t2.Month() &&
		t1.Day() == t2.Day()
}

func spinner(delay time.Duration, stopChan chan struct{}) {
	frames := []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
	for {
		for _, r := range frames {
			select {
			case <-stopChan:
				fmt.Print("\r")
				fmt.Println()
				return
			default:
				fmt.Printf("\r%s Processing...", r)
				time.Sleep(delay)
			}
		}
	}
}

func main() {
	stopChan := make(chan struct{})

	now := time.Now()
	home, e := os.UserHomeDir()
	if e != nil {
		panic(e)
	}

	current_dir, e := os.Getwd()
	if e != nil {
		panic(e)
	}
	caller_path := current_dir + "/call_ai"

	if _, err := os.Stat(caller_path); err != nil {
		if os.IsNotExist(err) {
			panic("exe not found")
		} else {
			panic(err)
		}
	}

	path := home + "/.zsh_history"
	// path := current_dir + "/log.txt"
	history, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	loaded_hist := string(history)

	var logg Shellhistory

	sc := bufio.NewScanner(strings.NewReader(loaded_hist))
	for sc.Scan() {
		line := sc.Text()
		re := regexp.MustCompile(`:(.*?):`)
		re2 := regexp.MustCompile(`;(.*?)$`)

		match := re.FindStringSubmatch(line)
		if len(match) <= 1 {
			continue
		}
		f_m := strings.TrimSpace(match[1])
		i, e := strconv.ParseInt(f_m, 10, 64)
		if e != nil {
			panic(e)
		}
		t := time.Unix(i, 0)

		if !sameDate(t, now) {
			continue
		}
		cmd := re2.FindStringSubmatch(line)
		if len(cmd) <= 1 {
			continue
		}
		logg = append(logg, ShellEntroy{cmd[1], t})
	}

	log := comparess(logg)

	var log_buffer strings.Builder
	for _, entry := range log {
		log_buffer.WriteString(entry.entory.time.Format("01-02 15:04:05"))
		log_buffer.WriteString(" ")
		log_buffer.WriteString(entry.entory.cmd)
		if entry.count > 1 {
			log_buffer.WriteString(fmt.Sprintf(" (x%d)", entry.count))
		}
		log_buffer.WriteString("\n")
	}
	// fmt.Println(log_buffer.String())

	// f, err := os.Create(current_dir + "/log-oct27.txt")
	// f.WriteString(log_buffer.String())

	promlt_tmp :=
		`Below is a shell command history. Summarize the likely tasks done today. If unclear, make reasonable guesses and indicate the related commands.

		Command history:
%s

Output format (example):
- Task 1: short description (related command: xxx)
- Task 2: short description (related command: yyy)`
	prompt := fmt.Sprintf(promlt_tmp, log_buffer.String())
	// prompt := fmt.Sprintf(promlt_tmp, logg)

	coun_t := utf8.RuneCountInString(prompt)
	count := int(float64(coun_t) / 1.8)
	if count > 5000 {
		reader := bufio.NewReader(os.Stdin)
		fmt.Print("history size is too many. Continue?(y/n)")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(strings.ToLower(input))
		if input == "n" {
			fmt.Fprintln(os.Stderr, "cancel")
			os.Exit(1)
		}
	}

	go spinner(100*time.Millisecond, stopChan)
	call := exec.Command(caller_path, prompt)
	output, err := call.CombinedOutput()

	close(stopChan)

	if err != nil {
		fmt.Println()
		panic(err)
	}
	fmt.Println(string(output))
}
