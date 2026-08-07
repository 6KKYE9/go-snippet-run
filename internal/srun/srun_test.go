package srun

import (
	"testing"
)

func TestParseCodeBlocks(t *testing.T) {
	md := `
# Title

Some text.

` + "```go" + `
fmt.Println("hello")
` + "```" + `

More text.

` + "```sh" + `
echo hello
` + "```" + `
`

	blocks := Parse(md)
	if len(blocks) != 2 {
		t.Fatalf("应有 2 个代码块，实际 %d", len(blocks))
	}
	if blocks[0].Lang != "go" {
		t.Fatalf("第一个块语言应为 go，实际 %s", blocks[0].Lang)
	}
	if blocks[1].Lang != "sh" {
		t.Fatalf("第二个块语言应为 sh")
	}
	if !contains(blocks[0].Content, `fmt.Println`) {
		t.Fatal("go 块内容不对")
	}
}

func TestParseNoBlocks(t *testing.T) {
	if got := Parse("just text"); len(got) != 0 {
		t.Fatal("纯文本不应有代码块")
	}
}

func TestRunnerDryRun(t *testing.T) {
	r := &Runner{DryRun: true}
	b := Block{Lang: "sh", Content: "echo hello", Line: 5}
	out, err := r.Run(b)
	if err != nil {
		t.Fatal(err)
	}
	if out != "echo hello" {
		t.Fatal("dry run 应输出原内容")
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && searchStr(s, sub)
}

func searchStr(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
