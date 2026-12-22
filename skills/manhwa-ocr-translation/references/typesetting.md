# Dàn chữ Việt từ Photoshop Tool Preset

## Khi nào chạy

Nếu người dùng cung cấp TPL hoặc gốc bộ có một tệp `.tpl`, dàn chữ là một phần bắt buộc của quy trình. `start` nhận diện TPL trước mỗi lượt, ghi mã băm và số preset ngang vào ngữ cảnh SQLite. Nếu có nhiều TPL, dùng lựa chọn đã chốt trong sổ hoặc hỏi khi không xác định được. Truyền cùng `--tpl "<đường dẫn>"` cho cả hai lệnh `start`. Thiếu TPL đã yêu cầu, font hoặc reviewer thì báo nháp và nêu rõ vướng mắc. Nếu không có TPL và không được giao dàn chữ, dùng đầu ra cũ.

Chạy từ gốc bộ sau khi thực hiện quy trình [bộ nhớ và TXT](series.md). Cần Python 3.9+, `python -m pip install "Pillow>=10.4" fonttools`. TPL chứa thông số, không chứa các tệp font. Tìm TTF, OTF hoặc TTC trên máy, ưu tiên `--font-dir "<thư mục>"` nếu được cung cấp. Không tải hoặc thay font âm thầm. Ghi quy ước preset theo vai, PPI, nền tối, stroke, ngoại lệ vào sổ và các fact `rule` đã xác nhận để tra ở chương sau.

## 1. Khi OCR

```sh
python "<skill>/scripts/series.py" start tau-dem chuong_01 --mode ocr --order 10 --tpl "thoai.tpl"
# Hoàn tất TXT, regions và kiểm chéo tọa độ theo regions.md trước.
python "<skill>/scripts/series.py" typeset tau-dem chuong_01 --images "chapter 1" --plan
```

Đọc `QA/_work/chuong_01/typeset/presets.json`. ID là vị trí thật trong thư viện, tính cả công cụ khác. Đọc tên và thuộc tính của **đúng TPL này**. Không đoán ID từ ví dụ. Dùng preset ngang cho chữ Việt. Xem ảnh và ngữ cảnh trước khi gán từng mục trong `OCR/chuong_01_type_plan.json`. Chạy lại sinh `plan.template.json` trong thư mục làm việc, giữ nguyên bản đang biên tập. Khi nguồn thay đổi, đo lại và đối chiếu trước khi chuyển quyết định cũ.

| kind | Dấu hiệu và cách chọn |
|---|---|
| dialogue | Thoại thường trong bóng. Dùng kiểu Chính hoặc tương đương của bộ. |
| thought | Độc thoại có chuỗi hạt, lời nghĩ không phát ra. Phân biệt trong bóng và ngoài bóng. |
| emphasis | Tăng âm lượng, nét đậm nghiêng, bóng gai. So độ mạnh và nhân vật, tránh suy từ mỗi dấu chấm than. |
| whisper | Lời phụ nhỏ, nói khẽ. Chọn biến thể trong, sát hoặc ngoài bóng đúng vị trí. |
| fear | Nét run, tâm trạng hoảng hoặc kinh dị có căn cứ từ cảnh. |
| narration | Lời dẫn, thời gian, mở hoặc kết chương, khung vuông. |
| device | Điện thoại, radio, màn hình. Giữ nhất quán theo thiết bị. |
| title, handwriting, print | Tiêu đề, chữ viết tay, chữ in. Giữ tương quan cỡ và chức năng. |
| sfx, other | Chỉ xử lý khi thuộc phạm vi OCR. Ghi rõ căn cứ nếu không có mẫu trùng chức năng. |

Một dòng OCR có một ID đơn vị. Mỗi mảnh vật lý có một mục `0001-01`, `0001-02`… Bóng đôi có hai khoang vẫn là **hai đơn vị**, kể cả chung đuôi. Giữ thứ tự của skill nguồn. Không tự thêm, bỏ, gộp hoặc đổi lời. Không dịch trước khi được giao.

