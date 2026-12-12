---
title: Sito personale
date: 2026-12-12
summary: Quattro pagine, markdown per i contenuti, zero build per scrivere. Go per servirlo.
tags: [go, web]
draft: false
---

Questo sito è fatto di poche cose: un binario Go, dei file markdown e un foglio di stile. Nessun bundler, nessun framework frontend, nessun database.

## Come funziona

- I contenuti stanno in `content/<lingua>/<sezione>/*.md`.
- Ogni file ha un front matter con titolo, data, riassunto e tag.
- La pagina viene generata al volo dalla lettura del markdown, con cache su modifica dei file.
- Le immagini le metti in `media/` e le referenzi nel markdown con `/media/nome.jpg`.

Aggiungere un progetto significa creare un file markdown. Nient'altro.
