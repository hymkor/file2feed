package main

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"time"

	"github.com/gorilla/feeds"
)

var (
	rxTitle = regexp.MustCompile(`<title\b[^>]*>(.*?)</title\b`)
	rxP     = regexp.MustCompile(`<p\b[^>]*>(.*?)</p\b`)
	rxStrip = regexp.MustCompile(`<[^>]*>`)
)

func titleAndDesc(fname string) (title, desc string, err error) {
	bin, err := os.ReadFile(fname)
	if err != nil {
		return "", "", nil
	}
	html := string(bin)
	titleMatch := rxTitle.FindStringSubmatch(html)
	if len(titleMatch) > 0 {
		title = rxStrip.ReplaceAllString(titleMatch[1], "")
	}
	pMatch := rxP.FindAllStringSubmatch(html, -1)
	for len(pMatch) > 0 {
		desc = rxStrip.ReplaceAllString(pMatch[0][1], "")
		if desc != "" {
			return title, desc, nil
		}
		pMatch = pMatch[1:]
	}
	return title, "", nil
}

func mains(args []string) error {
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
	for _, path := range args {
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

	title, desc, err := titleAndDesc(index.path)
	if err != nil {
		return err
	}
	feed := &feeds.Feed{
		Title:       title,
		Link:        &feeds.Link{Href: baseUrl},
		Description: desc,
		Created:     index.stamp,
	}
	for i, e := range articles {
		if i > 20 {
			break
		}
		title, desc, err = titleAndDesc(e.path)
		if err != nil {
			return err
		}
		href, err := url.JoinPath(baseUrl, e.name)
		if err != nil {
			return err
		}
		item := &feeds.Item{
			Title:       title,
			Link:        &feeds.Link{Href: href},
			Description: desc,
			Created:     e.stamp,
		}
		feed.Items = append(feed.Items, item)
	}
	rss, err := feed.ToRss()
	if err != nil {
		return err
	}
	fmt.Fprintln(os.Stdout, rss)
	return nil
}

func expandArgs(source []string) (result []string) {
	for _, arg := range source {
		r, err := filepath.Glob(arg)
		if err == nil && len(r) > 0 {
			result = append(result, r...)
		} else {
			result = append(result, arg)
		}
	}
	return
}

func main() {
	if err := mains(expandArgs(os.Args[1:])); err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
}