- **Bóng thoại đôi** phải có cùng mã `double_balloon` duy nhất trong chương. Ví dụ đặt `"double_balloon": "D09-1"` ở cả `0024-01` và `0025-01`. Nếu một khoang bị cắt qua nhiều ảnh, gắn mã đó cho mọi mảnh. Mỗi mã phải thuộc đúng hai đơn vị OCR khác nhau. Bóng đơn giữ `null`. Xem đường viền, eo nối và đuôi trên ảnh gốc, không ghép theo khoảng cách hay số thứ tự. Khi dàn lại, đối chiếu danh sách cặp trong báo cáo OCR và ghi chú chương với từng eo nối trên ảnh, kể cả bóng méo, bóng sát lề và lời ngập ngừng. Bổ sung hoặc sửa mã trước khi chạy, ngay cả khi hai cỡ đã bằng nhau. Ghi lại lý do khi nhận diện khác báo cáo cũ. Thiếu căn cứ thì giữ nháp.
- Giữ nguyên `page` và `source_bbox`. Đây là rìa mực OCR để xóa. Tuyệt đối không nới vùng xóa cho vừa lời Việt.
- Đo mới `safe_bbox` trên ảnh gốc theo thân của **đúng khoang**, loại đuôi, eo nối, bóng kế, nét tranh, mặt người và đường khung. Dùng pixel `[x0,y0,x1,y1)`. Chọn `shape` là `ellipse` cho bóng tròn/dài hoặc `rect` cho ô chữ. Với bóng méo, khoanh một hình nội tiếp bảo thủ. Với chữ ngoài bóng, lấy khoảng trống theo bố cục, bám điểm neo gốc. Vùng an toàn phải giao với nguồn. Không mặc định sao chép kích thước cột tiếng Nhật.
- Ghi `kind`, `preset_id`, `reason` nêu chứng cứ cụ thể. Đặt `ppi` của chương theo tài liệu Photoshop hoặc yêu cầu. Nếu thiếu thông tin, dùng 72 và ghi rõ giả định. Không suy DPI từ bề rộng ảnh. `pt × ppi / 72 = px`, preset px giữ nguyên số px. Tệp có nhiều độ phân giải thực cần chuẩn hóa quy ước trước khi chốt.
- Mặc định giữ RGB và tỉ lệ preset. Với bóng đen dùng chữ trắng không viền khi phù hợp quy ước. Khi cần có thể đặt `color`, `stroke_color` dạng `#RRGGBB`, `stroke_px` nguyên, `padding` px, `align` bằng `center`, `left` hoặc `right`. Ghi lý do. Hiệu ứng layer Photoshop ngoài dữ liệu TPL không tự có trong preset.

Ví dụ một mục đã điền, ID chỉ minh họa.

```json
{"page":"001","source_bbox":[310,98,351,238],"safe_bbox":[237,72,421,275],"shape":"ellipse","kind":"dialogue","preset_id":33,"reason":"Bóng tròn, người nói bình tĩnh, cùng kiểu với câu trước."}
```

Chạy `check ... --ocr-only` để tạo `QA/_work/<mã>/typeset/plan.review.template.json`. Sub-agent đo độc lập và ghi `QA/OCR/<mã>.typeplan.review.json` theo mục 3. Chạy lại check. Dừng ở bản kế hoạch nếu chỉ được giao OCR.

## 2. Sau khi dịch

```sh
python "<skill>/scripts/series.py" start tau-dem chuong_01 --mode translation --order 10 --tpl "thoai.tpl"
# Đối chiếu từng cặp TXT, sửa và kiểm chéo lời Việt.
python "<skill>/scripts/series.py" typeset tau-dem chuong_01 --images "chapter 1"
```

