# Fonts

The site serves its own fonts, so a page does not wait on Google Fonts
before it paints. `layout.templ` declares them with `@font-face`.

| File | Family | Glyphs |
|------|--------|--------|
| `noto-sans-jp-latin.woff2` | Noto Sans JP, weights 400–600 | Latin |
| `noto-sans-jp-kanji.woff2` | Noto Sans JP, weights 400–600 | 則型師技探道 |
| `noto-sans-mono-latin.woff2` | Noto Sans Mono, weights 400–500 | Latin |
| `inconsolata-latin.woff2` | Inconsolata, weights 300–500 | Latin |

The files come from Google Fonts and are under the SIL Open Font
License (`OFL-*.txt`).

## Adding a kanji

The kanji file holds only the kanji the templates show. To add one,
put it in `kanjiRange` in `layout.templ` and fetch the file again with
every kanji in `text`:

```bash
ua='Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) Chrome/130.0'
url=$(curl -s -A "${ua}" \
  'https://fonts.googleapis.com/css2?family=Noto+Sans+JP:wght@400..600&text=則型師技探道' \
  | grep -o 'https://[^)]*')
curl -s -o noto-sans-jp-kanji.woff2 "${url}"
```
