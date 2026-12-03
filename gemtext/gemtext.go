//-----------------------------------------------------------------------------
// Copyright (c) 2026-present Detlef Stern
//
// This file is part of Gemini.
//
// Gemini is licensed under the latest version of the EUPL (European Union
// Public License). Please see file LICENSE.txt for your rights and obligations
// under this license.
//
// SPDX-License-Identifier: EUPL-1.2
// SPDX-FileCopyrightText: 2026-present Detlef Stern
//-----------------------------------------------------------------------------

package gemtext

import (
	"bytes"
	"unsafe"
)

const whitespace = " \t"

var (
	cr            = []byte{'\r'}
	fenceBytes    = []byte("```")
	thematicBytes = []byte("---")
)

// Parser parses text/gemini documents. Its zero value parses according to
// the Gemini specification. Optional extensions are enabled by [Option]
// values given to [NewParser].
type Parser struct {
	allowThematic bool // recognize thematic break lines
}

// Option configures a [Parser].
type Option func(*Parser)

// WithThematic enables the recognition of thematic break lines. A line that
// starts with exactly "---" is a [Thematic] line; the remainder of the line
// is its alt text, unchanged.
func WithThematic(p *Parser) { p.allowThematic = true }

// NewParser returns a parser configured by the given options.
func NewParser(opts ...Option) Parser {
	var p Parser
	for _, opt := range opts {
		opt(&p)
	}
	return p
}

// Parse parses src as text/gemini and returns the resulting document.
// It does not check src to contain valid utf8 sequences.
// No optional extensions are enabled.
func Parse(src []byte) Document {
	var p Parser
	return p.Parse(src)
}

// ParseString parses src as text/gemini and returns the resulting document.
// It behaves like [Parse], but avoids copying src into a byte slice.
func ParseString(src string) Document {
	var p Parser
	return p.ParseString(src)
}

// Parse parses src as text/gemini and returns the resulting document.
// It does not check src to contain valid utf8 sequences.
func (p Parser) Parse(src []byte) Document {
	doc := Document{}
	var pre Preformatted
	inPre := false

	for len(src) > 0 {
		var line []byte
		line, src = nextLine(src)

		if inPre {
			if bytes.HasPrefix(line, fenceBytes) {
				doc.Lines = append(doc.Lines, pre)
				inPre = false
			} else {
				pre.Lines = append(pre.Lines, string(line))
			}
			continue
		}
		if bytes.HasPrefix(line, fenceBytes) {
			pre = Preformatted{AltText: string(line[len(fenceBytes):])}
			inPre = true
			continue
		}
		doc.Lines = append(doc.Lines, p.parseLine(line))
	}
	if inPre {
		doc.Lines = append(doc.Lines, pre)
	}
	return doc
}

// ParseString parses src as text/gemini and returns the resulting document.
// It behaves like [Parser.Parse], but avoids copying src into a byte slice.
func (p Parser) ParseString(src string) Document {
	if len(src) == 0 {
		return Document{}
	}
	return p.Parse(unsafe.Slice(unsafe.StringData(src), len(src)))
}

// nextLine splits src at the first line feed and removes a trailing carriage return.
func nextLine(src []byte) (line, rest []byte) {
	line, rest, _ = bytes.Cut(src, []byte{'\n'})
	return bytes.TrimSuffix(line, cr), rest
}

func (p Parser) parseLine(line []byte) Line {
	if len(line) == 0 {
		return Text{}
	}
	switch line[0] {
	case '=':
		if len(line) > 1 && line[1] == '>' {
			if link := parseLink(line[2:]); link.URL != "" {
				return link
			}
		}
	case '#':
		return parseHeading(line[1:])
	case '*':
		if len(line) > 1 && line[1] == ' ' {
			return ListItem{Text: string(line[2:])}
		}
	case '>':
		return Quote{Text: string(line[1:])}
	case '-':
		if p.allowThematic && bytes.HasPrefix(line, thematicBytes) {
			return Thematic{AltText: string(line[len(thematicBytes):])}
		}
	}
	return Text{Text: string(line)}
}

func parseLink(rest []byte) Link {
	rest = bytes.TrimLeft(rest, whitespace)
	url, label := rest, []byte(nil)
	if i := bytes.IndexAny(rest, whitespace); i >= 0 {
		url, label = rest[:i], bytes.TrimLeft(rest[i:], whitespace)
	}
	return Link{URL: string(url), Label: string(label)}
}

func parseHeading(rest []byte) Heading {
	level := 1
	if len(rest) > 0 && rest[0] == '#' {
		level = 2
		rest = rest[1:]
	}
	if len(rest) > 0 && rest[0] == '#' {
		level = 3
		rest = rest[1:]
	}
	return Heading{Level: level, Text: string(rest)}
}
