---
title: Personal site
date: 2026-12-12
summary: Four pages, markdown for content, no build step to write. Served by Go.
tags: [go, web]
draft: false
---

This site is a few things: one Go binary, some markdown files and a stylesheet. No bundler, no frontend framework, no database.

## How it works

- Content lives in `content/<language>/<section>/*.md`.
- Every file has front matter with title, date, summary and tags.
- Pages are rendered from markdown on request, cached until a file changes.
- Put images in `media/` and reference them from markdown as `/media/name.jpg`.

Adding a project means creating a markdown file. Nothing else.
