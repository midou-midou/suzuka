package cronops

import (
	"github.com/yetone/alma/server-go/internal/jsonx"
	"github.com/yetone/alma/server-go/internal/lazyre"
)

const noOutputWords = `(?:no output|nothing to report|无输出|無輸出|没有输出|沒有輸出|无内容|出力なし)`

var (
	noOutputBare         = lazyre.New("(?i)^[\\s\"'`*_“”「」『』]*" + noOutputWords + "[\\s\"'`*_“”「」『』。.]*$")
	noOutputTail         = lazyre.New("(?i)[(（]\\s*" + noOutputWords + "\\s*[)）][\\s\"'`*_“”「」『』。.]*$")
	noOutputBracketStray = lazyre.New("(?i)^[\\s\"'`*_“”「」『』]*[(（]\\s*" + noOutputWords + "[^()（）\\n]{0,16}[)）][\\s\"'`*_“”「」『』。.]*$")
	hbHead               = lazyre.New(`(?i)^HEARTBEAT_OK`)
	hbTail               = lazyre.New(`(?i)HEARTBEAT_OK\s*$`)
)

func isQuietRunReply(text string) bool {
	t := jsonx.TrimJS(text)
	if t == "" || noOutputBare.MatchString(t) || noOutputTail.MatchString(t) || noOutputBracketStray.MatchString(t) {
		return true
	}
	h := jsonx.TrimJS(collapseJSSpace(t))
	return hbHead.MatchString(h) || hbTail.MatchString(h)
}

func conversationFileNote(file, what string) string {
	return what + " is saved at " + file + " (Markdown, oldest first, latest at the end). It is context only: when the request refers back to something, read what you need of it yourself, e.g. `tail -n 80 '" + file + "'` or grep it. Other work and topics in it are not part of this task."
}
