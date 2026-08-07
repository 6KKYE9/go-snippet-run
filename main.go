package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"go-snippet-run/internal/srun"
)

func run() error {
	file := flag.String("f", "", "Markdown 文件")
	lang := flag.String("lang", "", "只运行指定语言的代码块")
	dryRun := flag.Bool("dry", false, "只打印不执行")
	flag.Parse()

	var text string
	if *file != "" {
		data, err := os.ReadFile(*file)
		if err != nil {
			return err
		}
		text = string(data)
	} else {
		data, err := os.ReadFile(os.Stdin.Name())
		if err != nil {
			return fmt.Errorf("请用 -f 指定文件或管道输入")
		}
		text = string(data)
	}

	blocks := srun.Parse(text)
	if len(blocks) == 0 {
		fmt.Println("没找到代码块")
		return nil
	}

	r := &srun.Runner{DryRun: *dryRun}
	for _, b := range blocks {
		if *lang != "" && !strings.EqualFold(b.Lang, *lang) {
			continue
		}
		fmt.Printf("--- 第 %d 行 %s ---\n", b.Line, b.Lang)
		out, err := r.Run(b)
		if err != nil {
			fmt.Fprintf(os.Stderr, "错误: %v\n", err)
		}
		fmt.Print(out)
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "错误:", err)
		os.Exit(1)
	}
}
