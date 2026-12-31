// to extract href links from html body
package crawl

import (
	"log"
	"net/url"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

func ExtractLinks(base *url.URL, body string) []string {
	doc, err := html.Parse(strings.NewReader(body))
	result := make([]string, 0)
	if err != nil {
		log.Printf("unable to parse html from url: %q", base)
		return nil
	}
	for n := range doc.Descendants() {
		if n.Type == html.ElementNode && n.DataAtom == atom.A {
			for _, attr := range n.Attr {
				if attr.Key == "href" {
					ref, err := url.Parse(attr.Val)
					if err != nil {
						log.Printf("unable to parse href: %q", attr.Val)
						continue
					}
					resolvedUrl := base.ResolveReference(ref)
					result = append(result, resolvedUrl.String())
				}
			}
		}
	}
	return result
}
