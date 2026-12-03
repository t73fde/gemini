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

package sxhtml_test

import (
	"testing"

	"t73f.de/r/gemini/gemtext"
	gmi2sxhtml "t73f.de/r/gemini/gemtext/sxhtml"
)

// unknownLine is a line type not known to the converter. Embedding promotes
// the methods of gemtext.Text, so unknownLine implements gemtext.Line, but it
// does not match the case gemtext.Text in a type switch.
type unknownLine struct{ gemtext.Text }

func text(s string) gemtext.Line { return gemtext.Text{Text: s} }
func item(s string) gemtext.Line { return gemtext.ListItem{Text: s} }

func TestConvert(t *testing.T) {
	blank := text("")
	testcases := []struct {
		name  string
		lines []gemtext.Line
		exp   string
	}{
		{"empty input", nil, "()"},
		{"text", []gemtext.Line{text("a")}, `((p "a"))`},

		// Blank lines
		{"one blank", []gemtext.Line{text("a"), blank, text("b")}, `((p "a") (p "b"))`},
		{"two blanks", []gemtext.Line{text("a"), blank, blank, text("b")}, `((p "a") (br) (p "b"))`},
		{"three blanks", []gemtext.Line{text("a"), blank, blank, blank, text("b")}, `((p "a") (br) (br) (p "b"))`},
		{"white space only is blank", []gemtext.Line{text("a"), text(" \t"), text(""), text("b")}, `((p "a") (br) (p "b"))`},
		{"leading one blank", []gemtext.Line{blank, text("a")}, `((p "a"))`},
		{"leading two blanks", []gemtext.Line{blank, blank, text("a")}, `((br) (p "a"))`},
		{"trailing blanks", []gemtext.Line{text("a"), blank, blank, blank}, `((p "a"))`},
		{"only blanks", []gemtext.Line{blank, blank}, "()"},

		// Headings
		{"heading 1", []gemtext.Line{gemtext.Heading{Level: 1, Text: "h"}}, `((h1 "h"))`},
		{"heading 2", []gemtext.Line{gemtext.Heading{Level: 2, Text: "h"}}, `((h2 "h"))`},
		{"heading 3", []gemtext.Line{gemtext.Heading{Level: 3, Text: "h"}}, `((h3 "h"))`},
		{"heading level 0 dropped", []gemtext.Line{text("a"), gemtext.Heading{Level: 0, Text: "h"}, text("b")}, `((p "a") (p "b"))`},
		{"heading level 4 dropped", []gemtext.Line{text("a"), gemtext.Heading{Level: 4, Text: "h"}, text("b")}, `((p "a") (p "b"))`},

		// Thematic breaks
		{"thematic", []gemtext.Line{gemtext.Thematic{}}, `((hr))`},
		{"thematic alt text not output", []gemtext.Line{gemtext.Thematic{AltText: "x"}}, `((hr))`},
		{"thematic between text", []gemtext.Line{text("a"), gemtext.Thematic{}, text("b")}, `((p "a") (hr) (p "b"))`},
		{"thematic after one blank", []gemtext.Line{text("a"), blank, gemtext.Thematic{}}, `((p "a") (hr))`},
		{"thematic after two blanks", []gemtext.Line{text("a"), blank, blank, gemtext.Thematic{}}, `((p "a") (br) (hr))`},
		{"two thematics", []gemtext.Line{gemtext.Thematic{}, gemtext.Thematic{}}, `((hr) (hr))`},
		{"list followed by thematic", []gemtext.Line{item("a"), gemtext.Thematic{}}, `((ul (li "a")) (hr))`},
		{"thematic followed by list", []gemtext.Line{gemtext.Thematic{}, item("a")}, `((hr) (ul (li "a")))`},

		// Links
		{"link with label", []gemtext.Line{gemtext.Link{URL: "u", Label: "l"}}, `((p (a ((href . "u")) "l")))`},
		{"link without label", []gemtext.Line{gemtext.Link{URL: "u"}}, `((p (a ((href . "u")) "u")))`},

		// Quotes
		{"quote", []gemtext.Line{gemtext.Quote{Text: "q"}}, `((blockquote "q"))`},
		{"quotes are independent", []gemtext.Line{gemtext.Quote{Text: "q1"}, gemtext.Quote{Text: "q2"}}, `((blockquote "q1") (blockquote "q2"))`},

		// Preformatted
		{"preformatted", []gemtext.Line{gemtext.Preformatted{Lines: []string{"x"}}}, `((pre (code "x")))`},

		// Lists
		{"list at end of input", []gemtext.Line{item("a"), item("b")}, `((ul (li "a") (li "b")))`},
		{"list followed by text", []gemtext.Line{item("a"), item("b"), text("t")}, `((ul (li "a") (li "b")) (p "t"))`},
		{"list followed by heading", []gemtext.Line{item("a"), gemtext.Heading{Level: 1, Text: "h"}}, `((ul (li "a")) (h1 "h"))`},
		{"list after text", []gemtext.Line{text("t"), item("a")}, `((p "t") (ul (li "a")))`},
		{"list after one blank", []gemtext.Line{text("t"), blank, item("a")}, `((p "t") (ul (li "a")))`},
		{"list after two blanks", []gemtext.Line{text("t"), blank, blank, item("a")}, `((p "t") (br) (ul (li "a")))`},
		{"two lists, one blank", []gemtext.Line{item("a"), blank, item("b")}, `((ul (li "a")) (ul (li "b")))`},
		{"two lists, two blanks", []gemtext.Line{item("a"), blank, blank, item("b")}, `((ul (li "a")) (br) (ul (li "b")))`},
		{"list followed by trailing blanks", []gemtext.Line{item("a"), blank, blank}, `((ul (li "a")))`},

		// Unknown line type
		{"unknown line dropped", []gemtext.Line{text("a"), unknownLine{}, text("b")}, `((p "a") (p "b"))`},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			if got := gmi2sxhtml.Convert(gemtext.Document{Lines: tc.lines}).String(); got != tc.exp {
				t.Errorf("expected %q, but got %q", tc.exp, got)
			}
		})
	}
}

