package main

import (
	"regexp"
	"slices"
	"strings"

	"github.com/PuerkitoBio/goquery"
	md "github.com/firecrawl/html-to-markdown"
	"github.com/firecrawl/html-to-markdown/plugin"
)

// Converter handles HTML to Markdown conversion
type Converter struct {
	converter *md.Converter
}

// NewConverter creates a new Converter instance with pre-configured rules
func NewConverter() *Converter {
	converter := md.NewConverter("", true, nil)
	converter.Use(plugin.GitHubFlavored())
	converter.Use(codeBlocks())

	return &Converter{
		converter: converter,
	}
}

// codeLineMark precedes every line of a code block while the page is converted.
// The converter reindents and trims lines without reliably telling code from
// text, and the mark keeps it from reading a line's indentation or a leading
// "- " as formatting. The HTML parser drops NUL from text, so pages can't
// contain it.
const codeLineMark = "\x00"

var nonBlankLine = regexp.MustCompile(`(?m)^.*\S`)

// codeBlocks is plugin.RobustCodeBlock with the indentation of the code kept.
func codeBlocks() md.Plugin {
	return func(c *md.Converter) []md.Rule {
		c.After(func(markdown string) string {
			return strings.ReplaceAll(markdown, codeLineMark, "")
		})

		rules := plugin.RobustCodeBlock()(c)
		for i, rule := range rules {
			if !slices.Contains(rule.Filter, "pre") {
				continue
			}
			rules[i].Replacement = func(content string, selec *goquery.Selection, opt *md.Options) *string {
				block := rule.Replacement(content, selec, opt)
				if block == nil {
					return nil
				}
				return md.String(nonBlankLine.ReplaceAllString(*block, codeLineMark+"$0"))
			}
		}
		return rules
	}
}

// ConvertHTMLToMarkdown converts HTML string to Markdown
func (c *Converter) ConvertHTMLToMarkdown(html string) (string, error) {
	return c.converter.ConvertString(html)
}

