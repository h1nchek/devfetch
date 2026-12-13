package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const Version = "1.1.0"

// Theme defines a complete terminal color palette
type Theme struct {
	Primary   string
	Secondary string
	Text      string
	Muted     string
	BarColors []string
	Palette   []string
}

var themes = map[string]Theme{
	"catppuccin": {
		Primary:   "\033[38;2;203;166;247m",
		Secondary: "\033[38;2;137;180;250m",
		Text:      "\033[38;2;205;214;244m",
		Muted:     "\033[38;2;108;112;134m",
		BarColors: []string{
			"\033[38;2;203;166;247m",
			"\033[38;2;137;180;250m",
			"\033[38;2;166;227;161m",
			"\033[38;2;249;226;175m",
			"\033[38;2;243;139;168m",
		},
		Palette: []string{
			"\033[38;2;243;139;168m",
			"\033[38;2;250;179;135m",
			"\033[38;2;249;226;175m",
			"\033[38;2;166;227;161m",
			"\033[38;2;137;220;235m",
			"\033[38;2;203;166;247m",
		},
	},
	"tokyo-night": {
		Primary:   "\033[38;2;122;162;247m",
		Secondary: "\033[38;2;187;154;247m",
		Text:      "\033[38;2;192;202;245m",
		Muted:     "\033[38;2;86;95;137m",
		BarColors: []string{
			"\033[38;2;122;162;247m",
			"\033[38;2;187;154;247m",
			"\033[38;2;158;206;106m",
			"\033[38;2;224;175;104m",
			"\033[38;2;247;118;142m",
		},
		Palette: []string{
			"\033[38;2;247;118;142m",
			"\033[38;2;255;158;100m",
			"\033[38;2;224;175;104m",
			"\033[38;2;158;206;106m",
			"\033[38;2;125;207;255m",
			"\033[38;2;187;154;247m",
		},
	},
	"gruvbox": {
		Primary:   "\033[38;2;254;128;25m",
		Secondary: "\033[38;2;250;189;47m",
		Text:      "\033[38;2;235;219;178m",
		Muted:     "\033[38;2;146;131;116m",
		BarColors: []string{
			"\033[38;2;254;128;25m",
			"\033[38;2;184;187;38m",
			"\033[38;2;131;165;152m",
			"\033[38;2;250;189;47m",
			"\033[38;2;211;134;155m",
		},
		Palette: []string{
			"\033[38;2;251;73;52m",
			"\033[38;2;254;128;25m",
			"\033[38;2;250;189;47m",
			"\033[38;2;184;187;38m",
			"\033[38;2;131;165;152m",
			"\033[38;2;211;134;155m",
		},
	},
	"dracula": {
		Primary:   "\033[38;2;255;121;198m",
		Secondary: "\033[38;2;189;147;249m",
		Text:      "\033[38;2;248;248;242m",
		Muted:     "\033[38;2;98;114;164m",
		BarColors: []string{
			"\033[38;2;255;121;198m",
			"\033[38;2;139;233;253m",
			"\033[38;2;80;250;123m",
			"\033[38;2;241;250;140m",
			"\033[38;2;189;147;249m",
		},
		Palette: []string{
			"\033[38;2;255;85;85m",
			"\033[38;2;255;184;108m",
			"\033[38;2;241;250;140m",
			"\033[38;2;80;250;123m",
			"\033[38;2;139;233;253m",
			"\033[38;2;189;147;249m",
		},
	},
	"nord": {
		Primary:   "\033[38;2;136;192;208m",
		Secondary: "\033[38;2;129;161;193m",
		Text:      "\033[38;2;236;239;244m",
		Muted:     "\033[38;2;76;86;106m",
		BarColors: []string{
			"\033[38;2;136;192;208m",
			"\033[38;2;129;161;193m",
			"\033[38;2;163;190;140m",
			"\033[38;2;235;203;139m",
			"\033[38;2;180;142;173m",
		},
		Palette: []string{
			"\033[38;2;191;97;106m",
			"\033[38;2;208;135;112m",
			"\033[38;2;235;203;139m",
			"\033[38;2;163;190;140m",
			"\033[38;2;136;192;208m",
			"\033[38;2;180;142;173m",
		},
	},
}

const (
	Bold  = "\033[1m"
	Reset = "\033[0m"
	White = "\033[97m"
)