func link(url, label string) gemtext.Line { return gemtext.Link{URL: url, Label: label} }

func TestConvertLinkList(t *testing.T) {
	blank := text("")
	l1, l2, l3 := link("u1", "l1"), link("u2", "l2"), link("u3", "l3")
	const (
		li1 = `(li (a ((href . "u1")) "l1"))`
		li2 = `(li (a ((href . "u2")) "l2"))`
		li3 = `(li (a ((href . "u3")) "l3"))`
		p1  = `(p (a ((href . "u1")) "l1"))`
		p2  = `(p (a ((href . "u2")) "l2"))`
		p3  = `(p (a ((href . "u3")) "l3"))`
		ul  = `(ul ((class . "links")) `
	)
	opt := func(minLinks int, class string) []gmi2sxhtml.Option {
		return []gmi2sxhtml.Option{gmi2sxhtml.WithLinkList(minLinks, class)}
	}
	testcases := []struct {
		name  string
		opts  []gmi2sxhtml.Option
		lines []gemtext.Line
		exp   string
	}{
		// Grouping and threshold
		{"disabled by default", nil, []gemtext.Line{l1, l2}, "(" + p1 + " " + p2 + ")"},
		{"two links", opt(2, "links"), []gemtext.Line{l1, l2}, "(" + ul + li1 + " " + li2 + "))"},
		{"three links", opt(2, "links"), []gemtext.Line{l1, l2, l3}, "(" + ul + li1 + " " + li2 + " " + li3 + "))"},
		{"single link stays paragraph", opt(2, "links"), []gemtext.Line{l1}, "(" + p1 + ")"},
		{"link without label", opt(2, "links"), []gemtext.Line{link("u", ""), link("u", "")},
			`((ul ((class . "links")) (li (a ((href . "u")) "u")) (li (a ((href . "u")) "u"))))`},
		{"min 3, two links", opt(3, "links"), []gemtext.Line{l1, l2}, "(" + p1 + " " + p2 + ")"},
		{"min 3, three links", opt(3, "links"), []gemtext.Line{l1, l2, l3}, "(" + ul + li1 + " " + li2 + " " + li3 + "))"},
		{"min 1, single link", opt(1, "links"), []gemtext.Line{l1}, "(" + ul + li1 + "))"},
		{"min 0 is 2, single link", opt(0, "links"), []gemtext.Line{l1}, "(" + p1 + ")"},
		{"min 0 is 2, two links", opt(0, "links"), []gemtext.Line{l1, l2}, "(" + ul + li1 + " " + li2 + "))"},
		{"negative min is 2", opt(-5, "links"), []gemtext.Line{l1}, "(" + p1 + ")"},

		// Class attribute
		{"empty class", opt(2, ""), []gemtext.Line{l1, l2}, "((ul " + li1 + " " + li2 + "))"},
		{"custom class", opt(2, "nav"), []gemtext.Line{l1, l2}, `((ul ((class . "nav")) ` + li1 + " " + li2 + "))"},

		// End of a run
		{"blank ends run", opt(2, "links"), []gemtext.Line{l1, blank, l2}, "(" + p1 + " " + p2 + ")"},
		{"blank ends run, min 1", opt(1, "links"), []gemtext.Line{l1, blank, l2}, "(" + ul + li1 + ") " + ul + li2 + "))"},
		{"two runs, two blanks", opt(2, "links"), []gemtext.Line{l1, l2, blank, blank, l3, l3},
			"(" + ul + li1 + " " + li2 + ") (br) " + ul + li3 + " " + li3 + "))"},
		{"run followed by text", opt(2, "links"), []gemtext.Line{l1, l2, text("t")}, "(" + ul + li1 + " " + li2 + `) (p "t"))`},
		{"run followed by heading", opt(2, "links"), []gemtext.Line{l1, l2, gemtext.Heading{Level: 1, Text: "h"}}, "(" + ul + li1 + " " + li2 + `) (h1 "h"))`},
		{"run followed by thematic", opt(2, "links"), []gemtext.Line{l1, l2, gemtext.Thematic{}}, "(" + ul + li1 + " " + li2 + ") (hr))"},
		{"thematic between links", opt(2, "links"), []gemtext.Line{l1, gemtext.Thematic{}, l2}, "(" + p1 + " (hr) " + p2 + ")"},
		{"run followed by trailing blanks", opt(2, "links"), []gemtext.Line{l1, l2, blank, blank}, "(" + ul + li1 + " " + li2 + "))"},
		{"text between links", opt(2, "links"), []gemtext.Line{l1, text("t"), l2}, "(" + p1 + ` (p "t") ` + p2 + ")"},

		// Blank lines before a run
		{"run after text", opt(2, "links"), []gemtext.Line{text("t"), l1, l2}, `((p "t") ` + ul + li1 + " " + li2 + "))"},
		{"run after one blank", opt(2, "links"), []gemtext.Line{text("t"), blank, l1, l2}, `((p "t") ` + ul + li1 + " " + li2 + "))"},
		{"run after two blanks", opt(2, "links"), []gemtext.Line{text("t"), blank, blank, l1, l2}, `((p "t") (br) ` + ul + li1 + " " + li2 + "))"},
		{"run after leading two blanks", opt(2, "links"), []gemtext.Line{blank, blank, l1, l2}, "((br) " + ul + li1 + " " + li2 + "))"},

		// Neighbor list items
		{"run followed by list", opt(2, "links"), []gemtext.Line{l1, l2, item("a")}, "(" + ul + li1 + " " + li2 + `) (ul (li "a")))`},
		{"list followed by run", opt(2, "links"), []gemtext.Line{item("a"), l1, l2}, `((ul (li "a")) ` + ul + li1 + " " + li2 + "))"},
		{"single link between lists", opt(2, "links"), []gemtext.Line{item("a"), l1, item("b")}, `((ul (li "a")) ` + p1 + ` (ul (li "b")))`},
		{"link and paragraph", opt(2, "links"), []gemtext.Line{l1, l2, l3, text("t"), l1}, "(" + ul + li1 + " " + li2 + " " + li3 + `) (p "t") ` + p1 + ")"},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			if got := gmi2sxhtml.Convert(gemtext.Document{Lines: tc.lines}, tc.opts...).String(); got != tc.exp {
				t.Errorf("expected %q, but got %q", tc.exp, got)
			}
		})
	}
}