Nếu dịch từ OCR đã có mà chưa lập kế hoạch, chạy lại bước 1 với nguồn đã kiểm. Dùng cùng `--manifest`, `--polished` (khi trau chuốt) và `--font-dir` trong các lệnh tương ứng, kể cả check/save. Mỗi dòng đích vẫn là một dòng trong TXT. Với một câu qua nhiều mảnh ảnh, điền `part` ở từng mảnh trong kế hoạch, ghép bằng một khoảng trắng phải khớp nguyên văn câu đích. Không lặp cả câu ở từng mảnh. Nếu không thể chia an toàn, giữ nháp và báo vướng mắc.

### Nét chữ và nhấn giọng

- Chọn lại vai, cỡ và điểm neo khi bản dịch làm rõ sắc thái. Đo bằng font thực, giữ tỉ lệ ngang/dọc, tracking và nghiêng của TPL. Kiểm cmap với chữ Việt NFC, tên PostScript, họ, kiểu và `resolved_font` thực tế. Đọc ở kích thước phát hành rồi phóng lớn để kiểm dấu và khoảng rỗng của a, e, ơ, ư.
- **Mặc định tắt đậm giả** trong cả PNG và thông số chữ chuyển sang Viewer. Vẫn giữ mặt chữ Bold thật. Nếu cần nhấn, chọn biến thể thật trong TPL hoặc dùng cỡ và nghiêng có chủ ý. Không suy ra cần đậm chỉ từ dấu !. Trường hợp đặc biệt mới đặt `"faux_bold": true` kèm lý do, chỉ dùng với mẫu đã bật đậm giả và mặt chữ không đậm sẵn. Kiểm riêng độ dày sau khi Photoshop vẽ lại.
- Chữ đen trên bóng trắng hoặc chữ trắng trên nền đen thường dùng `"stroke_px": 0`. Trên nét tranh chỉ thêm viền tương phản vừa đủ tách chữ. Viền mẫu có chênh lệch dưới 24 ở cả ba kênh RGB so với màu mực bị bỏ tự động. Nếu kế hoạch chủ động đặt độ dày dương cho viền như vậy, sửa màu hoặc bỏ viền trước khi chạy tiếp. Không sửa TPL gốc.

### Chọn hình khối và ngắt câu

1. Xem toàn trang ở cỡ đọc. Đo tỉ lệ rộng/cao **thân khoang** đã loại đuôi. Khi dàn lại, gỡ khóa `lines` và `size` cũ nếu người dùng chưa chốt riêng. Giữ nguyên ID, lời, thứ tự và các cặp bóng. Không dùng một khung cho cả hai khoang.
2. Chọn dạng theo hình và nhịp. Trong elip tròn hoặc cao, thử quả trứng với một hoặc hai dòng giữa rộng nhất, hai vai biến đổi từ từ, đầu và cuối ngắn hơn. Tránh kiểu đồng hồ cát, bậc thang, dòng giữa rỗng hoặc dòng cuối xòe rộng. Bóng cao thử nhiều dòng ngang xếp dọc. Chẳng hạn so “Là tớ! / Kei đây / mà!” với cách dàn hai dòng. Không xoay ký tự Việt. Bóng rộng có thể dùng một hoặc hai dòng cân nhau. Ô dẫn chữ nhật ưu tiên các dòng gần đều và ranh giới câu. Lời dẫn chiếm riêng trang như đề từ có thể dùng `title` khi có căn cứ từ tranh và phải chừa họa tiết. Không ép tiếng kêu ngắn hoặc tên riêng thành hình trứng.
3. Đọc thành tiếng, giữ tên riêng, từ ghép và cụm nghĩa. Dùng `"keep_together": ["người hùng", "quái vật."]` trong mục kế hoạch nếu lời có đúng hai cụm đó. Mỗi cụm từ hai tiếng trở lên, khớp nguyên văn cả hoa thường và dấu câu trong phần dịch của chính mảnh. Mọi lần xuất hiện đều được giữ liền. Không khóa cả câu dài hoặc tự thêm gạch nối. Khi không vừa, kiểm lại vùng, font và quyết định bảo vệ cụm.
4. Công cụ so nhiều phương án ngắt tại khoảng trắng theo độ rộng font và tỉ lệ khoang. Điểm xét nhịp câu, độ đầy ngang và dọc, chỗ lõm giữa hai dòng dài, vị trí dòng rộng nhất, độ dốc hai vai và số dòng một từ. Đo lại mực sau khi vẽ, so thêm cỡ lân cận. Nếu cần chốt thủ công, đặt `lines` là mảng dòng mà khi nối bằng một khoảng trắng sẽ khớp nguyên văn. Không cắt cụm đã bảo vệ. Chỉ giữ ngắt tay đẹp hơn thực sự trên ảnh. Luôn để TXT nguyên dòng.