type Config struct {
	Language       string            `json:"language"`
	Theme          string            `json:"theme"`
	ArtStyle       string            `json:"art_style"`
	ShowBar        bool              `json:"show_lang_bar"`
	ShowTopFile    bool              `json:"show_top_file"`
	ShowGit        bool              `json:"show_git"`
	ShowChronotype bool              `json:"show_chronotype"`
	ShowTodos      bool              `json:"show_todos"`
	ShowPalette    bool              `json:"show_palette"`
	CustomArt      []string          `json:"custom_art"`
	IgnoreDirs     []string          `json:"ignore_dirs"`
	Extensions     map[string]string `json:"extensions"`
}

func defaultConfig() Config {
	return Config{
		Language:       "ru",
		Theme:          "catppuccin",
		ArtStyle:       "auto",
		ShowBar:        true,
		ShowTopFile:    true,
		ShowGit:        true,
		ShowChronotype: true,
		ShowTodos:      true,
		ShowPalette:    true,
		CustomArt:      make([]string, 0),
		IgnoreDirs:     []string{".git", "node_modules", "venv", ".venv", "target", "vendor", "__pycache__", "dist", "build", ".idea", ".vscode", ".next", "out"},
		Extensions: map[string]string{
			".go":    "Go",
			".py":    "Python",
			".rs":    "Rust",
			".js":    "JavaScript",
			".ts":    "TypeScript",
			".tsx":   "TypeScript",
			".jsx":   "JavaScript",
			".cpp":   "C++",
			".cc":    "C++",
			".c":     "C",
			".h":     "C/C++",
			".hpp":   "C++",
			".java":  "Java",
			".kt":    "Kotlin",
			".cs":    "C#",
			".html":  "HTML",
			".css":   "CSS",
			".scss":  "CSS",
			".sh":    "Shell",
			".zsh":   "Shell",
			".lua":   "Lua",
			".zig":   "Zig",
			".rb":    "Ruby",
			".php":   "PHP",
			".swift": "Swift",
			".dart":  "Dart",
			".sql":   "SQL",
		},
	}
}

func loadConfig() (Config, string) {
	cfgDir, err := os.UserConfigDir()
	if err != nil {
		return defaultConfig(), ""
	}
	appDir := filepath.Join(cfgDir, "devfetch")
	cfgPath := filepath.Join(appDir, "config.json")

	if _, err := os.Stat(cfgPath); os.IsNotExist(err) {
		_ = os.MkdirAll(appDir, 0755)
		cfg := defaultConfig()
		data, _ := json.MarshalIndent(cfg, "", "  ")
		_ = os.WriteFile(cfgPath, data, 0644)
		return cfg, cfgPath
	}

	data, err := os.ReadFile(cfgPath)
	if err != nil {
		return defaultConfig(), cfgPath
	}
	cfg := defaultConfig()
	if err := json.Unmarshal(data, &cfg); err != nil {
		return defaultConfig(), cfgPath
	}
	return cfg, cfgPath
}

