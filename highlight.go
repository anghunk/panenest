package main

import (
	"bytes"
	"unicode/utf8"

	"panenest/internal/highlight"
)

// keywordHighlighter 只处理 MyGo Mirror 的默认样式文本。
// 大帧可能拆包，跨包保留控制序列状态，避免改写标题、剪贴板和图片。
type keywordHighlighter struct {
	rules       *highlight.Rules
	mode        byte
	csi         []byte
	alt, styled bool
}

func (h *keywordHighlighter) filter(p []byte) []byte {
	var out bytes.Buffer
	last := 0
	for i := 0; i < len(p); {
		b := p[i]
		i++
		switch h.mode {
		case 0:
			if b == 0x1b {
				h.mode = 'E'
				continue
			}
			end := bytes.IndexByte(p[i:], 0x1b)
			if end < 0 {
				end = len(p)
			} else {
				end += i
			}
			start := i - 1
			i = end
			if h.alt || h.styled || !utf8.Valid(p[start:end]) {
				continue
			}
			rules := h.rules
			if rules == nil {
				rules = highlight.Builtin
			}
			last = rules.Write(&out, p, start, end, last)
		case 'E':
			switch b {
			case '[':
				h.mode = '['
				h.csi = h.csi[:0]
			case ']', '_', 'P', '^', 'X':
				h.mode = 'S'
			default:
				h.mode = 0
			}
		case 'S':
			if b == 7 {
				h.mode = 0
			} else if b == 0x1b {
				h.mode = 'T'
			}
		case 'T':
			if b == '\\' {
				h.mode = 0
			} else {
				h.mode = 'S'
			}
		case '[':
			if b < 0x40 || b > 0x7e {
				if len(h.csi) < 8 {
					h.csi = append(h.csi, b)
				}
				continue
			}
			h.mode = 0
			switch b {
			case 'h', 'l':
				if string(h.csi) == "?1049" {
					h.alt = b == 'h'
				}
			case 'm':
				h.styled = len(h.csi) > 0 && string(h.csi) != "0"
			}
		}
	}
	if last == 0 {
		return p
	}
	out.Write(p[last:])
	return out.Bytes()
}

func (a *App) configureHighlights() {
	a.highlights = nil
	if !a.set.Highlight {
		return
	}
	a.highlights = highlight.Builtin
	if a.set.HighlightRules != "" {
		if rules, err := highlight.Compile(a.set.HighlightRules); err == nil {
			a.highlights = rules
		}
	}
}