### Cỡ và vị trí

- **Tự chọn cỡ theo từng khoang.** Lấy font, tỉ lệ, tracking, màu và nghiêng từ TPL. Bỏ qua cỡ mẫu và khoảng dòng cố định trong TPL. Không điền `size` khi dàn tự động. Khi dàn lại bản cũ, bỏ trường này nếu chỉ sao từ mẫu. Chỉ giữ `size` để khóa cỡ do người dùng chốt riêng, theo đơn vị pt hoặc px của preset. Khóa vượt khoang phải báo lỗi.
- **Cỡ chữ hai khoang chênh tối đa 2 pt**, kể cả khi khác preset, độ dài hoặc cách nhấn giọng. Dùng `max(size_pt) − min(size_pt) ≤ 2` trên mọi mảnh của cùng cặp. Ở 72 ppi, 2 pt bằng 2 px. Ở 144 ppi, 2 pt bằng 4 px. Công cụ đo từng khoang trước, sau đó giới hạn cỡ của khoang lớn hơn và vẽ lại chữ, ngắt dòng, khoảng dòng, tâm và khung. Không gộp hai lời, không sửa số cỡ trên JSON đã vẽ. Nếu cỡ khóa, sàn dễ đọc hoặc vùng an toàn xung đột, dừng và rà lại cả cặp.
- Dùng bề rộng trang và vai lời làm mốc để tiếng ngắn không phình quá khổ. Ví dụ ở trang rộng 1284 px, mốc thoại thường là 42,5 px, lời nhỏ 28 px và nhấn mạnh 67 px. Thoại một từ trong elip hoặc tối đa bốn tiếng trong khung chữ nhật rộng ít nhất gấp đôi chiều cao có thể tăng tới khoảng 4% bề rộng trang theo cạnh ngắn của khoang. Cỡ thực tế phụ thuộc cả không gian trống và nét của font. Thử theo bước 0,5 px, so thêm các cỡ gần đó để tránh chồng nhiều dòng một từ. Khoảng dòng tính lại từ cỡ thực và nới khi dấu hoặc viền sắp chạm nhau. Với đậm giả, chừa thêm 6% chiều ngang khối mực vì Photoshop có thể nới bước chữ khi chỉnh sửa. Không bóp méo font.
- **Căn theo thân bóng.** Xác định lại bốn mép thân khoang và tâm trên ảnh gốc. Chừa phần đuôi, eo nối, góc bị cắt và vùng tranh. Nếu chữ còn quá nhỏ, kiểm tra xem có lấy nhầm cột OCR làm khoang không. Bóng elip mặc định căn giữa dù mẫu căn trái. Khối chữ căn theo rìa mực có dấu và viền, dịch nhẹ theo trọng tâm alpha tối đa 2,5% mỗi chiều nếu còn chỗ. Nếu dịch làm chữ chạm đường cong thì ưu tiên tâm hình học. Đối chiếu bằng mắt khi thân bóng méo.
- Chừa lề từ mép khoang tới **mực thật** ít nhất 2 px và 6% cạnh ngắn với elip, 4,5% với hình chữ nhật. Bốn góc mỗi `line_boxes` phải nằm trong hình đã trừ lề. `type_bbox` tính thêm 2 px trong suốt quanh mực, phải nằm trong `safe_bbox`. Không đè chữ hoặc vùng xóa khác. `optical_center` là ước lượng trọng tâm mực, `baseline_y` là đường cơ sở dòng đầu theo pixel gốc.
- Đọc thành tiếng từng cụm và so với các bóng cùng vai trên trang. Chữ bé giữa bóng rộng, lệch tâm, dòng đơn liên tiếp, tên bị ngắt vụn hoặc dấu Việt chạm nhau đều phải xem lại. Chốt `lines` theo cụm nghĩa nếu bố cục tự động chưa tự nhiên, để công cụ tự tính lại cỡ. Giữ nguyên TXT và số khoang.
- Không vừa thì xem lại tâm, vùng nội tiếp, ngắt câu, mẫu cùng vai và cỡ. Nếu phải sửa lời, quay lại khâu dịch và duyệt lại. Không hạ sàn, thu nhỏ vô hạn hoặc giả mạo thông số. Dùng bản nháp mới sau mọi thay đổi.

