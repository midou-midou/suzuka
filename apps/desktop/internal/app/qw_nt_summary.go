package app

import (
	"strings"
	"unicode"

	"suzuka/apps/desktop/internal/api"
	"suzuka/apps/desktop/internal/lazyre"
)

var (
	qwNtSpaces        = lazyre.New(`\s+`)
	qwNtHTMLTagRe     = lazyre.New(`(?is)<alma_notification>.*?</alma_notification>|<br\s*/?>`)
	qwNtHeadingRe     = lazyre.New(`^\s{0,3}(?:#{1,6}\s+|#{2,6}\s*)(.*?)(?:\s+#+\s*)?$`)
	qwNtHeadingOnlyRe = lazyre.New(`^\s{0,3}#{1,6}\s*$`)
	qwNtSetextRe      = lazyre.New(`^\s{0,3}(?:={3,}|-{3,})\s*$`)
	qwNtHRuleRe       = lazyre.New(`^\s{0,3}(?:[-*_]\s*){3,}$`)
	qwNtTableSepRe    = lazyre.New(`^\s*\|?(?:\s*:?-{2,}:?\s*\|)+\s*(?::?-{2,}:?\s*\|?)?\s*$`)
	qwNtBlockquoteRe  = lazyre.New(`^\s{0,3}(?:>\s*)+`)
	qwNtListItemRe    = lazyre.New(`^\s*(?:[-*+]|\d+[.)])\s+(?:\[[ xX]\]\s+)?`)
	qwNtImageRe       = lazyre.New(`!\[([^\]]*)\]\([^)]*\)`)
	qwNtLinkRe        = lazyre.New(`\[([^\]]+)\]\([^)]*\)`)
	qwNtRefLinkRe     = lazyre.New(`\[([^\]]+)\]\[[^\]]*\]`)
	qwNtInlineCodeRe  = lazyre.New("`+([^`\n]+)`+")
	qwNtBoldStarRe    = lazyre.New(`\*\*([^*\n]+?)\*\*`)
	qwNtStrikeRe      = lazyre.New(`~~([^~\n]+?)~~`)
	qwNtBoldUnderRe   = lazyre.New(`(^|[^A-Za-z0-9_])__([^_\n]+?)__([^A-Za-z0-9_]|$)`)
	qwNtItalicStarRe  = lazyre.New(`\*([^\s*](?:[^*\n]*?[^\s*])?)\*`)
	qwNtItalicUnderRe = lazyre.New(`(^|[^A-Za-z0-9_])_([^\s_](?:[^_\n]*?[^\s_])?)_([^A-Za-z0-9_]|$)`)
	qwNtEscapeRe      = lazyre.New("\\\\([#*_`\\[\\]()~>|\\\\-])")
)

type qwNtBlock struct {
	text      string
	isHeading bool
	isList    bool
}

func qwNtIsToolPart(p api.Part) bool {
	return strings.HasPrefix(p.Type, "tool-") || p.Type == "dynamic-tool" || p.ToolCallID != ""
}

// qwNtFinalReplyText extracts the final assistant prose from a message's parts:
// text parts emitted after the last tool call (skipping pre-tool narration like
// "Let me check..."), falling back to the last non-empty text part if no text
// follows the final tool call.
func qwNtFinalReplyText(parts []api.Part) string {
	lastTool := -1
	for i, p := range parts {
		if qwNtIsToolPart(p) {
			lastTool = i
		}
	}
	var after []string
	var lastText string
	for i, p := range parts {
		if p.Type != "text" {
			continue
		}
		t := strings.TrimSpace(p.Text)
		if t == "" {
			continue
		}
		lastText = t
		if i > lastTool {
			after = append(after, t)
		}
	}
	if len(after) > 0 {
		return strings.Join(after, "\n\n")
	}
	return lastText
}

// qwNtStripInlineMarkdown removes inline Markdown syntax from a single line
// while preserving code identifiers, file paths (e.g. foo_bar.go), and issue
// numbers (e.g. #123).
func qwNtStripInlineMarkdown(s string) string {
	if s == "" {
		return ""
	}
	s = qwNtHTMLTagRe.ReplaceAllString(s, " ")
	s = qwNtImageRe.ReplaceAllString(s, "$1")
	s = qwNtLinkRe.ReplaceAllString(s, "$1")
	s = qwNtRefLinkRe.ReplaceAllString(s, "$1")
	s = qwNtInlineCodeRe.ReplaceAllString(s, "$1")
	s = qwNtBoldStarRe.ReplaceAllString(s, "$1")
	s = qwNtStrikeRe.ReplaceAllString(s, "$1")
	for {
		next := qwNtBoldUnderRe.ReplaceAllString(s, "$1$2$3")
		if next == s {
			break
		}
		s = next
	}
	s = qwNtItalicStarRe.ReplaceAllString(s, "$1")
	for {
		next := qwNtItalicUnderRe.ReplaceAllString(s, "$1$2$3")
		if next == s {
			break
		}
		s = next
	}
	s = qwNtEscapeRe.ReplaceAllString(s, "$1")
	return strings.TrimSpace(qwNtSpaces.ReplaceAllString(s, " "))
}

func qwNtCleanTableRow(line string) string {
	t := strings.TrimSpace(line)
	if !strings.Contains(t, "|") {
		return ""
	}
	trimmed := strings.Trim(t, "|")
	rawCells := strings.Split(trimmed, "|")
	cells := make([]string, 0, len(rawCells))
	for _, cell := range rawCells {
		if c := qwNtStripInlineMarkdown(cell); c != "" {
			cells = append(cells, c)
		}
	}
	return strings.Join(cells, " · ")
}

