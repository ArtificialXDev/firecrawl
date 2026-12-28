package main

/*
#include <stdlib.h>
*/
import "C"
import (
	"regexp"
	"slices"
	"strings"
	"unsafe"

	"github.com/PuerkitoBio/goquery"
	md "github.com/firecrawl/html-to-markdown"
	"github.com/firecrawl/html-to-markdown/plugin"
)

//export ConvertHTMLToMarkdown
func ConvertHTMLToMarkdown(html *C.char) *C.char {
	converter := md.NewConverter("", true, nil)
	converter.Use(plugin.GitHubFlavored())
	converter.Use(codeBlocks())

	markdown, err := converter.ConvertString(C.GoString(html))
	if err != nil {
		// log.Fatal(err)
	}
	return C.CString(markdown)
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

//export FreeCString
func FreeCString(s *C.char) {
	C.free(unsafe.Pointer(s))
}

func main() {
	// This function is required for the main package
}
