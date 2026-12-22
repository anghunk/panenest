// Package highlight 匹配终端默认样式文本中的关键词。
package highlight

import (
	"bytes"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type rule struct{ color, pattern string }

var palette = map[string]string{
	"red": "31", "green": "32", "yellow": "33", "blue": "34", "purple": "35", "cyan": "36", "orange": "38;5;208",
}

const status = `(?i)(?:\b(?:http(?:/\d(?:\.\d)?)?|status(?:_?code)?)|状态码)\s*[:=]?\s*`

var defaults = []rule{
	{"green", `^\d+\|[\w.-]+[ \t]*\|`},
	{"cyan", `(?i)\bport\s*[:=]?\s*\d{1,5}\b|端口[:=： ]*\d{1,5}\b`},
	{"cyan", `(?i)\b(?:https?|wss?|ftp|ssh)://[^\s<>"'，。]+|\b(?:\d{1,3}\.){3}\d{1,3}\b(?::\d{1,5})?|\b(?:[a-z0-9-]+\.)+(?:com|org|net|cn|dev|io|app|local|cloud|ai|co|edu|gov|me|xyz|tech|site)\b(?::\d{1,5})?|\blocalhost:\d+\b`},
	{"blue", `\b(?:\d{4}[-/]\d\d[-/]\d\d[ T]?)?\d\d:\d\d:\d\d(?:[.,]\d+)?(?:Z|[+-]\d\d:\d\d)?|\b\d{4}[-/]\d\d[-/]\d\d\b`},
	{"green", status + `2\d\d\b`}, {"blue", status + `3\d\d\b`}, {"yellow", status + `4\d\d\b`}, {"red", status + `5\d\d\b`},
	{"purple", `\b(?:GET|POST|PUT|PATCH|DELETE|OPTIONS|HEAD|CONNECT|TRACE)\b`},
	{"blue", `(?i)\b(?:v?\d+\.\d+\.\d+(?:[-+][\w.-]+)?|[a-f0-9]{7,40}|main|master|develop|(?:feature|fix|hotfix|release|codex)/[\w./-]+|branch [\w./-]+)\b`},
	{"cyan", `(?:[A-Za-z]:\\|~?/|\.\.?/|\b[\w.-]+/)[^\s|<>"'，。]+|\b[\w-]+\.[a-zA-Z][\w-]{0,9}\b`},
	{"red", `(?i)\b(?:errors?|fatal|panic|fail(?:ed|ure|ures)?|\w*exception|denied|refused|critical|crashed)\b|错误|失败|异常|拒绝|成功[=:：]否`},
	{"yellow", `(?i)\b(?:warn(?:ings?)?|deprecated|timeout|timed out|retry)\b|警告|超时|重试`},
	{"green", `(?i)\b(?:ok|success(?:ful(?:ly)?)?|passed|done|completed|ready)\b|成功|完成|就绪`},
	{"cyan", `(?i)\b(?:info|debug|trace)\b|信息|调试`},
	{"purple", `(?i)\b(?:pid\s*[:=]?\s*\d+|\d+(?:\.\d+)?\s*(?:%|[kmgt]?i?b\b|[munµ]?s\b|min\b|秒|毫秒))`},
	{"orange", `(?i)\b(?:true|false|null|nil|nan|undefined|0x[0-9a-f]+|\d+(?:\.\d+)?)\b`},
}

// Rules 编译后只读，可供多个会话共用。
type Rules struct {
	re     *regexp.Regexp
	colors []string
}

// Builtin 供未设置自定义规则的终端共享。
var Builtin = compileDefaults()

func compileDefaults() *Rules {
	r, err := Compile("")
	if err != nil {
		panic(err)
	}
	return r
}

// Compile 每行采用“颜色 关键词”或“颜色 /正则/”，相同起点按书写顺序优先。
func Compile(text string) (*Rules, error) {
	var custom []rule
	var groups []int
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		name, pattern, _ := strings.Cut(line, " ")
		pattern = strings.TrimSpace(pattern)
		code := palette[strings.ToLower(name)]
		if len(name) == 7 && name[0] == '#' {
			if n, err := strconv.ParseUint(name[1:], 16, 24); err == nil {
				code = fmt.Sprintf("38;2;%d;%d;%d", n>>16, n>>8&255, n&255)
			}
		}
		if code == "" || pattern == "" || len(pattern) > 512 || len(custom) >= 32 {
			return nil, fmt.Errorf("%d: invalid color or pattern (max 32 rules, 512 bytes each)", i+1)
		}
		if strings.HasPrefix(pattern, "/") && strings.HasSuffix(pattern, "/") && len(pattern) > 1 {
			pattern = pattern[1 : len(pattern)-1]
		} else {
			pattern = "(?i:" + regexp.QuoteMeta(pattern) + ")"
		}
		re, err := regexp.Compile(pattern)
		if err != nil {
			return nil, fmt.Errorf("%d: %w", i+1, err)
		}
		if re.MatchString("") || re.NumSubexp() > 8 {
			return nil, fmt.Errorf("%d: empty match or too many groups", i+1)
		}
		custom = append(custom, rule{code, pattern})
		groups = append(groups, re.NumSubexp())
	}
	var parts []string
	r := &Rules{}
	for i, v := range append(custom, defaults...) {
		code := v.color
		if c := palette[code]; c != "" {
			code = c
		}
		parts = append(parts, "("+v.pattern+")")
		r.colors = append(r.colors, "\x1b["+code+"m")
		if i < len(groups) {
			r.colors = append(r.colors, make([]string, groups[i])...)
		}
	}
	var err error
	r.re, err = regexp.Compile(strings.Join(parts, "|"))
	return r, err
}

// Write 将匹配区间写到 out，未变化的尾部留给调用者合并复制。
func (r *Rules) Write(out *bytes.Buffer, p []byte, start, end, last int) int {
	for _, m := range r.re.FindAllSubmatchIndex(p[start:end], -1) {
		if m[0] == m[1] {
			continue
		}
		out.Write(p[last : start+m[0]])
		for i, color := range r.colors {
			if m[2+i*2] >= 0 {
				out.WriteString(color)
				break
			}
		}
		last = start + m[1]
		out.Write(p[start+m[0] : last])
		out.WriteString("\x1b[39m")
	}
	return last
}
