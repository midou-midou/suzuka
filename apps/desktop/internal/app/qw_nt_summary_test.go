package app

import (
	"strings"
	"testing"

	"suzuka/apps/desktop/internal/api"
)

func TestQwNtSummarizeMarkdown(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "heading plus summary paragraph",
			in:   "## 修复完成\n\n已修复桌面端通知直接显示 Markdown 井号的问题，改为纯文本摘要展示。\n\n### 改动文件\n- `qw_nt_triggers.go`",
			want: "修复完成 — 已修复桌面端通知直接显示 Markdown 井号的问题，改为纯文本摘要展示。",
		},
		{
			name: "heading without space plus bullet list",
			in:   "###本次改动\n- 清理了通知中的 **Markdown** 标记\n- 优先提取最终回复摘要",
			want: "本次改动 — 清理了通知中的 Markdown 标记；优先提取最终回复摘要",
		},
		{
			name: "plain first paragraph preserved",
			in:   "Deployed.\n\nDetails follow.",
			want: "Deployed.",
		},
		{
			name: "inline markdown stripped without breaking identifiers or issue refs",
			in:   "Fixed **#123** in `qw_nt_triggers.go` for C# ([PR](https://example.com/1)) using _safe_ rules and 2 * 3 * 4.",
			want: "Fixed #123 in qw_nt_triggers.go for C# (PR) using safe rules and 2 * 3 * 4.",
		},
		{
			name: "colon lead-in joins following list",
			in:   "本次完成了两项优化：\n\n- 去掉了通知里的 Markdown 符号\n- 支持多步骤回复提取最终摘要",
			want: "本次完成了两项优化：去掉了通知里的 Markdown 符号；支持多步骤回复提取最终摘要",
		},
		{
			name: "leading fenced code block skipped for prose summary",
			in:   "```go\nfmt.Println(\"hi\")\n```\n\n已经添加了调试输出。",
			want: "已经添加了调试输出。",
		},
		{
			name: "code-only reply falls back to code text",
			in:   "```bash\ngo test ./...\n```",
			want: "go test ./...",
		},
		{
			name: "blockquote and horizontal rule cleaned",
			in:   "---\n> ## 结论\n> 已通过全部测试。",
			want: "结论 — 已通过全部测试。",
		},
		{
			name: "table divider skipped and row flattened",
			in:   "### 结果\n| 模块 | 状态 |\n| --- | --- |\n| 通知 | 通过 |",
			want: "结果 — 模块 · 状态",
		},
		{
			name: "overview with accidental markdown cleaned",
			in:   "## 修复完成：更新了 `qw_nt_triggers.go` 中的 **通知摘要**",
			want: "修复完成：更新了 qw_nt_triggers.go 中的 通知摘要",
		},
		{
			name: "heading only reply",
			in:   "# 构建成功 ###",
			want: "构建成功",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := qwNtSummarizeMarkdown(c.in)
			if got != c.want {
				t.Errorf("qwNtSummarizeMarkdown(%q)\n got: %q\nwant: %q", c.in, got, c.want)
			}
			if strings.Contains(got, "##") || strings.Contains(got, "**") || strings.Contains(got, "```") {
				t.Errorf("raw markdown leaked into summary: %q", got)
			}
		})
	}
}

func TestQwNtFinalReplyText(t *testing.T) {
	t.Run("prefers text after last tool call over pre-tool narration", func(t *testing.T) {
		parts := []api.Part{
			{Type: "step-start"},
			{Type: "text", Text: "好的，我先看一下通知相关的代码。"},
			{Type: "tool-read", ToolCallID: "call-1"},
			{Type: "tool-edit", ToolCallID: "call-2"},
			{Type: "step-start"},
			{Type: "text", Text: "## 修复完成\n\n已移除通知中的 Markdown 原生符号并展示回复摘要。"},
		}
		got := qwNtSummarizeMarkdown(qwNtFinalReplyText(parts))
		want := "修复完成 — 已移除通知中的 Markdown 原生符号并展示回复摘要。"
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("tool only turn returns empty", func(t *testing.T) {
		parts := []api.Part{
			{Type: "tool-bash", ToolCallID: "call-1"},
		}
		if got := qwNtFinalReplyText(parts); got != "" {
			t.Errorf("got %q, want empty", got)
		}
	})

	t.Run("falls back to last text part if tool call is last", func(t *testing.T) {
		parts := []api.Part{
			{Type: "text", Text: "先检查一下。"},
			{Type: "text", Text: "已完成清理。"},
			{Type: "tool-bash", ToolCallID: "call-1"},
		}
		if got := qwNtFinalReplyText(parts); got != "已完成清理。" {
			t.Errorf("got %q, want %q", got, "已完成清理。")
		}
	})
}
