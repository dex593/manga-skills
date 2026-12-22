# Manga Skills · OCR và dịch manga, manhwa, manhua sang tiếng Việt

Sáu [Agent Skills](https://agentskills.io/) hướng dẫn AI đọc từng trang, xác định thứ tự khung và bóng thoại, dịch theo ngữ cảnh rồi đối chiếu với tranh. Đầu ra gồm **TXT theo trang và JSON tọa độ từng vùng chữ**, phù hợp để biên tập hoặc chuyển sang bước dàn chữ.

**Một bộ truyện dùng chung một `BO_TRUYEN.sqlite3`.** Trước từng lượt OCR và dịch, agent tự tra các chương trước để áp dụng đúng tên, xưng hô, thuật ngữ và việc còn mở. Cần Python 3.9+ có mô-đun `sqlite3` cho quy trình này. Không cần cài máy chủ cơ sở dữ liệu.

**Mở agent ngay tại thư mục của một bộ truyện.** Ví dụ mở `a/` rồi yêu cầu xử lý `chapter 1/`. Cả sáu skill đặt DB, sổ, TXT và QA tại `a/` ngay từ chương đầu. Khi thêm `a/chapter 2/`, agent tự tra lại cùng DB. Thư mục chương con chỉ chứa ảnh gốc.

## OCR Viewer cho Windows

[Tải OCR Viewer cho Windows x64](https://github.com/dex593/manga-skills/releases/latest/download/OCR-Viewer-Windows-x64.zip) · [Hướng dẫn và phím tắt](ocr-viewer/README.md) · [Mã nguồn Go](ocr-viewer/)

Giải nén ZIP và chạy `OCR-Viewer.exe`. Lệnh `npx skills add` chỉ cài các skill. Ứng dụng chạy riêng và có hai bộ ví dụ để thử.

Bạn có thể mở trực tiếp ảnh, cả thư mục hoặc dự án `.afang`. Nhấn **T** để gõ trên ảnh, **B** để vẽ, **S** để dùng Clone Stamp và **E** để tẩy trên layer đang chọn. Brush và Clone Stamp dùng chung một layer trên mỗi ảnh. Nhấn **Ctrl + S** để lưu dự án hoặc **Ctrl + Shift + S** để lưu thành bản khác. Trong menu **Tệp**, bạn có thể xuất cả chương sang PNG hoặc PSD. Nếu ứng dụng đóng đột ngột, mở lại Viewer không kèm tệp để khôi phục phiên gần nhất.

1. Mở `OCR/chuong_01_regions.json` để xem thứ tự đọc. Kéo hoặc đổi kích thước khung để sửa tọa độ. Khi thả chuột, Viewer ghi vào JSON đang mở.
2. Xóa chữ nền đơn sắc theo vùng, trang hoặc cả danh sách. Với nền phức tạp, bạn có thể chọn gửi vùng ảnh tới Gemini qua Chrome.
3. Chọn **Thêm bản dịch** và mở `BAN_DICH/chuong_01_typeset.json`. Nhấp đúp để sửa lời, hoặc chọn nhiều vùng để chỉnh font, cỡ và viền. **Áp dụng** ghi vào tệp dàn chữ. Chọn **Lưu PSD** để xuất trang.

## Dàn chữ theo preset Photoshop

Đặt một tệp `.tpl` ở gốc bộ hoặc chỉ định tệp khi giao việc. Cài `python -m pip install "Pillow>=10.4" fonttools` và các font dùng trong preset. Cả sáu skill có cùng quy trình. Không có TPL và không yêu cầu dàn chữ thì các bước OCR, dịch và SQLite giữ nguyên.

> OCR và dịch chương 1 theo preset trong thoai.tpl. Tách từng khoang bóng đôi, chọn kiểu chữ theo ngữ cảnh, đo vùng đặt tiếng Việt, kiểm chéo từng layer và xuất file cho OCR Viewer.

1. Khi OCR, agent chạy `typeset ... --plan` sau khi có regions. Agent đo khoang và chọn preset từ thư viện thật. Kế hoạch được lưu ở `OCR/chuong_01_type_plan.json`. OCR đơn thuần không tự sinh bản dịch.
2. Sau khi dịch, `typeset` lấy font và kiểu từ TPL, tự tính cỡ chữ và khoảng dòng theo thân bóng, vai lời và bề rộng trang. Cỡ mẫu trong TPL không giới hạn kết quả. Công cụ đo rìa mực, căn giữa, ngắt dòng, kiểm va chạm và tạo ảnh duyệt. File chứa riêng vùng OCR, vùng an toàn và khung chữ Việt có dấu và viền. Sub-agent kiểm bản gốc và bản dàn chữ theo từng ID.
3. Khi mọi phiếu đạt, `check` xuất `BAN_DICH/chuong_01_typeset.json`. Trong OCR Viewer, mở regions, xóa chữ gốc rồi chọn **Thêm bản dịch**. File mang các layer chữ đã kết xuất, không cần cài font trên máy xem.

Bóng tròn ưu tiên khối chữ hình quả trứng. Bóng cao ưu tiên nhiều dòng ngắn xếp dọc, vẫn đọc tiếng Việt ngang. Ô dẫn dùng các dòng đều hơn. Khi dàn lại, gỡ khóa dòng cũ và dùng `"keep_together": ["người hùng", "quái vật."]` nếu các cụm này có trong lời Việt. Mặc định tắt đậm giả của TPL, giữ font Bold thật. Reviewer kiểm những chỗ có nguy cơ thắt eo, lọt thỏm, quá đậm hoặc tách vụn trong `layout_flags.json` cạnh bản nháp.

Xem [lệnh đầy đủ, chọn preset và phiếu duyệt](skills/manga-ocr-translation/references/typesetting.md).

## Cài nhanh

Cài [Node.js](https://nodejs.org/) từ **22.20.0** kèm npm và [Git](https://git-scm.com/downloads). Mở PowerShell, Terminal hoặc cửa sổ dòng lệnh của IDE rồi chạy lệnh sau để chọn skill và agent.

```sh
npx skills add dex593/manga-skills -g
```

Lần đầu, `npx` có thể hỏi xác nhận tải [Skills CLI](https://github.com/vercel-labs/skills). Cờ `-g` cài cho tài khoản hiện tại trên máy, dùng được ở nhiều dự án. Để cài riêng cho một dự án, mở terminal tại thư mục dự án và bỏ `-g`.

| Loại truyện | Nguồn thoại | Skill | Điểm cần kiểm tra |
|---|---|---|---|
| Manga | Nhật | [manga-ocr-translation](skills/manga-ocr-translation/SKILL.md) | Khung phải sang trái, chữ dọc, furigana và tên riêng. |
| Manga | Anh | [manga-en-vi-ocr-translation](skills/manga-en-vi-ocr-translation/SKILL.md) | Hướng của ấn bản, chữ Anh in hoa và chữ Nhật còn sót. |
| Manhwa | Hàn | [manhwa-ocr-translation](skills/manhwa-ocr-translation/SKILL.md) | Thứ tự cuộn dọc, Hangul, kính ngữ, tên Hàn và vai vế. |
| Manhwa | Anh | [manhwa-en-vi-ocr-translation](skills/manhwa-en-vi-ocr-translation/SKILL.md) | Điểm nối ảnh, tên Latin, danh xưng Hàn trong lời Anh và chữ Hàn còn sót. |
| Manhua | Trung | [manhua-ocr-translation](skills/manhua-ocr-translation/SKILL.md) | Chữ giản thể/phồn thể, bản ngang hoặc dọc, tên và thuật ngữ. |
| Manhua | Anh | [manhua-en-vi-ocr-translation](skills/manhua-en-vi-ocr-translation/SKILL.md) | Hướng của ấn bản, pinyin, vai vế, thuật ngữ và chữ Trung còn sót. |

Chọn theo loại truyện và **ngôn ngữ thoại thật trên ảnh**. Cả ba skill Anh–Việt chuẩn hóa câu in hoa do phông chữ, giữ tên và mã, chỉ lấy phần Anh của tiếng động có chú giải. Chữ và SFX nguyên tác còn sót bị loại khỏi TXT. Các skill dịch trực tiếp từ Nhật, Hàn hoặc Trung giữ chữ gốc để đối chiếu.

**Dùng thử ngay sau khi cài.** Mở thư mục chứa truyện bằng agent của bạn. Nếu trang truyện nằm trong thư mục `chapter 1`, gửi yêu cầu sau và thay tên thư mục nếu cần.

> Dùng manga-ocr-translation để OCR toàn bộ ảnh trong `chapter 1` theo thứ tự đọc manga. Sau đó dịch sang tiếng Việt, kiểm tra chéo từng bóng thoại và lưu `OCR/chuong_01_ocr.txt` cùng `BAN_DICH/chuong_01_trans.txt` trong thư mục gốc của bộ. Giữ nguyên ảnh gốc.

## Cài theo agent

Nếu muốn bỏ qua menu, chọn **một** trong các lệnh dưới đây. Cờ `-s "*"` chọn cả sáu skill, `-y` đồng ý cài và có thể thay thế bản cùng tên. Sao lưu trước nếu bạn đã tự chỉnh skill.

| Agent | Lệnh cài cả sáu skill |
|---|---|
| Codex | `npx --yes skills add dex593/manga-skills -g -a codex -s "*" -y` |
| Claude Code | `npx --yes skills add dex593/manga-skills -g -a claude-code -s "*" -y` |
| Gemini CLI | `npx --yes skills add dex593/manga-skills -g -a gemini-cli -s "*" -y` |
| Cursor | `npx --yes skills add dex593/manga-skills -g -a cursor -s "*" -y` |
| OpenCode | `npx --yes skills add dex593/manga-skills -g -a opencode -s "*" -y` |

Để cài cho nhiều agent trong một lần, liệt kê tên sau `-a`.

```sh
npx --yes skills add dex593/manga-skills -g -a codex claude-code gemini-cli cursor opencode -s "*" -y
```

Để chỉ cài một skill, chọn đúng tên sau `-s`. Có thể thay tên agent và skill trong các ví dụ dưới đây.

```sh
npx skills add dex593/manga-skills -g -a codex -s manga-ocr-translation
npx skills add dex593/manga-skills -g -a claude-code -s manga-en-vi-ocr-translation
npx skills add dex593/manga-skills -g -a gemini-cli -s manhwa-ocr-translation
npx skills add dex593/manga-skills -g -a cursor -s manhwa-en-vi-ocr-translation
npx skills add dex593/manga-skills -g -a opencode -s manhua-ocr-translation
npx skills add dex593/manga-skills -g -a codex -s manhua-en-vi-ocr-translation
```

### Cài từ ZIP

1. [Tải mã nguồn ZIP](https://github.com/dex593/manga-skills/archive/refs/heads/main.zip) và giải nén.
2. Mở terminal tại thư mục chứa `README.md` và thư mục con `skills`.
3. Chạy `npx skills add ./skills -g` rồi chọn agent. Nếu máy hạn chế tạo liên kết thư mục, thêm `--copy`.
4. Nếu cài thủ công, chép nguyên thư mục của từng skill vào thư mục skill mà agent hỗ trợ. Kiểm tra đường dẫn có dạng `<thư mục skills>/<tên skill>/SKILL.md`. Giữ cả `references`, `assets`, `scripts` và `agents`.

Với [Claude trên web](https://support.claude.com/en/articles/12512180-use-skills-in-claude), nếu tài khoản hỗ trợ tải skill, hãy nén riêng từng thư mục skill bên trong `skills/` rồi tải từng ZIP lên. Mỗi ZIP chứa một thư mục skill có `SKILL.md` ngay bên trong.

## Chuẩn bị truyện và dùng skill

- **Đọc ảnh.** Chọn model hỗ trợ hình ảnh. Cho agent quyền đọc ảnh và ghi TXT trong thư mục làm việc. Kiểm tra chính sách dữ liệu của dịch vụ trước khi gửi bản thảo riêng tư.
- **Thứ tự trang.** Đặt mỗi chương trong một thư mục, đặt tên ảnh theo thứ tự như `01.jpg`, `02.jpg`, `03.jpg`. Giữ cả bìa, trang đôi và trang không chữ nếu cần đối chiếu đủ bộ. Báo rõ nếu ấn bản đã lật hướng đọc.
- **Mẫu dịch.** Nếu đã có chương mẫu, bảng tên hoặc quy ước xưng hô, cung cấp đường dẫn và nói rõ file nào chỉ dùng tham khảo.
- **Kiểm chéo.** Quy trình đầy đủ cần agent phụ đọc được tranh để đối chiếu độc lập từng lô. Nếu môi trường thiếu khả năng này, yêu cầu ghi rõ phần chưa kiểm chéo. Bước đo và kiểm tọa độ cần [Pillow](https://pillow.readthedocs.io/en/stable/). Cài bằng `python -m pip install Pillow` trong môi trường của agent. Với AVIF, dùng phiên bản hỗ trợ đọc AVIF. Kiểm TXT rời và tra SQLite vẫn dùng thư viện chuẩn. Môi trường không chạy được Python hoặc không truy cập được DB chỉ có thể bàn giao bản nháp.

Trong Codex có thể gọi `$manga-ocr-translation` hoặc `$manga-en-vi-ocr-translation`. Trong Claude Code dùng `/manga-ocr-translation` hoặc `/manga-en-vi-ocr-translation`. Với agent khác, chọn skill trong giao diện hoặc nêu rõ tên trong yêu cầu.

### Mẫu yêu cầu

**Chỉ OCR**

> Dùng manga-ocr-translation để OCR ảnh trong `tap-01`. Chỉ chép nguyên văn, giữ thứ tự bóng thoại, tiếng động đọc được và mã trang. Ghi riêng những vùng mờ hoặc bị cắt. Chưa dịch.

**Dịch từ bản tiếng Anh**

> Dùng manga-en-vi-ocr-translation để OCR và dịch `chapter-02` sang tiếng Việt. Xác định hướng đọc từ tranh. Tham khảo cách gọi tên trong `BAN_DICH/chuong_01_trans.txt`. Không sửa chương mẫu.

**Manhwa**

> Dùng manhwa-ocr-translation để OCR và dịch `chapter 1` từ tiếng Hàn. So hai mép ảnh liên tiếp, giữ đúng sắc thái kính ngữ.

> Dùng manhwa-en-vi-ocr-translation để OCR rồi dịch `chapter 2` từ bản Anh. Tiếp tục dùng tên và xưng hô của chương trước.

**Manhua**

> Dùng manhua-ocr-translation để OCR và dịch `chapter 1` từ tiếng Trung. Giữ nguyên dạng chữ trong OCR, dùng Hán–Việt cho tên đã xác minh.

> Dùng manhua-en-vi-ocr-translation để OCR rồi dịch `chapter 2` từ bản Anh. Đối chiếu hướng khung và tên chiêu thức với chương trước.

**Rà bản dịch có sẵn**

> Dùng manga-ocr-translation để đối chiếu `BAN_DICH/chuong_03_trans.txt` với ảnh trong `chuong-03`. Kiểm tra người nói, câu phủ định, con số, xưng hô và các câu nối trang. Lưu bản chỉnh riêng cùng danh sách chỗ đã sửa.

**Lập hồ sơ nhân vật**

> Dùng manga-ocr-translation để lập hồ sơ nhân vật, bảng xưng hô hai chiều và tóm tắt chương từ ảnh và bản dịch đã đối chiếu. Tách chi tiết được xác nhận khỏi suy đoán.

## Bộ nhớ dùng chung khi sang chương

Gốc mặc định là thư mục làm việc ban đầu của agent (cwd). Quy tắc nằm trong `SKILL.md` và `scripts/series.py`, áp dụng cho mọi agent chạy được skill. Khi mở IDE tại `a/`, hãy dùng terminal của dự án. Agent dùng lệnh `root` trước khi ghi và giữ nguyên gốc tuyệt đối nếu đổi thư mục trong quá trình làm.

- Một bộ có nhiều chương hoặc tập vẫn dùng một DB. Nếu ảnh nằm ngoài dự án, chỉ rõ gốc bộ đã dùng.
- Nếu dự án là thư viện nhiều bộ, chọn riêng từng thư mục bộ, chẳng hạn `ThuVien/Bo A/` và `ThuVien/Bo B/`. Agent kiểm tra sổ, DB và tư liệu để phân biệt. Nếu còn mơ hồ, agent hỏi trước khi ghi.
- Nếu gặp DB cũ trong thư mục chương hoặc ở thư mục cha, xác minh trước khi tiếp tục. Không tự chuyển hoặc gộp lịch sử.
- **Cỡ chữ hai khoang của bóng đôi chênh tối đa 2 pt.** Đánh cùng mã `double_balloon` cho hai đơn vị trong `*_type_plan.json`. Skill cân cỡ theo PPI và kiểm lại khi duyệt. Với kế hoạch cũ, rà ảnh để bổ sung mã trước khi dàn lại.
- **Bóng thoại đôi luôn giữ hai dòng OCR và hai cặp dịch.** Giữ từng khoang dù chung đuôi, liền viền hoặc cùng một câu. Xem [ví dụ hai khoang](skills/manhwa-ocr-translation/references/examples.md#bóng-thoại-đôi-và-đường-cắt-ảnh).
- Ảnh cuộn dọc được đọc từ trên xuống. Chỉ nối các mảnh của cùng một khoang bị cắt qua hai ảnh. Ghi một lần dưới mã ảnh có chữ đầu tiên của khoang ấy, giữ cả hai header và ghi điểm nối vào QA. Cảnh báo `image_boundary` nhắc kiểm lại hai mép, không tự gộp lời thoại.

> Dùng manga-ocr-translation để OCR rồi dịch chương 2 trong `chapter 2`.

1. Agent xác định đúng bộ. Lần đầu, agent tạo SQLite trong thư mục bộ, tách biệt với thư mục cài skill. Sổ `GHI_CHU.md` ghi mã bộ và thứ tự chương.
2. Mỗi lần bắt đầu OCR, dịch hoặc trau chuốt, agent chạy `start` đúng chế độ và đọc tóm tắt, diễn biến, tên gốc, biệt danh, giọng nói, tính cách, quan hệ, cách xưng hô từng chiều, thuật ngữ, quy ước và việc cần làm. Lời kể và phỏng đoán có nhãn riêng. Chương sau không lọt vào ngữ cảnh chương trước.
3. Khi kiểm tra, công cụ đối chiếu lại SQLite. Thiếu lượt tra, nhầm bộ hoặc dữ kiện cũ đã thay đổi thì phải tra lại và rà phần liên quan. Công cụ kiểm đúng tên, thứ tự trang và từng dòng nguồn giữa OCR với bản dịch.
4. Sau khi duyệt, agent lưu tóm tắt, các cặp nguồn–Việt theo trang và dữ kiện có dẫn chứng. Chương sửa được lưu thành phiên bản mới. Chỉ OCR không tạo bản dịch giả. Tài liệu hướng dẫn agent thực hiện các lệnh này trong phiên làm việc, không cài dịch vụ chạy ngầm.

### Thư mục đầu ra của một bộ

```text
a/                               (thư mục mở agent)
├── chapter 1/                    (ảnh gốc)
├── chapter 2/                    (ảnh gốc chương tiếp theo)
├── BO_TRUYEN.sqlite3
├── GHI_CHU.md
├── OCR/chuong_01_ocr.txt
├── OCR/chuong_01_regions.json    (tọa độ theo ảnh gốc)
├── BAN_DICH/chuong_01_trans.txt
├── HO_SO/chuong_01_nhan_vat_va_tom_tat.txt
└── QA/
    ├── OCR/                      (ngữ cảnh, báo cáo và phiếu .regions.review.json)
    ├── BAN_DICH/                 (thêm dữ kiện .memory.json)
    └── tong_hop.json
```

Chỉ xuất hồ sơ TXT khi yêu cầu. Bản trau chuốt cần bảo tồn mẫu có đuôi `_trans_trau_chuot.txt`. Ảnh `001.jpg` luôn dùng `//trang 001`. Nếu một thư mục chứa nhiều chương, dùng danh sách ảnh đã đối chiếu theo [quy trình chi tiết](skills/manga-ocr-translation/references/series.md).

**Khi chuyển máy**, sao lưu thư mục bộ gồm DB, sổ, QA, TXT và ảnh lúc không có tiến trình ghi. Cập nhật skill không tự nhập lại truyện cũ. Muốn tiếp tục bộ đã dịch trước đây, cung cấp các tệp cũ và yêu cầu agent đối chiếu, nhập lần lượt từng chương đã duyệt. Không đưa DB riêng lên kho mã công khai.

## Tọa độ vùng chữ

Kể cả khi chỉ yêu cầu OCR, cả sáu skill xuất [JSON tọa độ](skills/manga-ocr-translation/references/regions.md) riêng cho từng chương. Mỗi dòng OCR có mã ảnh, số dòng trên trang, nguyên văn và một hoặc nhiều khung `bbox`. Mỗi hộp dùng pixel ảnh gốc `[x0, y0, x1, y1]`, gốc trên trái, không lấy mép phải và dưới. Phải bao trọn chữ, dấu, stroke, rìa khử răng cưa và bóng đổ thuộc chữ.

- Bóng đôi có hai đơn vị riêng. Một khoang bị cắt qua hai ảnh có hai hộp trên hai ảnh, vẫn chung một dòng OCR.
- Sub-agent đo lại từng vùng trên ảnh gốc, mở crop ít nhất 4×, đối chiếu bản cắt và ảnh có lề, ghi `QA/OCR/chuong_01.regions.review.json`. Sáu skill đều kiểm tra độ bao so với phép đo độc lập của reviewer. Bbox phải nới tối thiểu 2 px ngoài `ink_bbox` ở mỗi cạnh còn chỗ, tối đa 6 px. Ruby, antialias và stroke chạm mép đều phải sửa trước khi duyệt.
- Nếu ảnh, TXT hoặc tọa độ thay đổi, kiểm lại trước khi duyệt. Thiếu phiếu kiểm thì chỉ bàn giao nháp. Các chương cũ đã lưu không tự phát sinh tọa độ.

## Định dạng kết quả

Mặc định dùng UTF-8. Mã sau `//trang` khớp tên ảnh bỏ phần mở rộng. Mỗi khối chữ chiếm một dòng nguồn. Trang không chữ vẫn giữ dòng mã trang. Ví dụ sau minh họa hai trang, trong đó trang 02 không có chữ.

**Bản OCR** · `OCR/chuong_01_ocr.txt`

```text
//trang 01
おはよう！
もう行くの？

//trang 02
```

**Bản song ngữ** · `BAN_DICH/chuong_01_trans.txt`

```text
//trang 01
//おはよう！
Chào buổi sáng!
//もう行くの？
Đi luôn bây giờ à?

//trang 02
```

Năm skill còn lại có cùng cấu trúc, với câu Hàn, Trung hoặc Anh ở dòng nguồn. Ghi chú và báo cáo kiểm tra lưu riêng. Việc xóa chữ và vẽ lại nền thực hiện riêng trong trình biên tập ảnh.

## Lệnh dành cho người muốn kiểm tra thủ công

Thường chỉ cần gọi skill. Các ví dụ chạy từ thư mục bộ `a/`. Thay `<skill>` bằng đường dẫn tuyệt đối tới thư mục chứa `SKILL.md` của skill đã chọn. Trên Windows có thể dùng `py -3`, trên macOS/Linux dùng `python3`.

Kiểm tra gốc, khởi tạo một lần cho bộ mới, tra trước khi OCR. Ví dụ mã bộ là `tau-dem`.

```sh
python "<skill>/scripts/series.py" root --images "chapter 1"
python "<skill>/scripts/series.py" init tau-dem
python "<skill>/scripts/series.py" start tau-dem chuong_01 --order 10 --mode ocr
```

Sau khi có TXT OCR, tạo khung JSON. Agent điền tọa độ đã đo rồi chạy lệnh thứ hai để tạo ảnh cho reviewer. Khi có kết quả kiểm độc lập, chạy `check` và tra lại trước khi dịch.

```sh
python "<skill>/scripts/series.py" regions tau-dem chuong_01 --images "chapter 1"
python "<skill>/scripts/series.py" regions tau-dem chuong_01 --images "chapter 1" --preview
```

```sh
python "<skill>/scripts/series.py" check tau-dem chuong_01 --images "chapter 1" --ocr-only
python "<skill>/scripts/series.py" start tau-dem chuong_01 --order 10 --mode translation
```

Khi có bản dịch, chạy `check`. Chỉ chạy `save` sau khi hai báo cáo duyệt và tệp dữ kiện khớp bản đã duyệt. Xem [ví dụ dữ kiện, quy tắc duyệt và cách sửa chương](skills/manga-ocr-translation/references/series.md#4-ghi-bộ-nhớ-sau-mỗi-chương-dịch-đã-duyệt).

```sh
python "<skill>/scripts/series.py" check tau-dem chuong_01 --images "chapter 1"
python "<skill>/scripts/series.py" save tau-dem chuong_01 --images "chapter 1"
```

Tra trước chương 2. Có thể tìm tên, thuật ngữ hoặc một phần câu thoại.

```sh
python "<skill>/scripts/series.py" root --images "chapter 2"
python "<skill>/scripts/series.py" start tau-dem chuong_02 --order 20 --mode ocr
python "<skill>/scripts/series.py" find tau-dem Aki --before 20
```

**Gốc cụ thể.** Cú pháp cũ có đối số gốc vẫn dùng được. Ví dụ mở ở thư viện nhiều bộ, sau khi xác định bộ A, chạy `root --root "Bo A" --images "Bo A/chapter 1"` rồi truyền `"Bo A"` ngay sau `init`, `start`, `regions`, `check`, `save` hoặc `find`. Đường dẫn ảnh vẫn tính từ thư mục chạy lệnh. Nếu đã đổi thư mục, dùng đường dẫn tuyệt đối cho cả hai.

`check_manga_txt.py` vẫn dùng được để kiểm tra tệp rời theo quy ước cũ. Chỉ `series.py check` kiểm tra đồng thời cấu trúc chuẩn, thứ tự ảnh, nội dung trùng khớp với OCR và ngữ cảnh SQLite. Script không tự đọc tranh hoặc chấm chất lượng dịch. Xem các [bước kiểm chéo](skills/manga-ocr-translation/references/independent-review.md).

### Kiểm thử với dữ liệu giả lập

Từ thư mục gốc repo, chạy hai lệnh sau cho từng skill. Thay `manhwa-ocr-translation` bằng tên tương ứng trong bảng.

```sh
python skills/manhwa-ocr-translation/scripts/test_check_manga_txt.py
python skills/manhwa-ocr-translation/scripts/test_series.py
```

## Quản lý cài đặt

| Công việc | Lệnh |
|---|---|
| Xem các skill trong repo mà chưa cài | `npx skills add dex593/manga-skills --list` |
| Liệt kê skill đã cài cho tài khoản | `npx skills list -g` |
| Cập nhật các skill đã cài từ GitHub | `npx skills update -g manga-ocr-translation manga-en-vi-ocr-translation manhwa-ocr-translation manhwa-en-vi-ocr-translation manhua-ocr-translation manhua-en-vi-ocr-translation` |
| Gỡ cả sáu skill khỏi tài khoản | `npx skills remove -g manga-ocr-translation manga-en-vi-ocr-translation manhwa-ocr-translation manhwa-en-vi-ocr-translation manhua-ocr-translation manhua-en-vi-ocr-translation` |

Nếu trước đây chỉ cài hai skill manga, dùng lại lệnh `add` với `-s "*"` để thêm bốn skill mới. Nếu cài theo dự án, chạy lệnh trong thư mục dự án, bỏ `-g` khi liệt kê hoặc gỡ và dùng `-p` khi cập nhật. Với bản chép tay, tải lại rồi thay thư mục tương ứng sau khi sao lưu các thay đổi riêng.

### Khắc phục nhanh

| Hiện tượng | Cách xử lý |
|---|---|
| Máy không nhận `npx` | Kiểm tra `node -v`, `npm -v` và mở lại terminal sau khi cài Node.js. Nếu PowerShell chặn `npx.ps1`, dùng `npx.cmd`. |
| Agent chưa thấy skill | Kiểm tra đúng phạm vi cài, mở lại phiên agent và kiểm tra xem skill có bị tắt trong cài đặt không. |
| Agent chỉ thấy tên ảnh | Chọn model đọc được ảnh và kiểm tra quyền mở tệp. Thử với một trang trước khi giao cả tập. |
| Báo thiếu trang | So tên ảnh với mã `//trang`, kiểm tra trang trắng, hậu tố tên và thư mục đã truyền vào `--images`. |
| Không có agent phụ | Yêu cầu đánh dấu bản chưa kiểm chéo, lưu vị trí cần rà lại và dùng môi trường có hỗ trợ kiểm độc lập khi cần nghiệm thu. |

Tham khảo [hướng dẫn Skills CLI](https://github.com/vercel-labs/skills/blob/main/docs/commands.md), [quy trình kiểm chéo Nhật–Việt](skills/manga-ocr-translation/references/independent-review.md) và [quy trình kiểm chéo Anh–Việt](skills/manga-en-vi-ocr-translation/references/independent-review.md).