// High-detail ASCII arts (using raw backticks to avoid any escape errors)
func getArt(lang string, t Theme) []string {
	c1 := t.Primary
	c2 := t.Secondary
	m := t.Muted
	w := White
	r := Reset

	switch lang {
	case "Go":
		return []string{
			c1 + `       ,_---~~~~~----._   ` + r,
			c1 + `    _,,_,*^____      _____` + r,
			c1 + `   / __/ /'     ^.  /     \ ` + r,
			c1 + `  |  |  |   ` + w + `o` + c1 + `    | |   ` + w + `o` + c1 + `   |` + r,
			c1 + `   \  \  \      /   \     / ` + r,
			c1 + `    ~-^--` + `----'     ` + `----'  ` + r,
			c1 + `       |    ` + c2 + `(  __  )` + c1 + `    |   ` + r,
			c1 + `       |     ` + w + `||  ||` + c1 + `     |   ` + r,
			c1 + `      /|     ----'     |\   ` + r,
			c1 + `     (_|   ` + m + `GO LANG v1` + c1 + `   |_) ` + r,
			c1 + `       ---'        ---'     ` + r,
		}
	case "Python":
		return []string{
			c2 + `         .-----------.       ` + r,
			c2 + `        /   ` + w + `O` + c2 + `         |      ` + r,
			c2 + `       |     .--------'      ` + r,
			c2 + `       |    |    ` + c1 + `.------.    ` + r,
			c2 + `       '----'   ` + c1 + `|        |   ` + r,
			c1 + `         .------'        |   ` + r,
			c1 + `        |         ` + w + `O` + c1 + `     /    ` + r,
			c1 + `         -------------'      ` + r,
			`                             `,
			m + `         PYTHONIC POWER      ` + r,
			`                             `,
		}
	case "Rust":
		return []string{
			c1 + `        _~^~^~^~^~^~_        ` + r,
			c1 + `      /   ` + w + `(o)    (o)` + c1 + `   \     ` + r,
			c1 + `    <|       \__/       |>   ` + r,
			c1 + `    <|    .--------.    |>   ` + r,
			c1 + `      \   --------'   /      ` + r,
			c1 + `      / /    /  \    \ \     ` + r,
			c1 + `     (_/    (_/\_)    \_)    ` + r,
			`                             `,
			m + `        FEARLESS RUST        ` + r,
			`                             `,
			`                             `,
		}
	case "C++", "C", "C/C++":
		return []string{
			c2 + `          .--------.         ` + r,
			c2 + `        /            \       ` + r,
			c2 + `       |    ` + c1 + `.----.` + c2 + `    |      ` + r,
			c2 + `       |   ` + c1 + `/      \` + c2 + `   | ` + w + `+++` + c2 + `  ` + r,
			c2 + `       |   ` + c1 + `\      /` + c2 + `   | ` + w + `+++` + c2 + `  ` + r,
			c2 + `       |    ` + c1 + `----'` + c2 + `    |       ` + r,
			c2 + `        \            /       ` + r,
			c2 + `          --------'          ` + r,
			`                             `,
			m + `        ZERO OVERHEAD        ` + r,
			`                             `,
		}
	case "JavaScript", "TypeScript":
		return []string{
			c1 + `      .----------------.     ` + r,
			c1 + `      |                |     ` + r,
			c1 + `      |                |     ` + r,
			c1 + `      |      ` + w + `JS / TS` + c1 + `   |     ` + r,
			c1 + `      |                |     ` + r,
			c1 + `      |        ` + c2 + `ASYNC` + c1 + `   |     ` + r,
			c1 + `      |                |     ` + r,
			c1 + `      ----------------'      ` + r,
			`                             `,
			m + `        WEB ECOSYSTEM        ` + r,
			`                             `,
		}
	case "Lua":
		return []string{
			c2 + `          .--------.         ` + r,
			c2 + `        /        ` + w + `o` + c2 + `   \       ` + r,
			c2 + `       |              |      ` + r,
			c2 + `       |     ` + c1 + `LUA` + c2 + `      |   ` + w + `*` + c2 + `  ` + r,
			c2 + `       |              |      ` + r,
			c2 + `        \            /       ` + r,
			c2 + `          --------'          ` + r,
			`                             `,
			m + `         FAST & LIGHT        ` + r,
			`                             `,
			`                             `,
		}
	default:
		return []string{
			c1 + `      .----------------.     ` + r,
			c1 + `     /  ` + m + `▄▄▄▄▄▄▄▄▄▄▄▄▄▄` + c1 + `  \    ` + r,
			c1 + `    |  ` + m + `█ ` + w + `>_ devfetch  ` + m + `█` + c1 + `  |   ` + r,
			c1 + `    |  ` + m + `█              █` + c1 + `  |   ` + r,
			c1 + `    |  ` + m + `█   ` + c2 + `READY...` + m + `   █` + c1 + `  |   ` + r,
			c1 + `    |  ` + m + `▀▀▀▀▀▀▀▀▀▀▀▀▀▀` + c1 + `  |   ` + r,
			c1 + `     \________________/    ` + r,
			c1 + `       _[__________]_      ` + r,
			c1 + `      /______________/     ` + r,
			`                             `,
			`                             `,
		}
	}
}

func getLangIcon(lang string) string {
	icons := map[string]string{
		"Go": "\ue627", "Python": "\ue606", "Rust": "\ue7a8", "JavaScript": "\ue74e",
		"TypeScript": "\ue628", "C++": "\ue61d", "C": "\ue61e", "C/C++": "\uf0fd",
		"Java": "\ue738", "Kotlin": "\ue634", "HTML": "\ue736", "CSS": "\ue749",
		"Shell": "\ue795", "Lua": "\ue620", "Zig": "\ue6a9", "C#": "\uf81a",
		"Ruby": "\ue739", "PHP": "\ue73d", "Swift": "\ue755", "Dart": "\ue798",
		"SQL": "\uf1c0",
	}
	if ic, ok := icons[lang]; ok {
		return ic
	}
	return "\uf121"
}

