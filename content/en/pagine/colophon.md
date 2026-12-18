---
title: Colophon
summary: How this site is made.
slug: colophon
---

The site is written in Go and serves HTML pages generated from markdown files. There is no JavaScript, no database and no editor on the site: I write in Obsidian and publish with a commit.

- Content lives in `content/<language>/`, images in `media/`.
- `sito build` renders everything into `dist/`, then GitHub Pages serves plain files.
- Images are resized to 480, 960 and 1600 px during the build.
- The wave separators are a repeating SVG in CSS.
- Text uses system fonts; the CSS lives in one file.
- The repository is public: [nicoprocessor.github.io](https://github.com/nicoprocessor/nicoprocessor.github.io).

Calmly inspired by personal sites made of light pages and markdown.
