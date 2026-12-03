# Bundled runtime notices

These notices apply to the desktop packages staged by `scripts/prepare-runtime.py`.
The exact upstream license files are retained beside the runtime in `licenses/`,
and each Git distribution's own license directory is preserved during extraction.

## npm JavaScript package

- The official Node.js 26.13.0 archives are verified build inputs used to extract
  the npm package; the desktop runtime does not redistribute the Node executable,
  headers, or Node documentation. The upstream Node license text is retained as
  provenance in `licenses/Node-LICENSE`.
- npm 11.20.0: Artistic-2.0. Preserve `npm/LICENSE` and the dependency license
  texts copied into `licenses/npm-node-modules/`.

## Git toolchain

- Dugite Native release `v2.56.0-2` / Git 2.56.0: GPL-2.0-only. Preserve the full
  GPL text and the license files shipped in the runtime archive.
- Windows uses the Git for Windows MinGit 2.56.0.4 distribution inside Dugite Native.
  Preserve `git/LICENSE.txt`, `git/usr/share/licenses`,
  `git/ucrt64/share/licenses`, and the other bundled notice files without pruning.
- Git LFS 3.8.1 and Git Credential Manager 2.9.1: MIT. The upstream archive includes
  both. macOS staging omits the optional .NET credential GUI and uses the app's
  HTTPS askpass credentials or existing SSH setup; Git and Git LFS remain bundled.
  Windows keeps Git Credential Manager. Their upstream license texts are retained.

## Skills CLI

- `skills` 1.7.4: MIT.
- The published CLI artifact bundles additional Apache-2.0, ISC, and MIT components.
  Keep its `dist/THIRD-PARTY-LICENSES.md` and `ThirdPartyNoticeText.txt` files.
- `tar` and `yaml` are separately locked production dependencies. Their package
  license files remain in `skills/node_modules/`.

## WebView2 bootstrapper

Wails 2.12.0 embeds Microsoft's Evergreen WebView2 bootstrapper in the Windows
executable when built with `wv2runtime.embed`. It is an installer for the runtime,
not the runtime itself. Follow Microsoft's WebView2 distribution terms and keep
the Wails/WebView2 dependency notices with the distribution.

## Redistribution

`SOURCE-CODE.md` records the pinned source repositories and build path for the
copyleft components. A source URL by itself is not a substitute for providing the
complete corresponding source or an approved written offer. Review the complete
MinGit/MSYS2 component source set before redistributing the Windows bundle outside
the organization.

## Goldmark Markdown parser

Goldmark 1.8.7 is used by the application to parse Skill instructions for local
checks. Source: https://github.com/yuin/goldmark/tree/v1.8.7

MIT License

Copyright (c) 2019 Yusuke Inuzuka

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.

## Simplified Chinese presentation

The application uses `github.com/go-ego/gocc` v0.10.0 (Apache-2.0) with embedded OpenCC dictionaries and `github.com/vcaesar/cedar` v0.50.1 (BSD-2-Clause) for local t2s conversion. Original license texts are included under application-licenses/gocc/ and application-licenses/cedar/. No extra runtime or online translation service is required.