type fileResult struct {
	path  string
	lang  string
	lines int
	todos int
}

var ansiRegex = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func visibleLen(s string) int {
	clean := ansiRegex.ReplaceAllString(s, "")
	return len([]rune(clean))
}

func scanFast(rootDir string, cfg Config) (map[string]int, int, int, int, fileResult) {
	ignoreMap := make(map[string]bool)
	for _, d := range cfg.IgnoreDirs {
		ignoreMap[d] = true
	}

	paths := make(chan string, 512)
	results := make(chan fileResult, 512)

	var wg sync.WaitGroup
	workers := runtime.NumCPU()

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			buf := make([]byte, 32*1024)
			nlBytes := []byte{'\n'}

			for p := range paths {
				ext := strings.ToLower(filepath.Ext(p))
				lang, ok := cfg.Extensions[ext]
				if !ok {
					continue
				}

				f, err := os.Open(p)
				if err != nil {
					continue
				}

				lines := 0
				todos := 0
				firstChunk := true

				for {
					n, err := f.Read(buf)
					if n > 0 {
						chunk := buf[:n]
						if firstChunk {
							firstChunk = false
							if bytes.IndexByte(chunk, 0) != -1 {
								break
							}
						}
						lines += bytes.Count(chunk, nlBytes)

						if cfg.ShowTodos {
							if bytes.Contains(chunk, []byte("// TODO")) || bytes.Contains(chunk, []byte("//TODO")) ||
								bytes.Contains(chunk, []byte("# TODO")) || bytes.Contains(chunk, []byte("#TODO")) ||
								bytes.Contains(chunk, []byte("// FIXME")) || bytes.Contains(chunk, []byte("# FIXME")) {
								todos++
							}
						}
					}
					if err == io.EOF || err != nil {
						break
					}
				}
				_ = f.Close()
				if lines > 0 {
					results <- fileResult{path: filepath.Base(p), lang: lang, lines: lines + 1, todos: todos}
				}
			}
		}()
	}

	go func() {
		_ = filepath.WalkDir(rootDir, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if d.IsDir() {
				if ignoreMap[d.Name()] {
					return filepath.SkipDir
				}
				return nil
			}
			paths <- path
			return nil
		})
		close(paths)
		wg.Wait()
		close(results)
	}()

	langLines := make(map[string]int)
	totalLines := 0
	totalTodos := 0
	fileCount := 0
	var largest fileResult

	for res := range results {
		langLines[res.lang] += res.lines
		totalLines += res.lines
		totalTodos += res.todos
		fileCount++
		if res.lines > largest.lines {
			largest = res
		}
	}

	return langLines, totalLines, totalTodos, fileCount, largest
}

