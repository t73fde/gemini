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

// converter implements a state machine over the Gemtext lines.
// The state "list pending" is represented by inList. The state "links
// pending", only used if grouping is enabled, is represented by a non-empty
// links. The state "nothing pending" is represented by !inList and empty
// links, together with count, which holds the number of consecutive blank
// lines seen minus one (-1: none pending).
type converter struct {
	group     bool   // group consecutive links into a list
	minLinks  int    // minimum number of links of a list
	linkClass string // value of the class attribute of a link list

	inList bool
	links  []gemtext.Link // pending run of consecutive links
	count  int            // number of blank lines seen minus one; -1: no blank line pending
	items  sx.ListBuilder
	result sx.ListBuilder
}

// Convert transforms a Gemtext document into SxHTML block elements.
func Convert(doc gemtext.Document, opts ...Option) *sx.Pair {
	c := converter{minLinks: minLinkListLen, count: -1}
	for _, opt := range opts {
		opt(&c)
	}
	c.items.Reset()
	c.result.Reset()
	for _, line := range doc.Lines {
		c.feed(line)
	}
	// EOD: an open list or run of links is emitted, pending blank lines are
	// dropped.
	if c.inList {
		c.emitList()
	}
	if len(c.links) > 0 {
		c.emitLinks()
	}
	return c.result.List()
}

func (c *converter) feed(line gemtext.Line) {
	item, isItem := line.(gemtext.ListItem)
	link, isLink := line.(gemtext.Link)

	if c.inList {
		if isItem {
			c.items.Add(sx.MakeList(sxhtml.SymLI, sx.MakeString(item.Text)))
			return // AddItem
		}
		c.emitList() // resets inList, count stays -1
	}

	if len(c.links) > 0 {
		if isLink {
			c.links = append(c.links, link)
			return // AddLink
		}
		c.emitLinks() // resets links, count stays -1
	}

	if isBlank(line) {
		c.count++
		return
	}
	c.emitBlank()

	if isItem {
		c.items.Reset() // NewList
		c.items.Add(sx.MakeList(sxhtml.SymLI, sx.MakeString(item.Text)))
		c.inList = true
		return
	}
	if isLink && c.group {
		c.links = append(c.links[:0], link) // NewLinks
		return
	}
	c.emitBlock(line)
}

func (c *converter) emitBlank() {
	for ; c.count > 0; c.count-- {
		c.result.Add(sx.MakeList(sxhtml.SymBR))
	}
	c.count = -1
}

func (c *converter) emitList() {
	c.result.Add(c.items.List().Cons(sxhtml.SymUL))
	c.items.Reset()
	c.inList = false
}

// emitLinks emits the pending run of links, either as one list or, if the
// run is too short, as one paragraph per link.
func (c *converter) emitLinks() {
	if len(c.links) >= c.minLinks {
		c.items.Reset()
		for _, ln := range c.links {
			c.items.Add(sx.MakeList(sxhtml.SymLI, linkAnchor(ln)))
		}
		ul := c.items.List()
		if c.linkClass != "" {
			attrs := sx.MakeList(sx.Cons(sxhtml.SymAttrClass, sx.MakeString(c.linkClass)))
			ul = ul.Cons(attrs)
		}
		c.result.Add(ul.Cons(sxhtml.SymUL))
		c.items.Reset()
	} else {
		for _, ln := range c.links {
			c.result.Add(sx.MakeList(sxhtml.SymP, linkAnchor(ln)))
		}
	}
	c.links = c.links[:0]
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
