#!/usr/bin/env python3
"""Builds the two submission PDFs from the Markdown sources in this folder.
Needs: pandoc and WeasyPrint (pip install weasyprint). Run:  python3 build_pdfs.py
"""
import html, re, subprocess, sys, tempfile
from pathlib import Path
from weasyprint import HTML, CSS

HERE = Path(__file__).parent
DOCS = {
    "SE431_M3_Final_Report": "SE431 M3 Final Report",
    "SE423_M3_Final_Report": "SE423 M3 Final Report",
}

def split_source(text):
    yaml = re.match(r"---\n(.*?)\n---\n", text, re.S)
    meta = dict(re.findall(r'^(\w+):\s*"(.*)"\s*$', yaml.group(1), re.M))
    body = text[yaml.end():]
    cover = re.search(r"::: \{\.cover-meta\}\n(.*?)\n:::\n", body, re.S)
    rows = re.findall(r"^\| \*\*(.+?)\*\* \| (.+?) \|$", cover.group(1), re.M)
    body = body[:cover.start()] + body[cover.end():]
    return meta, rows, body

def inline(s):
    s = html.escape(s)
    s = re.sub(r"`([^`]+)`", r"<code>\1</code>", s)
    return s

def cover_html(meta, rows):
    trs = "".join(f"<tr><td>{html.escape(k)}</td><td>{inline(v)}</td></tr>" for k, v in rows)
    return (f'<div class="cover"><div class="band"></div><div class="band2"></div>'
            f'<div class="course">Ghulam Ishaq Khan Institute of Engineering Sciences and Technology</div>'
            f'<h1 class="title">{html.escape(meta["title"])}</h1>'
            f'<div class="subtitle">{html.escape(meta["subtitle"])}</div>'
            f'<table>{trs}</table><div class="date">December 2026</div></div>')

def main():
    for stem, running in DOCS.items():
        meta, rows, body = split_source((HERE / f"{stem}.md").read_text(encoding="utf-8"))
        with tempfile.TemporaryDirectory() as tmp:
            md, cov, out = Path(tmp, "b.md"), Path(tmp, "cover.html"), Path(tmp, "b.html")
            md.write_text(body, encoding="utf-8")
            cov.write_text(cover_html(meta, rows), encoding="utf-8")
            subprocess.run(["pandoc", str(md), "-f", "markdown+pipe_tables", "-t", "html5", "--standalone",
                            "--toc", "--toc-depth=1", "--metadata", f"pagetitle={meta['title']}",
                            "--include-before-body", str(cov), "-o", str(out)], check=True)
            css = (HERE / "style.css").read_text(encoding="utf-8")
            css = ":root { --running-title: \"%s\"; }\n" % running + css
            HTML(filename=str(out), base_url=str(HERE)).write_pdf(
                str(HERE / f"{stem}.pdf"), stylesheets=[CSS(string=css)])
        print("built", stem + ".pdf")

if __name__ == "__main__":
    sys.exit(main())
