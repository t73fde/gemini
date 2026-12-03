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

// Package sxhtml converts a Gemtext document (see package
// t73f.de/r/gemini/gemtext) into SxHTML block elements.
//
// The conversion maps each line type as follows:
//
//   - Text line: (p "text")
//   - Heading level 1 to 3: (h1 "text") to (h3 "text"); other levels are dropped
//   - Link line: (p (a ((href . "URL")) "label")); without a label, the URL
//     is used as the text
//   - Quote line: (blockquote "text"); every quote line is independent of its
//     neighbors
//   - Preformatted block: (pre (code "lines joined by LF")); the alt text is
//     currently not output
//   - Consecutive list items: (ul (li "item") ...); a list ends with the first
//     line that is not a list item
//   - Thematic break: (hr)
//
// Blank lines (empty or consisting of white space only) do not produce
// elements of their own, because all other elements are rendered as
// paragraph-like blocks. Instead, n >= 2 consecutive blank lines between two
// elements, or at the start of the input, produce n-1 (br) elements. Blank
// lines at the end of the input are dropped.
//
// Link URLs are not validated; invalid URLs are left to the browser.
//
// By default, every link line is converted on its own. With the option
// [WithLinkList], directly consecutive link lines are grouped into one list
// instead:
//
//	(ul ((class . "class")) (li (a ((href . "URL")) "label")) ...)
//
// Only a run of at least minLinks links is grouped; shorter runs are converted
// line by line. A run ends with the first line that is not a link, including a
// blank line. A run next to list items results in a separate ul element. Blank
// lines around a run are handled as described above.
package sxhtml

import (
	"strings"

	"t73f.de/r/gemini/gemtext"
	"t73f.de/r/sx"
	"t73f.de/r/sxwebs/sxhtml"
)

// minLinkListLen is the smallest number of links that form a list.
const minLinkListLen = 2

// Option configures [Convert].
type Option func(*converter)

// WithLinkList enables the grouping of directly consecutive link lines into
// one list of the form (ul ((class . class)) (li (a ...)) ...). Grouping is
// disabled by default.
//
// A run of at least minLinks links becomes a list, shorter runs are converted
// line by line into paragraphs. Values of minLinks less than 1 are treated as
// 2. The list carries the given class attribute; an empty class omits the
// attribute.
func WithLinkList(minLinks int, class string) Option {
	return func(c *converter) {
		if minLinks < 1 {
			minLinks = minLinkListLen
		}
		c.group = true
		c.minLinks = minLinks
		c.linkClass = class
	}
}

// runKind is the kind of a run of consecutive lines that are converted
// together.
type runKind uint8

const (
	runNone  runKind = iota // line is converted on its own
	runList                 // list items
	runLinks                // links, only if grouping is enabled
)

// converter converts the Gemtext lines. A run of consecutive lines of the same
// kind (see kindOf) is converted at once. The only state between lines is
// count, which holds the number of consecutive blank lines seen minus one
// (-1: none pending).
type converter struct {
	group     bool   // group consecutive links into a list
	minLinks  int    // minimum number of links of a list
	linkClass string // value of the class attribute of a link list

	count  int // number of blank lines seen minus one; -1: no blank line pending
	items  sx.ListBuilder
	result sx.ListBuilder
}

// Convert transforms a Gemtext document into SxHTML block elements.
func Convert(doc gemtext.Document, opts ...Option) *sx.Pair {
	c := converter{minLinks: minLinkListLen, count: -1}
	for _, opt := range opts {
		opt(&c)
	}
	lines := doc.Lines
	for i := 0; i < len(lines); {
		line := lines[i]
		if isBlank(line) {
			c.count++
			i++
			continue
		}
		c.emitBlank()
		k := c.kindOf(line)
		if k == runNone {
			c.emitBlock(line)
			i++
			continue
		}
		j := i + 1
		for j < len(lines) && c.kindOf(lines[j]) == k {
			j++
		}
		c.emitRun(k, lines[i:j])
		i = j
	}
	// EOD: pending blank lines are dropped.
	return c.result.List()
}

