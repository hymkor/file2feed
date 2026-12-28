package main

import (
	"encoding/xml"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/gorilla/feeds"

	"github.com/hymkor/struct2flag"
)

type Application struct {
	N int    `flag:"n,count of articles"`
	O string `flag:"o,filename to output"`
}

type Html struct {
	Title string `xml:"head>title"`
	Meta  []struct {
		Name    string `xml:"name,attr"`
		Content string `xml:"content,attr"`
	} `xml:"head>meta"`
	Body struct {
		Text string `xml:",innerxml"`
	} `xml:"body"`
	stamp time.Time
}

var rxTag = regexp.MustCompile("<[^>]*>")

func (h *Html) Desc() string {
	return strings.TrimSpace(rxTag.ReplaceAllString(h.Body.Text, ""))
}

func (h *Html) Stamp() (result time.Time) {
	if !h.stamp.IsZero() {
		return h.stamp
	}
	for _, meta := range h.Meta {
		if meta.Name == "dcterms.modified" {
			var err error
			result, err = time.Parse("2006-01-02T15:04:05-07:00", meta.Content)
			if err == nil {
				h.stamp = result
				return
			}
		}
	}
	return
}

func readHtml(fname string) (*Html, error) {
	fd, err := os.Open(fname)
	if err != nil {
		return nil, err
	}
	defer fd.Close()

	bin, err := io.ReadAll(fd)
	if err != nil {
		return nil, err
	}
	html := new(Html)
	err = xml.Unmarshal(bin, html)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", fname, err)
	}
	if html.Stamp().IsZero() {
		stat, err := fd.Stat()
		if err == nil {
			html.stamp = stat.ModTime()
		}
	}
	return html, err
}

func New() *Application {
	return &Application{
		N: 5,
	}
}

func (app *Application) Run(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("Usage: %s URL INDEX-PATH {ARTICLE-PATH...}", os.Args[0])
	}
	baseUrl := args[0]
	args = args[1:]
	type NameAndStamp struct {
		path  string
		name  string
		stamp time.Time
	}
	list := []*NameAndStamp{}
	for _, arg := range args {
		fnames, err := filepath.Glob(arg)
		if err != nil || len(fnames) <= 0 {
			fnames = []string{arg}
		}
		for _, path := range fnames {
			stat, err := os.Stat(path)
			if err == nil && !stat.IsDir() && stat.Size() > 0 {
				entry := &NameAndStamp{
					path:  path,
					name:  stat.Name(),
					stamp: stat.ModTime(),
				}
				list = append(list, entry)
			}
		}
	}
	index := list[0]
	articles := list[1:]
	sort.Slice(articles, func(i, j int) bool {
		if articles[i].stamp.After(articles[j].stamp) {
			return true
		} else if articles[i].stamp.Before(articles[j].stamp) {
			return false
		}
		return articles[i].name > articles[j].name
	})
	if len(articles) > app.N {
		articles = articles[:app.N]
	}

	info, err := readHtml(index.path)
	if err != nil {
		return err
	}
	feed := &feeds.Feed{
		Title: info.Title,
		Link:  &feeds.Link{Href: baseUrl},
		//Description: info.Desc(),
		Created: info.Stamp(),
	}
	for _, e := range articles {
		entry, err := readHtml(e.path)
		if err != nil {
			fmt.Fprintln(os.Stderr, err.Error())
			continue
		}
		href, err := url.JoinPath(baseUrl, filepath.ToSlash(e.path))
		if err != nil {
			return err
		}
		item := &feeds.Item{
			Title:   entry.Title,
			Link:    &feeds.Link{Href: href},
			Created: entry.Stamp(),
		}
		feed.Items = append(feed.Items, item)
	}
	rss, err := feed.ToRss()
	if err != nil {
		return err
	}
	var w io.Writer = os.Stdout
	if app.O != "" {
		fd, err := os.Create(app.O)
		if err != nil {
			return err
		}
		defer fd.Close()
		w = fd
	}
	fmt.Fprintln(w, rss)
	return nil
}

func main() {
	app := New()
	struct2flag.BindDefault(app)
	flag.Parse()
	if err := app.Run(flag.Args()); err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
}
