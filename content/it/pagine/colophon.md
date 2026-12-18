---
title: Colophon
summary: Come è fatto questo sito.
---

Il sito è scritto in Go e serve pagine HTML generate da file markdown. Non c'è JavaScript, non c'è database, non c'è un editor nel sito: i testi si scrivono in Obsidian e si pubblicano con un commit.

- I contenuti stanno in `content/<lingua>/`, le immagini in `media/`.
- `sito build` renderizza tutto in `dist/`, poi GitHub Pages serve solo file statici.
- Le immagini vengono ridimensionate in 480, 960 e 1600 px durante il build.
- I separatori a onda sono un SVG ripetuto in CSS.
- Il testo usa i font di sistema; il CSS sta in un solo file.
- Il repository è pubblico: [nicoprocessor.github.io](https://github.com/nicoprocessor/nicoprocessor.github.io).

Ispirato, con calma, ai siti personali fatti di pagine leggere e markdown.
