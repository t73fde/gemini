# sxhtml

Package `sxhtml` converts Gemtext (`text/gemini`) into SxHTML.

The input is the line-oriented AST produced by package
[`gemtext`](../gemtext). The output is a list of SxHTML block elements, built
from the data types of package [`sx`](https://t73f.de/r/sx). It can be
rendered to HTML by an SxHTML encoder.

## Usage

```go
import (
	"t73f.de/r/gemini/gemtext"
	"t73f.de/r/gemini/gemtext/sxhtml"
)

doc := gemtext.Parse(data)
blocks := sxhtml.Convert(doc)
fmt.Println(blocks)
```

`Convert` accepts options. For example, to group consecutive links into a
list (see [Link lists](#link-lists)):

```go
blocks := sxhtml.Convert(doc, sxhtml.WithLinkList(2, "links"))
```

## Mapping

| Gemtext line               | SxHTML                                          |
|----------------------------|-------------------------------------------------|
| Text                       | `(p "text")`                                    |
| Heading, level 1 to 3      | `(h1 "text")` to `(h3 "text")`                  |
| Link                       | `(p (a ((href . "URL")) "label"))`              |
| Quote                      | `(blockquote "text")`                           |
| Preformatted block         | `(pre (code "lines joined by LF"))`             |
| Consecutive list items     | `(ul (li "item") (li "item") ...)`              |
| Thematic break             | `(hr)` |
| Consecutive links, only with option `WithLinkList` | `(ul ((class . "links")) (li (a ...)) ...)` |

Details:

* A link without a label uses its URL as text. URLs are not validated;
  invalid URLs are left to the browser.
* Every quote line is converted on its own, independent of its neighbors,
  like text lines. Gemtext defines no multi-line quote construct.
* A list ends with the first line that is not a list item. Two lists
  separated by a blank line result in two `ul` elements.
* Headings with a level outside 1 to 3 are dropped.
* The alt text of a preformatted block is currently not output.

## Link lists

By default, every link line becomes a paragraph of its own. The option
`WithLinkList(minLinks int, class string)` groups directly consecutive link
lines into one list, which is output more compactly:

```
(ul ((class . "links")) (li (a ((href . "URL1")) "label1")) (li (a ((href . "URL2")) "label2")))
```

* A run of at least `minLinks` links is grouped. Shorter runs are converted
  line by line into paragraphs. A `minLinks` of 1 groups every link, even a
  single one; values less than 1 are treated as 2.
* The list carries the given `class` as attribute. An empty `class` omits the
  attribute.
* A run ends with the first line that is not a link. This includes blank lines:
  two links separated by a blank line are not grouped.
* A run directly before or after list items (`*`) results in a separate `ul`
  element. It is not merged with the list of items.
* Blank lines before and after a run are handled as described in the next
  section.

## Blank lines

Blank lines, i.e. lines that are empty or consist of white space only, do not
produce elements of their own, because all other elements are rendered as
paragraph-like blocks.

Instead, `n` consecutive blank lines between two elements, or at the start of
the input, produce `n-1` `(br)` elements. A single blank line therefore
produces nothing. Blank lines at the end of the input are dropped.
