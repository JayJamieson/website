---
title: "{{ replace .File.ContentBaseName "-" " " | title }}"
date: {{ .Date }}
summary: ""
draft: true
tags: []
# For an image-heavy post, make this a page bundle instead:
#   content/writing/<slug>/index.md  (with images beside it)
# then use ![alt](photo.jpg "f/1.7 · 1/240s") and the {{</* gallery */>}} shortcode.
---
