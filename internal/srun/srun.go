package srun

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// Block 表示一个代码块。
type Block struct {
	Lang    string // 语言标记
	Content string // 代码内容
	Line    int    // 起始行号
}

// Parse 从 markdown 文本中提取围栏代码块。
func Parse(text string) []Block {
	var blocks []Block
	sc := bufio.NewScanner(strings.NewReader(text))
	var inBlock bool
	var lang string
	var startLine int
	var buf strings.Builder
	lineNo := 0

	for sc.Scan() {
		lineNo++
		line := sc.Text()
		trimmed := strings.TrimSpace(line)

		if !inBlock {
			// 看是不是围栏开头: ```lang
			if strings.HasPrefix(trimmed, "```") {
				inBlock = true
				lang = strings.TrimPrefix(trimmed, "```")
				startLine = lineNo
				buf.Reset()
			}
			continue
		}
		// 在代码块里，碰到 ``` 就结束
		if strings.HasPrefix(trimmed, "```") {
			blocks = append(blocks, Block{
				Lang:    strings.TrimSpace(lang),
				Content: strings.TrimRight(buf.String(), "\n"),
				Line:    startLine,
			})
			inBlock = false
			continue
		}
		buf.WriteString(line)
		buf.WriteByte('\n')
	}
	return blocks
}

// Runner 执行代码块。
type Runner struct {
	DryRun bool // DryRun=true 时只打印不执行
}

// Run 执行一个代码块。
func (r *Runner) Run(b Block) (string, error) {
	switch {
	case b.Lang == "sh" || b.Lang == "bash" || b.Lang == "shell":
		return r.runShell(b.Content)
	case b.Lang == "bat" || b.Lang == "cmd" || b.Lang == "powershell" || b.Lang == "pwsh":
		return r.runCmd(b.Content)
	case b.Lang == "go" && !r.DryRun:
		return r.runGo(b.Content)
	default:
		if r.DryRun {
			return fmt.Sprintf("跳过 %s 代码块（第 %d 行）", b.Lang, b.Line), nil
		}
		return fmt.Sprintf("不支持的语言: %s", b.Lang), nil
	}
}

func (r *Runner) runShell(content string) (string, error) {
	if r.DryRun {
		return content, nil
	}
	var sh string
	if runtime.GOOS == "windows" {
		sh = "bash"
	} else {
		sh = "sh"
	}
	cmd := exec.Command(sh, "-c", content)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func (r *Runner) runCmd(content string) (string, error) {
	if r.DryRun {
		return content, nil
	}
	var shell string
	if runtime.GOOS == "windows" {
		shell = "cmd"
	} else {
		return "", fmt.Errorf("bat/cmd 只能在 Windows 上跑")
	}
	cmd := exec.Command(shell, "/c", content)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func (r *Runner) runGo(content string) (string, error) {
	f, err := os.CreateTemp("", "srun_*.go")
	if err != nil {
		return "", err
	}
	defer os.Remove(f.Name())
	if _, err := f.WriteString(content); err != nil {
		f.Close()
		return "", err
	}
	f.Close()
	cmd := exec.Command("go", "run", f.Name())
	out, err := cmd.CombinedOutput()
	return string(out), err
}