func runGit(dir string, args ...string) string {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func getChronotype(dir string, isRu bool, t Theme) string {
	rawDates := runGit(dir, "log", "--format=%ad", "--date=format:%H")
	if rawDates == "" {
		if isRu {
			return "\U000f00ad  Нет истории коммитов"
		}
		return "\U000f00ad  No commit history"
	}

	counts := make([]int, 4)
	lines := strings.Split(rawDates, "\n")
	valid := 0
	for _, line := range lines {
		h, err := strconv.Atoi(strings.TrimSpace(line))
		if err != nil {
			continue
		}
		valid++
		switch {
		case h >= 5 && h < 11:
			counts[0]++
		case h >= 11 && h < 18:
			counts[1]++
		case h >= 18 && h < 22:
			counts[2]++
		default:
			counts[3]++
		}
	}

	if valid == 0 {
		return "N/A"
	}

	maxIdx := 0
	maxVal := counts[0]
	for i := 1; i < 4; i++ {
		if counts[i] > maxVal {
			maxVal = counts[i]
			maxIdx = i
		}
	}

	bars := []string{" ", "▂", "▃", "▄", "▅", "▆", "▇", "█"}
	var spark strings.Builder
	for _, c := range counts {
		idx := 0
		if maxVal > 0 {
			idx = (c * 7) / maxVal
		}
		spark.WriteString(bars[idx])
	}

	percent := (maxVal * 100) / valid
	var labels []string
	if isRu {
		labels = []string{
			"\U000f059c  Жаворонок",
			"\U000f0599  Дневной кодер",
			"\U000f059b  Вечерний чилл",
			"\U000f0f65  Ночная сова",
		}
	} else {
		labels = []string{
			"\U000f059c  Early Bird",
			"\U000f0599  Day Coder",
			"\U000f059b  Evening Chill",
			"\U000f0f65  Night Owl",
		}
	}

	return fmt.Sprintf("%s%s%s (%d%%) %s[%s]%s", t.Text, labels[maxIdx], Reset, percent, t.Muted, spark.String(), Reset)
}

type langStat struct {
	Name  string
	Lines int
}

func buildLangBar(stats []langStat, total int, t Theme) string {
	if total == 0 || len(stats) == 0 {
		return ""
	}
	width := 30
	var bar strings.Builder

	used := 0
	for i, s := range stats {
		if i >= 5 {
			break
		}
		w := (s.Lines * width) / total
		if w == 0 && s.Lines > 0 {
			w = 1
		}
		if used+w > width {
			w = width - used
		}
		bar.WriteString(t.BarColors[i%len(t.BarColors)] + strings.Repeat("━", w))
		used += w
	}
	if used < width {
		bar.WriteString(t.Muted + strings.Repeat("━", width-used))
	}
	bar.WriteString(Reset)
	return bar.String()
}

func formatNum(n int) string {
	s := strconv.Itoa(n)
	if len(s) <= 3 {
		return s
	}
	var res []string
	for len(s) > 3 {
		res = append([]string{s[len(s)-3:]}, res...)
		s = s[:len(s)-3]
	}
	res = append([]string{s}, res...)
	return strings.Join(res, " ")
}

func main() {
	start := time.Now()
	cfg, cfgPath := loadConfig()

	targetDir := "."
	for i := 1; i < len(os.Args); i++ {
		arg := os.Args[i]
		switch arg {
		case "-v", "--version":
			fmt.Printf("devfetch v%s\n", Version)
			return
		case "-c", "--config":
			fmt.Println(cfgPath)
			return
		case "--reset-config":
			_ = os.Remove(cfgPath)
			_, newPath := loadConfig()
			fmt.Printf("Config reset: %s\n", newPath)
			return
		case "-h", "--help":
			fmt.Println("devfetch — fast, themed developer & project dashboard")
			fmt.Println("Usage: devfetch [path] [--version | --config | --reset-config | --help]")
			fmt.Println("Themes: catppuccin, tokyo-night, gruvbox, dracula, nord")
			return
		default:
			if !strings.HasPrefix(arg, "-") {
				targetDir = arg
			}
		}
	}

	absDir, err := filepath.Abs(targetDir)
	if err != nil {
		absDir = targetDir
	}

	theme, ok := themes[strings.ToLower(cfg.Theme)]
	if !ok {
		theme = themes["catppuccin"]
	}

	isRu := strings.ToLower(cfg.Language) == "ru"

	langLines, totalLines, totalTodos, fileCount, largestFile := scanFast(absDir, cfg)

	var stats []langStat
	for k, v := range langLines {
		stats = append(stats, langStat{k, v})
	}
	sort.Slice(stats, func(i, j int) bool {
		return stats[i].Lines > stats[j].Lines
	})

	topLang := "Unknown"
	var topStrs []string
	if len(stats) > 0 {
		topLang = stats[0].Name
		for i := 0; i < len(stats) && i < 3; i++ {
			pct := (stats[i].Lines * 100) / totalLines
			if pct == 0 {
				pct = 1
			}
			topStrs = append(topStrs, fmt.Sprintf("%s%s %s%s %s%d%%%s",
				theme.Secondary, getLangIcon(stats[i].Name), theme.Text, stats[i].Name, theme.Muted, pct, Reset))
		}
	} else {
		if isRu {
			topStrs = append(topStrs, theme.Muted+"Нет файлов кода"+Reset)
		} else {
			topStrs = append(topStrs, theme.Muted+"No code files"+Reset)
		}
	}

	artLang := topLang
	if cfg.ArtStyle != "" && strings.ToLower(cfg.ArtStyle) != "auto" {
		artLang = cfg.ArtStyle
	}

	var art []string
	if len(cfg.CustomArt) > 0 {
		art = cfg.CustomArt
	} else {
		art = getArt(artLang, theme)
	}

	folder := filepath.Base(absDir)
	elapsed := time.Since(start).Milliseconds()

	lStack, lLines, lTopFile, lTodos, lGit, lRhythm := "Stack:", "Lines:", "Largest:", "Debt:", "Git:", "Rhythm:"
	if isRu {
		lStack, lLines, lTopFile, lTodos, lGit, lRhythm = "Стек:", "Строк:", "Топ файл:", "Долги:", "Git:", "Ритм:"
	}

	info := []string{
		fmt.Sprintf("%s%s\uf07b  %s%s  %s(%d files · %dms)%s", Bold, theme.Primary, folder, Reset, theme.Muted, fileCount, elapsed, Reset),
		theme.Primary + "──────────────────────────────────────────" + Reset,
		fmt.Sprintf("%s%s\uf121  %-9s%s %s", Bold, theme.Primary, lStack, Reset, strings.Join(topStrs, "  ")),
	}

	if cfg.ShowBar && totalLines > 0 {
		info = append(info, fmt.Sprintf("              %s", buildLangBar(stats, totalLines, theme)))
	}

	info = append(info, fmt.Sprintf("%s%s\U000f0219  %-9s%s %s%s%s", Bold, theme.Primary, lLines, Reset, theme.Text, formatNum(totalLines), Reset))

	if cfg.ShowTopFile && largestFile.lines > 0 {
		info = append(info, fmt.Sprintf("%s%s\uf15b  %-9s%s %s%s %s(%s)%s",
			Bold, theme.Primary, lTopFile, Reset, theme.Text, largestFile.path, theme.Muted, formatNum(largestFile.lines), Reset))
	}

	if cfg.ShowTodos {
		todoText := fmt.Sprintf("%d TODO/FIXME", totalTodos)
		if totalTodos == 0 {
			if isRu {
				todoText = "Чисто (0)"
			} else {
				todoText = "Clean (0)"
			}
		}
		info = append(info, fmt.Sprintf("%s%s\uf00c  %-9s%s %s%s%s", Bold, theme.Primary, lTodos, Reset, theme.Text, todoText, Reset))
	}

	if cfg.ShowGit {
		branch := runGit(absDir, "rev-parse", "--abbrev-ref", "HEAD")
		commits := runGit(absDir, "rev-list", "--count", "HEAD")
		status := runGit(absDir, "status", "--porcelain")
		if branch != "" {
			stateBadge := theme.Secondary + "✓" + Reset
			if status != "" {
				dirty := len(strings.Split(status, "\n"))
				stateBadge = fmt.Sprintf("%s~%d%s", theme.Primary, dirty, Reset)
			}
			info = append(info, fmt.Sprintf("%s%s\ue725  %-9s%s %s%s %s(%s commits · %s%s)%s",
				Bold, theme.Primary, lGit, Reset, theme.Text, branch, theme.Muted, commits, stateBadge, theme.Muted, Reset))
		}
	}

	if cfg.ShowChronotype {
		info = append(info, fmt.Sprintf("%s%s\U000f0954  %-9s%s %s", Bold, theme.Primary, lRhythm, Reset, getChronotype(absDir, isRu, theme)))
	}

	if cfg.ShowPalette {
		var pal strings.Builder
		pal.WriteString("              ")
		for _, c := range theme.Palette {
			pal.WriteString(c + "\uf111 ")
		}
		pal.WriteString(Reset)
		info = append(info, "")
		info = append(info, pal.String())
	}

	artWidth := 29
	for _, line := range art {
		w := visibleLen(line)
		if w > artWidth {
			artWidth = w
		}
	}

	maxLines := len(art)
	if len(info) > maxLines {
		maxLines = len(info)
	}
	artOffset := (maxLines - len(art)) / 2
	infoOffset := (maxLines - len(info)) / 2

	fmt.Println()
	for i := 0; i < maxLines; i++ {
		left := strings.Repeat(" ", artWidth)
		if i >= artOffset && i-artOffset < len(art) {
			rawArt := art[i-artOffset]
			pad := artWidth - visibleLen(rawArt)
			if pad < 0 {
				pad = 0
			}
			left = rawArt + strings.Repeat(" ", pad)
		}

		right := ""
		if i >= infoOffset && i-infoOffset < len(info) {
			right = info[i-infoOffset]
		}
		fmt.Printf("  %s   %s\n", left, right)
	}
	fmt.Println()
}
