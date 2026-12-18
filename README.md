# Sito personale

Sito statico-servito in Go: 4 pagine, contenuti markdown, zero build per scrivere, zero JS per il rendering.

## Avvio

```sh
go run .
```

Apri <http://localhost:8080>. Variabili utili:

| Variabile | Default | Quando serve |
|---|---|---|
| `SITE_URL` | `http://localhost:8080` | URL pubblico, per canonical, sitemap e RSS |
| `SITE_NAME` | `Il tuo nome` | Nome nel titolo, header e footer |
| `SITE_EMAIL` | `ciao@example.com` | Contatti |
| `SITE_GITHUB` | `https://github.com/nicoprocessor` | Link nella home e in contatti |
| `DRAFTS` | off | `DRAFTS=1` mostra anche i post con `draft: true` |
| `ADDR` | `:8080` | Indirizzo di ascolto |

## Scrivere un post

Crea un file in `content/it/pensieri/`, `content/it/progetti/` o `content/it/giornale/`. Il nome del file è lo slug dell'URL.

```md
---
title: Titolo
date: 2026-12-12
summary: Una riga che appare nelle liste.
tags: [web, go]
draft: false
slug: titolo-url   # opzionale: solo per la versione inglese, se vuoi un URL tradotto
---

Testo in markdown.
```

- Il nome del file è la chiave che accoppia le due lingue: usalo identico in `content/it/` e `content/en/`.
- Per l'URL puoi usare `slug` nel front matter. Utile in inglese: il file resta `sul-scrivere.md`, l'URL diventa `/en/thoughts/on-writing`.
- Per la versione inglese usa lo stesso nome file in `content/en/pensieri/`. Se manca, il post resta solo in italiano e la lista inglese lo segnala.
- Basta ricaricare la pagina: i contenuti sono riletti da disco quando i file cambiano.

## Home e pagine

- **Home**: `content/it/pagine/home.md` e `content/en/pagine/home.md`. Il body markdown è l'introduzione; front matter ammette `title` (nome mostrato), `role`, `avatar` (`media/foto.jpg`, opzionale) e `summary`.
- **Pagine**: `content/it/pagine/*.md`. Le pagine attive sono `chi-sono`, `ora`, `colophon`, con URL `/chi-sono`, `/ora`, `/colophon` e in inglese `/en/about`, `/en/now`, `/en/colophon`. Compaiono nel menu **Altro**, con il titolo preso dal markdown. Per aggiungerne una nuova serve una riga in `sitePages` in `main.go`.

## Immagini

Metti l'originale in `media/` e referenziala nel markdown:

```md
![Descrizione](/media/foto.jpg)
```

Al primo caricamento il server genera le varianti 480/960/1600 px, le comprime e le salva in `.cache/media/`. Nel HTML finisce un `<img>` con `srcset`, `loading="lazy"` e dimensioni esplicite. Formati: JPEG e PNG. Le immagini con trasparenza vanno in PNG.

La cache si rigenera da sola quando il file originale cambia. Per ripartire pulito: `rm -rf .cache/media`.

## Scrivere da Obsidian

Il repository è anche un vault Obsidian. Apri la cartella `sito` come vault: i markdown sono in `content/`, le immagini in `media/`.

- Nuovo post: template `Templates/post.md` (attiva il core plugin Templates), poi spostalo in `content/it/<sezione>/`. Lo slug è il nome file.
- Immagini: trascinale nel markdown. Finiscono in `media/` e Obsidian scrive `![](media/foto.png)`. Il sito accetta anche quella forma e la trasforma in `srcset`.
- Tieni attivo "Use Markdown links" e "Absolute path in vault", già impostati in `.obsidian/app.json`. I wikilink `![[foto.png]]` non funzionano nel sito.
- `draft: true` tiene il post fuori dal sito. Cambia in `false` quando è pronto.

### Da iPhone

1. Installa Obsidian e il plugin community **Obsidian Git**.
2. "Clone an existing remote repo", URL `https://github.com/nicoprocessor/nicoprocessor.github.io.git`, token GitHub classico con scope `repo` (o fine-grained con Contents read/write).
3. Scrivi il markdown, poi "Commit and push" dal plugin.
4. La Action parte da sola, il sito si aggiorna in circa 30 secondi.

I file di codice del sito restano visibili nel vault: sono cartelle, puoi ignorarle. Su iPhone conviene lavorare solo dentro `content/`.

## Contenuti demo

Ci sono 7 pensieri, 4 progetti e 3 voci di giornale di esempio, in italiano e inglese, più due immagini in `media/`. Servono a vedere liste, immagini, tabelle, codice e citazioni con contenuti veri.

Per partire pulito: cancella i `.md` dentro `content/it/` e `content/en/`, tieni `personal-site` se ti va, e sostituisci le immagini in `media/`.

## Deploy

Il deploy è statico: un comando renderizza tutto in `dist/`, la produzione serve solo file.

```sh
SITE_URL=https://tuodominio.it SITE_NAME="Il tuo nome" go run . build
```

`dist/` contiene:

- HTML per ogni pagina e post, con URL puliti (`/giornale` → `giornale.html`)
- `sitemap.xml`, i due RSS, `404.html`
- varianti ottimizzate delle immagini, già generate
- `static/style.css`

Nessun lavoro per richiesta, nessun Go in produzione. La modalità `go run .` resta per sviluppo: legge markdown e ridimensiona immagini al volo.

Server statico con URL puliti e cache lunga (Caddy):

```
tuodominio.it {
    root * /srv/sito/dist
    encode gzip zstd
    try_files {path} {path}.html
    file_server
    header /static/* Cache-Control "public, max-age=31536000, immutable"
    header /media/* Cache-Control "public, max-age=31536000, immutable"
    handle_errors {
        rewrite * /404.html
        file_server
    }
}
```

Su Netlify, Cloudflare Pages o simili carica `dist/` e attiva i clean URL. Dopo un aggiornamento dei contenuti: rilancia `build` e ripubblica `dist/`. La cache di `.cache/media` evita di rigenerare le stesse immagini.

### Deploy automatico su GitHub Pages

`.github/workflows/deploy.yml` fa test, build e pubblica `dist/` a ogni push su `main`. Non serve una VPS.

1. Il repository deve chiamarsi `<utente>.github.io` (es. `nicoprocessor.github.io`), così il sito vive alla radice e i link assoluti funzionano.
2. Settings → Pages → Source: **GitHub Actions**.
3. Opzionale, Settings → Secrets and variables → Actions → Variables: `SITE_URL`, `SITE_NAME`, `SITE_EMAIL`, `SITE_GITHUB`. Senza variabili il workflow usa `https://<utente>.github.io` e il nome utente.
4. Push su `main`. L'URL compare nel job `deploy`.

Con un dominio tuo: aggiungilo in Pages → Custom domain e imposta `SITE_URL` alla variabile con lo stesso valore.


Si può anche dare in pasto `dist/` a un server statico qualsiasi per un controllo locale:

```sh
python3 -m http.server -d dist 8081   # URL con .html: /giornale.html
```

## Verifica

```sh
go vet ./...
go test ./...
```
