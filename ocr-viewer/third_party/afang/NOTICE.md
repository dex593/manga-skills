## Gemini Web protocol reference

The Go implementation in internal/geminiapi learns from and adapts protocol field layouts documented by https://github.com/ntthanh2603/gemini-web-to-api at commit 0b172b2152399f26c40c0297fd1d08c2711896b1. It does not run that server or require Node.js.

Gemini request signing, the image-tool protocol field, and the full-size image download protocol were also cross-checked against https://github.com/zexadev/gemini-web2api-go at commit 928cacefeed35ad0990d8649d598dd2929c8a7a3.

MIT License

Copyright (c) 2025 Nguyễn Tuấn Thành

Copyright (c) 2026 gemini-web2api-go contributors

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