## 3. Nghiệm thu độc lập

Giữ nguyên [quy trình kiểm chéo](independent-review.md) cho OCR và dịch. Giao sub-agent khác kiểm thêm 100% bố cục. Trước khi xem phương án, reviewer đọc trang gốc, đo khoang và chọn vai/preset độc lập từ TPL. Sau đó kiểm từng ID, kể cả trang im lặng và mảnh nối.

Reviewer xác định độc lập các bóng đôi trên ảnh và điền `double_balloon` vào cả phiếu kế hoạch và phiếu dàn chữ. Kiểm tra cả cặp bị bỏ sót và hai bóng đơn bị ghép nhầm. Ghi hai ID, cỡ pt của mỗi khoang và độ chênh thực tế vào báo cáo sau khi dàn. Nếu một bên đổi, kiểm lại cả hai. Không PASS khi thiếu cặp hoặc vượt 2 pt. Công cụ chỉ tự cân các cặp đã đánh dấu.

Đọc `layout_flags.json` cạnh bản nháp, kể cả khi đã khóa dòng. `pinched_middle` báo lõm giữa, `wide_edge` báo đầu hoặc cuối phình, `flat_in_tall_chamber` báo khối dẹt trong khoang cao, `underfilled` báo diện tích chữ nhỏ, `fragmented` báo nhiều dòng đơn và `faux_bold` báo đậm giả. Với mỗi ID được nêu, so ít nhất một cách dàn khác và ghi lý do sửa hoặc giữ vào báo cáo. Ví dụ một cột độc thoại rất hẹp có thể phải dùng dòng đơn để còn đọc được. Không thu chữ để hết cờ. Danh sách rỗng vẫn cần kiểm toàn bộ trang.

1. Xem trang gốc, bản dịch, trang `*.guides.png` (cam là OCR, xanh lá là vùng an toàn, xanh dương là type), `*.preview.png` và PNG trong suốt từng ID ở 100% và 4×. Preview mô phỏng vùng xóa bằng màu viền, không dùng để thay ảnh thật. Trên nền phức tạp, đối chiếu thêm bản đã xóa thực tế khi có. Kiểm riêng đường bao, dấu trên/dưới, nét nghiêng, viền, độ tương phản và khoảng thở.
2. So người nói, sắc thái, nhịp xuống dòng, preset, font thật, cỡ, PPI, tâm, tránh vướng tranh và khoang bên cạnh. Chấm từng mục trong báo cáo Markdown theo 30 điểm đúng lời và vai, 25 preset và độ đọc, 25 hình học, 20 ngắt dòng và dấu. Chỉ PASS khi đủ 100. Ghi lỗi theo ID, sửa và kiểm lại phiên bản mới. Không để điểm trung bình bù lỗi.
3. Reviewer điền đúng mẫu `review.template.json` trong thư mục bản nháp `QA/_work/<mã>/typeset/<hash>/`. Ghi `reviewer`, từng trang PASS, từng ID gồm `page`, `preset_id`, `safe_bbox` đo độc lập, `status`, `note` nêu căn cứ. Ở bước kế hoạch, hộp độc lập phải chứa vùng an toàn đã chọn. Ở bước dịch, phải chứa toàn bộ khung type. Lưu phiếu cuối vào `QA/BAN_DICH/<mã>.typeset.review.json`. Reviewer không tự sửa file chính. Chưa đủ căn cứ hoặc không có sub-agent thì giữ PENDING. Không tự cấp duyệt hoặc chép hash mới vào phiếu cũ.
4. Chạy `series.py check tau-dem chuong_01 --images "chapter 1"`, xem các cờ `reviewed`. Check dựng lại bố cục, so mã băm và phiếu duyệt. Chỉ khi OCR, tọa độ, TXT dịch và bố cục đều đạt mới phát hành `BAN_DICH/<mã>_typeset.json`. File kèm vị trí, ngắt dòng, thông số, SHA-256 của nguồn, bản dịch, TPL, plan, font và PNG chữ trong suốt. Không nhúng file font. Chạy save theo quy trình bộ nhớ. Nếu đã phát hành bản cũ, không dùng tiếp khi đầu vào đổi.

