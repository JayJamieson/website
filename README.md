# jayjamieson.tech

Personal site - [jaythedeveloper.tech](https://jaythedeveloper.tech). Built with
[Hugo](https://gohugo.io). No Node, no framework runtime: just the `hugo` binary,
content, and templates. Deploys to GitHub Pages via GitHub Actions.

## Develop

```sh
hugo server -D          # -D includes drafts
```

Requires Hugo extended (image processing + asset pipelines). Install with
`brew install hugo` or grab a release from the Hugo repo.

## Write

```sh
hugo new content writing/my-post.md
```

Posts live in `content/writing/`. Front matter uses `date`, `summary`, `tags`,
`draft`. Newest first.

Image-heavy posts are page bundles - `content/writing/<slug>/index.md` with
the images sitting beside it. Write normal markdown:

```md
![a caption for screen readers](muriwai.jpg "f/1.7 · 1/240s · ISO 100 · Muriwai")
```

The image render hook resolves it from the bundle, generates WebP at 800/1600w
with a srcset, sets width/height + `loading=lazy`, and frames it with the title
as a mono EXIF caption. For a photo grid, drop `.jpg`s in the bundle and use the
`gallery` shortcode. For ASCII byte-layout diagrams use the `bytefig` shortcode.

## Structure

| Path | What |
| --- | --- |
| `layouts/` | `baseof`, `index`, `_default/{list,single,about}`, section templates, partials |
| `layouts/_default/_markup/render-image.html` | markdown image → framed WebP `<figure>` |
| `layouts/shortcodes/{gallery,bytefig}.html` | photo grid + ASCII diagrams |
| `content/writing/` | posts (`*.md`, or `<slug>/index.md` bundles) |
| `data/projects.yaml` | drives the projects list and home "selected projects" |
| `assets/css/{main,chroma}.css` | styles + retuned syntax highlighting (Hugo Pipes) |
| `assets/js/site.js` | theme toggle + ruler scroll-spy - the only client JS |
| `static/` | favicons, `CNAME` |

Code blocks are plain fenced blocks highlighted by Hugo's built-in Chroma
(`noClasses = false`); token colours are retuned in `assets/css/chroma.css`.

## Deploy

Push to `main` → `.github/workflows/hugo.yml` builds with
`hugo --gc --minify` and publishes `public/` to GitHub Pages. Repo
Settings → Pages → Source must be GitHub Actions. The custom domain is
pinned by `static/CNAME`.