func qwNtListSeparator(items []string) string {
	for _, it := range items {
		for _, r := range it {
			if unicode.Is(unicode.Han, r) || unicode.Is(unicode.Hiragana, r) || unicode.Is(unicode.Katakana, r) {
				return "；"
			}
		}
	}
	return "; "
}

func qwNtEndsWithColon(s string) bool {
	return strings.HasSuffix(s, ":") || strings.HasSuffix(s, "：")
}

// qwNtSummarizeMarkdown converts Markdown into a concise, plain-text summary
// suitable for desktop notifications:
//   - strips headings (#), emphasis (**/__/*/~~), inline code, links, quotes,
//     list markers, table dividers, and fenced code blocks;
//   - combines a leading heading or colon-terminated lead-in with the
//     following content block so the notification shows the actual summary
//     instead of a bare heading.
func qwNtSummarizeMarkdown(md string) string {
	md = qwNtHTMLTagRe.ReplaceAllString(md, " ")
	md = strings.TrimSpace(strings.ReplaceAll(md, "\r\n", "\n"))
	if md == "" {
		return ""
	}

	lines := strings.Split(md, "\n")
	var blocks []qwNtBlock
	var para []string
	var listItems []string
	var codeFallback []string
	fence := ""

	flushPara := func() {
		if len(para) == 0 {
			return
		}
		if t := strings.TrimSpace(strings.Join(para, " ")); t != "" {
			blocks = append(blocks, qwNtBlock{text: t})
		}
		para = para[:0]
	}
	flushList := func() {
		if len(listItems) == 0 {
			return
		}
		sep := qwNtListSeparator(listItems)
		if t := strings.TrimSpace(strings.Join(listItems, sep)); t != "" {
			blocks = append(blocks, qwNtBlock{text: t, isList: true})
		}
		listItems = listItems[:0]
	}

	for _, raw := range lines {
		if fence != "" {
			if mdFenceCloses(raw, fence) {
				fence = ""
			} else if t := strings.TrimSpace(raw); t != "" && len(codeFallback) < 3 {
				codeFallback = append(codeFallback, t)
			}
			continue
		}
		if f := mdFenceOpen(raw); f != "" {
			flushPara()
			flushList()
			fence = f
			continue
		}
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			flushPara()
			flushList()
			continue
		}
		// Setext heading underline (=== or --- directly after a 1-line paragraph).
		if qwNtSetextRe.MatchString(raw) && len(para) == 1 && len(listItems) == 0 {
			if t := strings.TrimSpace(para[0]); t != "" {
				blocks = append(blocks, qwNtBlock{text: t, isHeading: true})
			}
			para = para[:0]
			continue
		}
		if qwNtHRuleRe.MatchString(raw) || qwNtTableSepRe.MatchString(raw) || qwNtHeadingOnlyRe.MatchString(raw) {
			flushPara()
			flushList()
			continue
		}

		// Strip leading blockquote markers first so "> ## Title" or "> - item" works.
		line := qwNtBlockquoteRe.ReplaceAllString(raw, "")
		if strings.TrimSpace(line) == "" {
			flushPara()
			flushList()
			continue
		}

		// ATX heading (# ... ######).
		if m := qwNtHeadingRe.FindStringSubmatch(line); m != nil {
			flushPara()
			flushList()
			if h := qwNtStripInlineMarkdown(m[1]); h != "" {
				blocks = append(blocks, qwNtBlock{text: h, isHeading: true})
			}
			continue
		}

		// List item (-, *, +, 1., 1)).
		if qwNtListItemRe.MatchString(line) {
			flushPara()
			item := qwNtStripInlineMarkdown(qwNtListItemRe.ReplaceAllString(line, ""))
			if item != "" {
				listItems = append(listItems, item)
			}
			continue
		}

		// Markdown table row.
		if strings.HasPrefix(strings.TrimSpace(line), "|") || strings.Count(line, "|") >= 2 {
			flushPara()
			flushList()
			if row := qwNtCleanTableRow(line); row != "" {
				blocks = append(blocks, qwNtBlock{text: row})
			}
			continue
		}

		flushList()
		if cleaned := qwNtStripInlineMarkdown(line); cleaned != "" {
			para = append(para, cleaned)
		}
	}
	flushPara()
	flushList()

	if len(blocks) == 0 {
		if len(codeFallback) > 0 {
			return strings.TrimSpace(qwNtSpaces.ReplaceAllString(strings.Join(codeFallback, " "), " "))
		}
		return ""
	}

	first := blocks[0]
	if first.isHeading {
		// Combine a leading heading with the first non-heading body block.
		for i := 1; i < len(blocks); i++ {
			b := blocks[i]
			if b.isHeading {
				continue
			}
			body := b.text
			if qwNtEndsWithColon(body) && i+1 < len(blocks) && !blocks[i+1].isHeading {
				body = qwNtJoinColon(body, blocks[i+1].text)
			}
			if strings.HasPrefix(body, first.text) {
				return body
			}
			return first.text + " — " + body
		}
		return first.text
	}

	if qwNtEndsWithColon(first.text) && len(blocks) > 1 {
		next := blocks[1]
		if next.isHeading && len(blocks) > 2 {
			return qwNtJoinColon(first.text, next.text+" — "+blocks[2].text)
		}
		return qwNtJoinColon(first.text, next.text)
	}

	return first.text
}

func qwNtJoinColon(lead, body string) string {
	if strings.HasSuffix(lead, "：") {
		return lead + body
	}
	return lead + " " + body
}