Mở `*_regions.json` trong OCR Viewer, xóa chữ gốc rồi chọn **Thêm bản dịch** và `*_typeset.json`. Viewer ghép layer chữ theo pixel, không dàn lại. Bản Viewer có hỗ trợ chữ PSD dùng font PostScript, cỡ thực, đường cơ sở và khoảng dòng để tạo layer chữ có thể sửa trong Photoshop. Cần cài đúng font khi chỉnh sửa. Thay đổi trong PSD không tự ghi ngược vào TXT. Muốn cập nhật bản chuẩn thì sửa TXT hoặc kế hoạch, kiểm chéo và kết xuất lại.

## Căn cứ và giới hạn

Các hệ số là lựa chọn của công cụ. Đánh giá cuối dựa trên ảnh, ngữ cảnh và khả năng đọc. Các hướng dẫn dùng để đối chiếu gồm

- [Todd Klein](https://kleinletters.com/Blog/pen-lettering-for-comics/) và [Sara Oswald](https://github.com/saraoswald/lettering-tutorials/wiki/Text-Placement-and-Balancing) về hình khối, khoảng thở và cân chữ theo bóng.
- [Blambot](https://blambot.com/en-ca/pages/comic-book-grammar-tradition) và [Walter Ostlie](https://tips.clip-studio.com/en-us/articles/3751) về nhấn giọng, nhịp và độ đọc trên webtoon.
- [egaco](https://comic.smiles55.jp/guide/10094/), [Tôtus](https://guide.totus.pro/0c91fe75-a5be-42d6-8bac-dcc89279389d) và [Bublate tiếng Việt](https://bublate.com/vi/huong-dan/cach-typeset-truyen-tranh) về nhịp ngắt, lề và cách soát khi chuyển ngữ.
- [TypeR Studio](https://github.com/ScanR/TypeR-Studio/blob/9ce1cdeb351b0f74edf80c86543280cfdbd669cd/web/breaks.js#L462-L520) về tối ưu ngắt dòng theo độ rộng font.

Tham khảo [TypeR TPL](https://github.com/ScanR/TypeR/blob/c27dc837a7436a83a278182ec94c6f8a87480af2/app_src/toolPresetImport.js), [Smart Paste](https://github.com/ScanR/TypeR/blob/c27dc837a7436a83a278182ec94c6f8a87480af2/app_src/oneClick/layout.js), [solver](https://github.com/ScanR/TypeR/blob/c27dc837a7436a83a278182ec94c6f8a87480af2/app_src/oneClick/solver.js) và [TextShapeR](https://github.com/ScanR/TypeR/blob/c27dc837a7436a83a278182ec94c6f8a87480af2/app_src/textShapeR.js). Bản Python dùng FreeType qua Pillow và tìm ngắt dòng tiếng Việt cho hình chữ nhật hoặc elip do agent đo. Thuật toán khử răng cưa, đậm nghiêng và khoảng cách có thể khác Photoshop. Luôn so bằng mắt. TPL hỏng, trường chưa hỗ trợ, font thiếu glyph hoặc hình khoang không biểu diễn an toàn đều phải dừng nghiệm thu.
