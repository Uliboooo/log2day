package main

import (
	"bufio"
	"fmt"

	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/generative-ai-go/genai"
	"golang.org/x/net/context"
	"google.golang.org/api/option"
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

func callLLM(prompt string) (*string, error) {
	ctx := context.Background()

	api := os.Getenv("GEMINI_API_KEY")
	if api == "" {
		os.Exit(1)
	}

	client, err := genai.NewClient(ctx, option.WithAPIKey(api))
	if err != nil {
		return nil, err
	}
	defer client.Close()

	model := client.GenerativeModel("gemini-2.5-flash")

	resp, err := model.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		return nil, err
	}

	if len(resp.Candidates) > 0 && resp.Candidates[0].Content != nil {
		res := fmt.Sprintf("%s", resp.Candidates[0].Content.Parts[0])
		return &res, nil
	} else {
		return nil, nil
	}
}

func main() {
	stopChan := make(chan struct{})

	now := time.Now()
	home, e := os.UserHomeDir()
	if e != nil {
		panic(e)
	}

	currentDir, e := os.Getwd()
	if e != nil {
		panic(e)
	}
	callerPath := currentDir + "/call_ai"

	if _, err := os.Stat(callerPath); err != nil {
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
	loadedHist := string(history)

	var logg Shellhistory

	sc := bufio.NewScanner(strings.NewReader(loadedHist))
	for sc.Scan() {
		line := sc.Text()
		re := regexp.MustCompile(`:(.*?):`)
		re2 := regexp.MustCompile(`;(.*?)$`)

		match := re.FindStringSubmatch(line)
		if len(match) <= 1 {
			continue
		}
		fM := strings.TrimSpace(match[1])
		i, e := strconv.ParseInt(fM, 10, 64)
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

	var logBuffer strings.Builder
	for _, entry := range log {
		logBuffer.WriteString(entry.entory.time.Format("01-02 15:04:05"))
		logBuffer.WriteString(" ")
		logBuffer.WriteString(entry.entory.cmd)
		if entry.count > 1 {
			fmt.Fprintf(&logBuffer, " (x%d)", entry.count)
		}
		logBuffer.WriteString("\n")
	}
	promltTmp :=
		`Below is a shell command history. Summarize the likely tasks done today. If unclear, make reasonable guesses and indicate the related commands.

		Command history:
%s

Output format (example):
- Task 1: short description (related command: xxx)
- Task 2: short description (related command: yyy)`
	prompt := fmt.Sprintf(promltTmp, logBuffer.String())
	// prompt := fmt.Sprintf(promlt_tmp, logg)

	count := int(float64(utf8.RuneCountInString(prompt)) / 1.8)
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

	call, err := callLLM(prompt)
	if err != nil {
		fmt.Printf("error: %v", err)
		os.Exit(1)
	}

	close(stopChan)
	fmt.Printf("%s", *call)
}