// kindOf returns the kind of run a line belongs to. A blank line belongs to
// no run.
func (c *converter) kindOf(line gemtext.Line) runKind {
	switch line.(type) {
	case gemtext.ListItem:
		return runList
	case gemtext.Link:
		if c.group {
			return runLinks
		}
	}
	return runNone
}

func (c *converter) emitBlank() {
	for ; c.count > 0; c.count-- {
		c.result.Add(sx.MakeList(sxhtml.SymBR))
	}
	c.count = -1
}

// emitRun emits a run of lines of the given kind.
func (c *converter) emitRun(k runKind, run []gemtext.Line) {
	switch k {
	case runList:
		c.emitList(run)
	case runLinks:
		c.emitLinks(run)
	}
}

func (c *converter) emitList(run []gemtext.Line) {
	for _, line := range run {
		c.items.Add(sx.MakeList(sxhtml.SymLI, sx.MakeString(line.(gemtext.ListItem).Text)))
	}
	c.result.Add(c.items.List().Cons(sxhtml.SymUL))
	c.items.Reset()
}

// emitLinks emits a run of links, either as one list or, if the run is too
// short, as one paragraph per link.
func (c *converter) emitLinks(run []gemtext.Line) {
	if len(run) >= c.minLinks {
		for _, line := range run {
			c.items.Add(sx.MakeList(sxhtml.SymLI, linkAnchor(line.(gemtext.Link))))
		}
		ul := c.items.List()
		if c.linkClass != "" {
			attrs := sx.MakeList(sx.Cons(sxhtml.SymAttrClass, sx.MakeString(c.linkClass)))
			ul = ul.Cons(attrs)
		}
		c.result.Add(ul.Cons(sxhtml.SymUL))
		c.items.Reset()
	} else {
		for _, line := range run {
			c.result.Add(sx.MakeList(sxhtml.SymP, linkAnchor(line.(gemtext.Link))))
		}
	}
}

// linkAnchor returns the anchor element for a link. A link without a label
// uses its URL as text.
func linkAnchor(ln gemtext.Link) *sx.Pair {
	label := ln.Label
	if label == "" {
		label = ln.URL
	}
	return sx.MakeList(
		sxhtml.SymA,
		sx.MakeList(sx.Cons(sxhtml.SymAttrHref, sx.MakeString(ln.URL))),
		sx.MakeString(label),
	)
}

func (c *converter) emitBlock(line gemtext.Line) {
	var obj sx.Object
	switch ln := line.(type) {
	case gemtext.Text:
		obj = sx.MakeList(sxhtml.SymP, sx.MakeString(ln.Text))
	case gemtext.Heading:
		var sym *sx.Symbol
		switch ln.Level {
		case 1:
			sym = sxhtml.SymH1
		case 2:
			sym = sxhtml.SymH2
		case 3:
			sym = sxhtml.SymH3
		default:
			return
		}
		obj = sx.MakeList(sym, sx.MakeString(ln.Text))
	case gemtext.Link:
		obj = sx.MakeList(sxhtml.SymP, linkAnchor(ln))
	case gemtext.Quote:
		obj = sx.MakeList(sxhtml.SymBLOCKQUOTE, sx.MakeString(ln.Text))
	case gemtext.Thematic:
		// TODO: output ln.AltText as attribute (name still open)
		obj = sx.MakeList(sxhtml.SymHR)
	case gemtext.Preformatted:
		// TODO: output ln.Alt as attribute (name still open)
		obj = sx.MakeList(
			sxhtml.SymPRE,
			sx.MakeList(sxhtml.SymCODE, sx.MakeString(strings.Join(ln.Lines, "\n"))),
		)
	default:
		return
	}
	c.result.Add(obj)
}

// isBlank reports whether line is empty or consists of white space only.
func isBlank(line gemtext.Line) bool {
	t, ok := line.(gemtext.Text)
	return ok && strings.TrimSpace(t.Text) == ""
}
