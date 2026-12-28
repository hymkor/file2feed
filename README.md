file2feed
=========

Create RSS Feed from HTML Files in local disk

Install
--------

```
go install github.com/hymkor/file2feed@latest
```

Usage
-----

```
./file2feed.exe {options} URL INDEX-PATH {ARTICLE-PATH...} > rss.xml
```

Options
------

- `-n int` count of articles (default 5)
- `-o string` filename to output
