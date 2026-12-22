# OCR Viewer

[Tải bản Windows x64](https://github.com/dex593/manga-skills/releases/latest/download/OCR-Viewer-Windows-x64.zip) · [Mã nguồn và các bản phát hành](https://github.com/dex593/manga-skills/releases)

Ứng dụng Windows x64 xem, chỉnh tọa độ và xóa chữ trên ảnh từ [manga-skills](https://github.com/dex593/manga-skills). Toàn bộ giao diện dùng Go và [MyGo Native UI](https://mygo.run/docs/ui). Chỉnh khung, xóa nền đơn sắc và lưu PSD chạy ngoại tuyến. Hai nút gửi Gemini và thao tác đăng nhập dùng mạng. Không cần WebView2, Python hoặc SQLite.

## Mở một chương

1. Giải nén ZIP Windows rồi chạy `OCR-Viewer.exe`. Nếu tự biên dịch, chạy `build\OCR-Viewer.exe` trong thư mục mã nguồn.
2. Nhấn **Mở JSON tọa độ** ở màn hình đầu, **Mở JSON / PSD** trên thanh công cụ hoặc kéo `OCR\chuong_01_regions.json` vào cửa sổ. Thử ngay với `Vi-du\OCR\chuong_01_regions.json` đi kèm bản phát hành.
3. Ứng dụng tìm ảnh cạnh JSON, ở gốc bộ truyện và trong các thư mục chương cùng cấp với `OCR`. Nếu chưa xác định được thư mục, chọn nơi chứa trực tiếp ảnh gốc. Có thể kéo cả JSON và thư mục ảnh vào cùng một lần.
4. Chọn ảnh bên trái. Khung cam là vùng đang chọn. Khi chỉ có OCR, nhấp đúp vào khung để phóng to. Khi đã nạp bản dịch, nhấp đúp vào khung chữ hoặc số thứ tự để sửa thoại ngay tại mức zoom hiện tại.

Ví dụ mở từ PowerShell khi đã ở thư mục chứa ứng dụng.

```powershell
.\OCR-Viewer.exe ".\Vi-du\OCR\chuong_01_regions.json" ".\Vi-du\chapter 1"
```

## Thao tác

| Thao tác | Kết quả |
|---|---|
| Ctrl + O, F5 | Mở JSON hoặc PSD, tải lại sau khi sửa bên ngoài |
| ←, → | Đổi ảnh theo thứ tự trong JSON |
| ↑, ↓ | Chọn vùng trước hoặc sau trên trang |
| Lăn chuột, phím + hoặc − | Zoom quanh con trỏ hoặc giữa khung nhìn |
| Giữ chuột trái trong khung rồi kéo | Dời cả vùng OCR hoặc chữ dịch, thả chuột để lưu vào JSON đang mở |
| Kéo từ khoảng trống trên ảnh | Di chuyển góc nhìn khi phóng to hoặc xem ảnh dài |
| 0, 1 | Vừa toàn ảnh, tỉ lệ 1 pixel gốc trên 1 pixel màn hình |
| Biểu tượng hai mũi tên ngang | Vừa chiều ngang, mặc định cho ảnh cao hơn ba lần chiều rộng |
| B, N | Bật hoặc tắt khung và số thứ tự độc lập |
| Biểu tượng sao chép | Chép `[x0, y0, x1, y1]` của vùng đã chọn |
| Bấm lời gốc ở cột phải | Chọn vùng và chép toàn bộ nội dung OCR vào clipboard, kể cả phần bị rút gọn |
| Kéo 8 nút quanh khung đang chọn | Đổi bbox trên ảnh gốc, thả chuột sẽ tự lưu đúng JSON |
| Xóa đơn sắc | Xóa phần chữ trên nền trơn của vùng đã chọn |
| Xóa đơn sắc cả trang | Xét toàn bộ khung trên trang, chỉ tô lại phần nền trơn |
| Xóa đơn sắc cả danh sách | Duyệt mọi ảnh trong JSON và xóa chữ trên phần nền trơn tại máy |
| Mũi tên cạnh dòng OCR | Thu gọn hoặc mở các layer của vùng |
| Thêm bản dịch | Nhập bố cục đã duyệt từ `BAN_DICH\*_typeset.json` cho cả chương |
| Nhấp đúp vào ô dịch, F2 hoặc bút chì | Sửa lời, chọn font, cỡ, màu, viền và cách bo thoại |
| Shift + bấm từng ô trên ảnh hoặc ở cột phải | Thêm hoặc bỏ từng vùng trong nhóm, giữ nguyên clipboard |
| Shift + kéo chuột trái trên ảnh | Quét chọn thêm các ô giao với khung kéo |
| Ctrl + Shift + `>` hoặc Ctrl + Shift + → | Tăng mỗi vùng chọn 1 pt, tự căn và lưu ngay |
| Ctrl + Shift + `<` hoặc Ctrl + Shift + ← | Giảm mỗi vùng chọn 1 pt, tự căn và lưu ngay |
| **Chọn cả trang** | Tích toàn bộ layer dịch trên trang, bấm lần nữa để bỏ chọn |
| Tích các layer dịch rồi bấm **Sửa hàng loạt** | Xem trước và đổi kiểu chữ theo vùng, trang, preset hoặc cả chương |
| Ctrl + Enter trong ô lời dịch | Ghi đè tệp `*_typeset.json` đang mở khi bản xem trước đã sẵn sàng |
| Biểu tượng mắt trên layer | Ẩn hoặc hiện riêng lần xóa hoặc bản dịch trong ảnh chính, ảnh cắt và PSD |
| Biểu tượng mắt cạnh **Thứ tự đọc và layer** | Ẩn hoặc hiện bản dịch của cả chương trong Viewer. Giữ trạng thái riêng của từng layer và giữ nguyên PSD |
| Gửi Gemini | Gửi phần cần xử lý của vùng đang chọn qua phiên Chrome |
| Gửi Gemini · Nền phức tạp cả trang | Gom phần nền phức tạp của trang hiện tại vào một ảnh ghép và gửi một lượt |
| ↓ | Nhập ảnh đã xử lý cho vùng đang chọn, hỗ trợ PNG, JPEG và WebP |
| Ctrl + Z, Hoàn tác | Hoàn tác xóa chữ trên ảnh. Tọa độ và chữ đã lưu vào JSON không có lịch sử hoàn tác |
| Lưu PSD | Lưu trang hiện tại thành PSD RGB 8-bit, mỗi vùng sửa có layer riêng |

## Hiểu kết quả

- Số trên khung là số thứ tự dòng trong toàn chương. Dòng trên trang tính từ 1. Hai khoang bóng đôi giữ hai số khác nhau. Một dòng qua hai ảnh có các mảnh như `3.1` và `3.2`. Trang trắng vẫn có trong danh sách.
- [JSON phiên bản 1](https://github.com/dex593/manga-skills/blob/main/skills/manga-ocr-translation/references/regions.md) dùng pixel ảnh gốc trước khi xoay EXIF. Gốc ở trên trái. Lấy cả cạnh trái và trên, loại cạnh phải và dưới. Nét khung vẽ phía ngoài. Ô ảnh cắt không hiển thị đường viền hoặc số đè lên nội dung.
- Chọn đúng tệp `*_regions.json` đã điền tọa độ. Ứng dụng từ chối khung trống, vượt biên hoặc trùng hoàn toàn, và kiểm tra SHA-256 cùng kích thước trước khi hiển thị ảnh. Mỗi ảnh phải khớp bản đã OCR, kể cả khi tên vẫn giống nhau.
- Hỗ trợ PNG, JPEG, WebP, BMP, TIFF và PSD có ảnh tổng hợp. Giới hạn 100 triệu pixel, 160 MiB mỗi tệp ảnh, 64 MiB JSON.
- Khi chỉ mở OCR, bật khung bằng **B**. Giữ chuột trái bên trong ô để dời cả khung hoặc kéo một trong tám nút màu cam để đổi kích thước. Thả chuột để lưu `units[].boxes[].bbox` vào `*_regions.json`, giữ các trường khác kể cả `ocr_sha256`. Nếu ghi thất bại hoặc JSON đã thay đổi bên ngoài, khung sẽ quay lại vị trí cũ. Nhấn F5 để đọc lại tệp.
- Tọa độ tính trên ảnh gốc. Khi sửa JSON, mã băm của tệp thay đổi. Cần duyệt QA lại các vùng đã sửa. Viewer không tự cấp phiếu duyệt.

## Thêm bản dịch đã dàn chữ

1. Dùng [quy trình dàn chữ của skill](https://github.com/dex593/manga-skills/blob/main/skills/manga-ocr-translation/references/typesetting.md) với TPL và font trên máy tạo bản dịch. Chọn tệp đã duyệt trong `BAN_DICH`. Tệp TXT, TPL và `*_type_plan.json` là đầu vào của skill.
2. Trong Viewer, mở `OCR\chuong_01_regions.json`. Xóa chữ gốc rồi bấm **Thêm bản dịch** ở cạnh **Lưu PSD**. Chọn `BAN_DICH\chuong_01_typeset.json`. Có thể kéo cả hai JSON cùng lúc, hoặc thả mỗi JSON bản dịch vào chương đã mở. Việc thêm bản dịch không tự xóa chữ gốc.
3. Xem từng nhánh chữ màu xanh ngọc. Di chuột để xem lời đã ngắt dòng, preset, font, cỡ, khoảng cách dòng, viền và tọa độ. Bấm mắt để so sánh với lớp bên dưới. Nhấn **B** và **N** để ẩn khung và số.
4. Bấm **Lưu PSD** cho từng trang. Mở PSD trong Photoshop, chọn layer `Type <số>` rồi dùng **Type Tool (T)** để sửa lời, cỡ hoặc font. Mỗi khoang có một layer chữ, kể cả khi đang ẩn. Cài đúng font để Photoshop giữ kiểu chữ khi sửa. Bản dịch cũ thiếu `baseline_y` dùng điểm đặt ước lượng theo dòng đầu. Dàn lại bằng skill mới để có đường cơ sở chính xác.
5. Khi chỉ xem, Viewer dùng PNG đã duyệt. PSD lưu kèm dữ liệu chữ Photoshop và ảnh ghép. Photoshop có thể vẽ lại dấu, viền và khoảng cách hơi khác khi sửa. Chỉnh trong PSD không tự cập nhật TXT hoặc JSON. Để thay bản chuẩn, sửa TXT hay kế hoạch rồi chạy lại skill và **Đổi bản dịch**. Nếu PSD cũ báo đổi bố cục hoặc thiếu font dù máy đã cài đúng font, mở lại hai JSON trong Viewer mới rồi xuất sang tên PSD khác. Giữ file Photoshop đã chỉnh tay để không mất các sửa đổi.


**Thử ngay** với thư mục `Vi-du-Typeset` trong bản Windows. Mở `OCR\chuong_01_regions.json` bên trong, nhấn **Xóa đơn sắc cả danh sách**, thêm `BAN_DICH\chuong_01_typeset.json` cùng bộ. Trang đầu có bốn vùng, trang kế tiếp trống. Xem ảnh minh họa `Ban-dich.png`.

- Khung `bbox` hiện tại trong `*_regions.json` xác định phần cần xóa. Trong `*_typeset.json`, `source_bbox` ghi lại khung OCR lúc dàn chữ, `safe_bbox` xác định khoang đặt lời và `type_bbox` bao trọn chữ dịch, viền và dấu. Di chuột lên layer để xem thông số. Khi xóa, Viewer chỉ đọc ảnh bên dưới layer dịch.
- Chữ được kết xuất sẵn trong JSON bằng font đã chọn. Viewer dùng đúng pixel đó trên máy khác mà không cần cài font. Mỗi lần nhập, Viewer kiểm tra mã băm JSON tọa độ, trang, ID, rìa mực từng dòng, khung chồng lấn và TXT song ngữ nếu nằm cạnh bản dịch. Giới hạn 128 MiB cho JSON dàn chữ và 100 triệu pixel cho toàn bộ layer chữ.
- Bạn có thể kéo hoặc giãn khung OCR rồi **Thêm bản dịch** từ tệp đã có. Nếu đang xem chữ dịch, bấm **×** cạnh **Đổi bản dịch** để gỡ chữ trước khi chỉnh khung OCR. Viewer giữ các layer xóa. Lưu PSD trước khi tải lại, gỡ hoặc đổi bản dịch nếu muốn giữ trạng thái ẩn và hiện.
- Khi mã băm thay đổi, Viewer đối chiếu lại bằng tọa độ gốc của từng vùng trong bộ nhớ. Nếu chỉ khung OCR thay đổi, Viewer giữ vị trí, lời và kiểu chữ đã dàn. Mở bản dịch không ghi đè hai tệp. Nếu khác ảnh, dòng OCR, thứ tự hoặc có chữ lấn vùng khác, Viewer báo lỗi. Vẫn cần duyệt lại các vùng đã sửa khi chạy quy trình QA của skill.
- Khi đã nạp bản dịch, giữ chuột trái trong khung chữ đang hiện rồi kéo. Thả để ghi đè vị trí vào `*_typeset.json`. Viewer giữ nguyên vùng xóa và lưu độ dịch của khoang dàn trong `viewer_offset` để lần sửa sau tự căn ở chỗ mới. Bạn có thể kéo qua khung OCR cũ và phần trong suốt của layer khác. Viewer chặn chữ vượt ảnh hoặc nét chữ, dấu, gạch chân hay viền của hai bản dịch đè lên nhau. Kiểm tra viền bóng bằng mắt.

### Chỉnh cỡ ngay trên ảnh

Bấm chọn một ô, giữ **Shift** để chọn thêm. Bấm vào chỗ trống để bỏ nhóm. Khi có ô được tích, các phím chỉnh cỡ và hai nút **A−**, **A+** áp dụng cho cả nhóm. Khi không có ô được tích, chúng áp dụng cho ô đang chọn. Dùng phím dấu phẩy và dấu chấm trên bàn phím để nhập `<` và `>` cùng **Ctrl + Shift**.

Mỗi ô tăng hoặc giảm từ cỡ riêng, giữ kiểu bo và tự chọn lại số dòng. Viewer đặt cỡ mới theo pt, căn lại quanh tâm khoang hiện tại và ghi thẳng vào `*_typeset.json`. Với ô quá sát chữ, Viewer có thể nới đều khoang dàn theo mức tăng và lưu phần nới vào `viewer_outset_px`. Bật **Tự căn** trong trình sửa để trở về khoang ban đầu. Kiểm tra lại mép bóng khi tăng cỡ. Nếu một ô không vừa, đè lên chữ khác hoặc không thể cân bóng đôi trong 2 pt, cả lượt chỉnh giữ nguyên.

## Sửa thoại và chọn font

1. Sau **Thêm bản dịch**, nhấp đúp vào khung chữ hoặc số trên ảnh. Bạn cũng có thể chọn vùng rồi nhấn **F2**, bấm **Sửa thoại** hoặc bấm phần chữ xanh ngọc trong cột phải.
2. Nhập lời Việt. Bấm **Đậm**, **Nghiêng**, **Gạch chân** ở đầu cửa sổ để bật hoặc tắt từng kiểu. Viewer ưu tiên biến thể có sẵn trong họ font, mô phỏng đậm hoặc nghiêng khi thiếu và lưu kiểu chữ vào layer văn bản PSD. Bật **Tự căn** để chọn cỡ theo từng khoang, hoặc nhập cỡ cụ thể theo pt. Hai nút − và + thay đổi 0,5 pt mỗi lần. Viewer đo chữ theo PPI của từng vùng. Cỡ trong preset chỉ dùng để tham khảo.
3. Bấm ô màu để đổi màu chữ và màu viền. Chọn màu RGB với độ đục 100%. Đặt **Viền** từ 0 đến 32 px, 0 để bỏ viền. Nên dùng viền trắng cho chữ đen trên nền tranh. Viewer báo khi hai màu quá gần nhau.
4. Chọn **Kiểu bo** và **Số dòng**. Rê chuột lên các mẫu cạnh bản xem trước để đọc cách ngắt dòng. Bấm mẫu để dùng số dòng đó. Bật **Trên ảnh** để xem trên nền hiện tại. Nếu chưa xóa chữ gốc, chữ gốc vẫn hiện.
5. Bấm **Áp dụng** hoặc nhấn **Ctrl + Enter** trong ô nhập. Viewer **ghi đè trực tiếp `*_typeset.json` đang mở**. **Hủy** hoặc **Esc** bỏ thay đổi chưa áp dụng. Nếu JSON thay đổi bên ngoài, nhấn **F5** để tải lại. **Ctrl + Z** chỉ hoàn tác xóa ảnh. Muốn cập nhật PSD, bấm **Lưu PSD** trên từng trang đã sửa.

Xem ví dụ trong `Sua-thoai.png` của bản Windows.

### Thư viện preset

- Bấm **Nạp .tpl** hoặc kéo thả tệp Photoshop vào cửa sổ. Danh sách giữ thứ tự và số ID gốc của các preset chữ, kể cả các mục cùng tên, thiếu font hoặc dùng công cụ dọc. Các công cụ khác như cọ không xuất hiện nên ID có thể nhảy số. Mục **Dọc → lấy font** dùng font của preset dọc để dàn tiếng Việt theo hàng ngang.
- Khi chưa nạp TPL, danh sách chỉ có preset từng dùng trong chương, xếp theo ID. Viewer nhớ đường dẫn TPL đã chọn tại `%LOCALAPPDATA%\OCR-Viewer\last-preset.txt`. Đổi bộ truyện dùng TPL khác thì nạp lại tệp của bộ đó.
- Tìm bằng số ID như `#33`, tên preset hoặc tên font, có thể gõ không dấu. **Font máy** liệt kê font đã cài theo tên. TPL cung cấp tên font, độ nghiêng, tỉ lệ và khoảng chữ. Cần cài font thật trên máy. Viewer bỏ cờ đậm giả mặc định trong TPL và cảnh báo nếu thiếu ký tự tiếng Việt.

### Cách bo thoại

| Kiểu | Cách dàn |
|---|---|
| Theo khoang | Dựa vào tỉ lệ và hình dạng `safe_bbox` của từng vùng |
| Cân bằng | Ưu tiên bề ngang tương đối đều, hơi rộng ở giữa |
| Quả trứng | Ưu tiên phần giữa đầy và hai đầu thu dần |
| Cao, Rộng | Ưu tiên khối chữ cao hơn hoặc trải ngang hơn, vẫn đọc tiếng Việt từ trái sang phải |
| Elip, Hình thoi, Đường sin | Lần lượt bo tròn nhẹ, thu nhọn và thu theo đường cong sin |
| Chữ nhật | Ưu tiên dòng đều nhau cho lời dẫn hoặc ô vuông |

**Số dòng** cho phép tự chọn hoặc đặt 1–32 dòng. Lời quá ngắn, cụm từ cần giữ liền hoặc giới hạn của khung có thể khiến một số cách bo cho cùng kết quả. Viewer gộp khoảng trắng và xuống hàng nhập tay, đo độ rộng từng chữ và tìm cách ngắt phù hợp. Khi sửa một vùng, Viewer gợi ý tối đa ba phương án vừa khoang. Đổi kiểu bo giữ nguyên hình thật của khoang, padding, tọa độ xóa và thứ tự đọc. Hai khoang cùng `double_balloon` luôn tách riêng, chênh tối đa 2 pt. Nếu phải chỉnh thêm khoang đi cùng, bản xem trước báo số khoang đó. Hai cỡ cố định xung đột sẽ chặn lưu.

Phần dàn chữ Go tham khảo [cách chia dòng của TypeR Studio](https://github.com/ScanR/TypeR-Studio/blob/5d910d86093179ef400f3b8f20a1ee51bb531476/web/breaks.js#L466-L515) và [cách đánh giá dáng chữ của TextShapeR](https://github.com/ScanR/TypeR/blob/c27dc837a7436a83a278182ec94c6f8a87480af2/app_src/textShapeR.js#L1183-L1260). Viewer dùng số đo font cục bộ và quy tắc ngắt cụm tiếng Việt.

### Sửa kiểu chữ hàng loạt

1. Tích từng layer chữ hoặc bấm **Chọn cả trang** ở đầu cột phải. Số bên cạnh cho biết đã chọn bao nhiêu vùng, kể cả layer bị thu gọn hay ẩn. Bấm **Sửa hàng loạt**.
2. Chọn **Vùng đã chọn**, **Trang này**, **Cùng preset trong chương** hoặc **Cả chương**. Phạm vi cùng preset dựa trên ID, tên và font ban đầu của vùng mẫu. Kiểm tra số vùng cạnh ô phạm vi.
3. Tích những thuộc tính muốn đổi. Khi chỉ chỉnh **Viền** hoặc **Màu chữ**, Viewer giữ nguyên font, cỡ, vị trí, ngắt dòng và giãn dòng từng vùng. Viền được vẽ phía sau toàn bộ lời thoại nên có thể nối giữa các dòng cùng ô. Nếu viền vượt khoang, vượt ảnh hoặc chạm chữ ô khác, giảm viền hoặc tích **Cỡ** và bật **Tự căn** để dàn lại.
4. Bấm riêng từng nút **Đậm**, **Nghiêng**, **Gạch chân** để chuyển lần lượt giữa **Giữ**, **Bật** và **Tắt**. **Giữ** dùng kiểu của từng vùng hoặc của font vừa chọn. **Bật** và **Tắt** áp dụng cho cả nhóm.
5. Cuộn lưới **Xem trước** để xem từng vùng theo thứ tự đọc, gồm cả khoang đôi cần cân thêm. Rê chuột để xem lời, font, cỡ và giãn dòng. Bật **Trên ảnh** để xem nền từng trang, bấm **Xem lớn** để phóng to lưới. Khi chưa chọn thuộc tính hoặc có lỗi, lưới hiện **Bản đang lưu**.
6. Bấm **Áp dụng**. Viewer kiểm toàn bộ các vùng trong lượt sửa trước khi thay tệp một lần. Khi có lỗi, chỉnh thông số hoặc thu hẹp phạm vi. Không có vùng nào được lưu riêng lẻ trong lượt bị lỗi.

Xem ví dụ trong `Sua-hang-loat.png` và `Xem-truoc.png` của bản Windows.

Mỗi vùng sửa có cờ `viewer_edited`. Ảnh, JSON tọa độ, TXT song ngữ, kế hoạch dàn, SQLite và phiếu QA vẫn giữ nguyên. Các mã băm đầu vào tiếp tục chỉ tới bản nguồn. Trước khi chạy lại skill, đồng bộ lời sửa sang TXT để tránh mất thay đổi và duyệt lại bản dàn mới.

## Xóa chữ và lưu kết quả

1. Mở JSON tọa độ trước khi thêm bản dịch. Nhấp đúp vào vùng để kiểm tra nét chữ, furigana và đường viền. Kéo các nút cam nếu cần. Thả chuột là lưu tọa độ vào JSON đang mở.
2. Nhấn **Xóa đơn sắc cả trang** để xử lý ngoại tuyến. Vùng **Hỗn hợp** có cả phần nền trơn lẫn nền phức tạp. Viewer chỉ tô lại phần trơn. Có thể dùng **Xóa đơn sắc** cho một vùng.
3. Nhấn **Gửi Gemini · Nền phức tạp cả trang** để gửi các phần phức tạp còn lại. Nút này cũng dùng được trước khi xóa nền trơn. Nếu không còn phần phức tạp, ứng dụng không gửi yêu cầu. Muốn xử lý một vùng, chọn vùng đó rồi nhấn **Gửi Gemini**.
4. Xem lại nét vẽ ở tỉ lệ 1:1. Trong **Thứ tự đọc và layer**, mỗi vùng có các nhánh **Đơn sắc** và **Gemini** theo từng lần xóa. Nhấn dòng có biểu tượng mắt để so sánh với ảnh trước khi sửa. **Ctrl + Z** hoàn tác lượt xóa gần nhất trên trang. Đổi trang rồi quay lại vẫn giữ các layer và trạng thái ẩn, hiện.
5. Nhấn **Lưu PSD** cho từng trang trước khi đóng hoặc tải lại. Ảnh gốc được giữ nguyên. PSD có layer `Original`, từng layer `Clean <số>` hoặc `Gemini <số>` và ảnh tổng hợp. PSD RGB 8-bit chưa nén, tối đa 30.000 px mỗi chiều và 160 MiB.

**Xóa đơn sắc cả danh sách** nằm ở cuối cột trái. Viewer duyệt từng ảnh theo JSON, bỏ qua trang trống, phần nền phức tạp và vùng có layer đã ẩn. Mỗi trang hiện số layer bên dưới tên ảnh. Chạy lại không nhân đôi các layer đơn sắc đã có ở cùng tọa độ. Nếu ảnh lỗi, Viewer báo tên ảnh lỗi đầu tiên và vẫn xử lý các ảnh hợp lệ.

Trong lúc chạy, nhấn **Hủy** ở cột trái để bỏ toàn bộ lượt đang xử lý. Sau khi xong, đổi trang để kiểm tra, hoàn tác hoặc lưu PSD từng trang. Lệnh này không gửi Gemini, không ghi lên ảnh gốc hay JSON. Các layer chưa lưu chỉ tồn tại trong phiên làm việc.

Cách xuất chữ dựa trên [TypeR Studio](https://github.com/ScanR/TypeR-Studio/blob/9ce1cdeb351b0f74edf80c86543280cfdbd669cd/web/psd.js) và [đặc tả PSD của Adobe](https://www.adobe.com/devnet-apps/photoshop/fileformatashtml/). Viewer ghi `TySh` và `EngineData` cho từng layer, đồng thời ghi `Txt2` cho toàn tài liệu. Mỗi layer chữ trỏ đến đúng nội dung và khung riêng. Tên PostScript lấy từ preset Photoshop. PSD không nhúng tệp font.

PSD giữ cả layer đang ẩn và trạng thái hiển thị của chúng. Có thể kéo PSD vào cửa sổ để xem ảnh tổng hợp. Khi lưu lại từ PSD có sẵn, các layer, mask và chữ Photoshop ban đầu được gộp vào `Original`. Chỉ phần sửa trong phiên hiện tại có layer riêng. Muốn thao tác theo vùng OCR, mở JSON trỏ tới đúng ảnh và SHA-256.

Nút **↓** nhận ảnh cắt đã xử lý thủ công, tối đa 32 MiB và 24 triệu pixel. Chọn đúng vùng và giữ nguyên khung hình của ảnh cắt. Viewer chỉ ghép pixel trong mask, từ chối ảnh lệch tỉ lệ quá 10%.

### Đăng nhập Gemini như plugin Photoshop Afang

1. Cài Chrome. Mở **Gemini ▾** ở góc trên phải. Khi máy đã có cấu hình Afang, Viewer ưu tiên hồ sơ đó và đọc lựa chọn nguồn Gemini của Afang. Có thể chọn **Hồ sơ riêng OCR Viewer** để dùng đồng thời với plugin.
2. Chọn **Gemini Web** để theo dõi trực tiếp thao tác gửi trong Chrome. **Gemini Web API** dùng giao thức web của Afang, nên lượt gửi có thể không xuất hiện trên trang Chrome đang mở. Cả hai dùng phiên Chrome đã đăng nhập, không cần API key.
3. Chọn **Xem hồ sơ Chrome đang dùng** để xem hoặc sao chép đường dẫn thực tế. Hồ sơ Afang mặc định ở `%LOCALAPPDATA%\GeminiPhotoshopBridge\chrome-profile\Default`. Nếu đã cấu hình hồ sơ riêng trong Afang, Viewer dùng đường dẫn đó. Hồ sơ riêng OCR Viewer ở `%LOCALAPPDATA%\OCR-Viewer\Gemini\chrome-profile\Default`.
4. Chọn **Đăng nhập bằng Chrome** để đăng nhập trực tiếp với Google. Chọn **Hiện Chrome** để kiểm tra tài khoản. Trước khi bấm gửi, đóng cửa sổ kiểm tra hoặc phiên Chrome khác đang dùng cùng hồ sơ. Viewer lưu lựa chọn tại `%LOCALAPPDATA%\OCR-Viewer\gemini.json`.
5. Chọn thao tác gửi trong cột phải. Chrome mặc định chạy ẩn cho cả **Gemini Web** và **Gemini Web API**. Bấm **Hiện Chrome** trên bảng tiến trình để xem phiên đang chạy, rồi **Ẩn Chrome** để tiếp tục xử lý trong nền. Tránh đóng cửa sổ bằng dấu × khi đang chờ ảnh.
6. Khi cần đăng nhập, Viewer hiện Chrome và chờ tối đa 5 phút. Sau khi đăng nhập xong, cửa sổ tự ẩn. Mỗi lượt xóa mới đều bắt đầu ở chế độ ẩn. Xóa đơn sắc chạy tại máy, không mở Chrome.

### Theo dõi tiến trình

- Bảng trên ảnh hiển thị trạng thái, email do Gemini cung cấp và một đồng hồ tính bằng giây. Đồng hồ chạy từ lúc bấm gửi đến lúc ghép xong, dừng khi hoàn tất, gặp lỗi hoặc hủy. Nhấn × để đóng bảng.
- Nếu chưa đọc được email, Viewer báo rõ. Nếu tài khoản thay đổi trong lúc xử lý, Viewer dừng và bỏ qua kết quả.
- Nếu Gemini giữ yêu cầu trong ô soạn hơn 5 giây liên tục khi chưa xử lý, Viewer hiện Chrome và tiếp tục đợi. Kiểm tra đúng ảnh và nội dung. Chỉ bấm **Gửi** một lần trong Chrome nếu yêu cầu vẫn chưa được gửi. Giữ nguyên mã đầu câu để Viewer nhận đúng ảnh. Viewer không tự gửi lại.
- Nếu Google yêu cầu xác nhận, đọc nội dung trước khi đồng ý. **Hủy** hoặc đổi trang sẽ ngừng nhận kết quả. Lượt đã gửi có thể vẫn dùng hạn mức tài khoản.

### Ghép ảnh và khôi phục

Viewer dùng trực tiếp `ClearSheet`, `Render` và `Restore` trong mã Go của Afang tại `third_party/afang/internal/imageproc/sheet.go`. Các nét gần nhau được gom thành cụm, thêm tối đa 24 px ngữ cảnh quanh các ô chứa nét rồi bố trí trên nền xám. Mỗi lượt gửi một ảnh vuông 1024 hoặc 2048 px. Khi có nhiều cụm, Afang chọn lưới để tận dụng diện tích ảnh.

Chỉ gửi khi bạn có quyền gửi ảnh tới Google. Ảnh gửi có thể chứa hình vẽ và chữ xung quanh. Mask, tọa độ gốc và bố cục ghép được giữ tại máy. Viewer kiểm tra mã lượt trả lời, loại ảnh sai định dạng hoặc lệch khổ vuông quá 2%, rồi đặt từng cụm về đúng vị trí. Chỉ pixel nằm trong mask mới được ghi vào layer. Ảnh sinh có thể thay đổi chi tiết, nên kiểm tra lại trước khi lưu.

Giới hạn Afang cho hình chữ nhật bao các vùng cần ghép và phần ngữ cảnh là 16.777.216 pixel, tối đa 32.768 px mỗi chiều. Nếu trang cuộn quá dài, gửi từng vùng. Lựa chọn thủ công một vùng giới hạn phần cắt ở 4.194.304 pixel.

### Cách nhận diện nền trơn

Viewer chuyển thuật toán [TypeR Studio – textmask.js](https://github.com/ScanR/TypeR-Studio/blob/9ce1cdeb351b0f74edf80c86543280cfdbd669cd/web/textmask.js) sang Go. Ứng dụng dùng khung OCR trong JSON làm phạm vi cho phép sửa. Không cần chạy mô hình dò chữ của TypeR.

- Ngưỡng màu trội 56% ở viền chỉ dùng để tìm nét chữ. Mask được nới theo kích thước trang rồi tách thành cụm. Nếu cả cụm không đạt, Viewer thử chia nhỏ thêm như `areasOf`.
- `plainOf` kiểm tra dải nền quanh từng cụm. Cần ít nhất 12 mẫu gần, ít nhất 85% mẫu trong phạm vi 2 px và 60% mẫu toàn dải khớp nền, sai số trung bình của mẫu gần khớp nền không quá 5 mức màu. Thuật toán thử cả nền một màu và nền chuyển sắc mượt, phát hiện chấm lặp, giữ đường kẻ và nét viền nối từ ngoài vào.
- Viewer bảo vệ phần chồng với khung khác, giới hạn vùng phân tích và bỏ qua vùng quá dày cạnh hoặc có họa tiết lặp trong mask. Đây là bộ lọc bổ sung cho đầu vào chỉ có khung OCR. Một số nét mảnh hoặc nền phức tạp vẫn cần kiểm tra bằng mắt.

## Biên dịch trên Windows

Cần [Go](https://go.dev/dl/) từ 1.27.5 và các mô-đun trong `go.mod`. Mở PowerShell tại `manga-skills\ocr-viewer` hoặc thư mục chứa `go.mod` trong ZIP mã nguồn. Giữ nguyên `third_party/afang` cạnh `go.mod` khi sao chép mã nguồn. Tham khảo [MyGo](https://mygo.run/docs/getting-started#install). Bản này dùng `ui.View` và `ui.Painter`, toàn bộ giao diện nằm trong tệp Go.

```powershell
go mod download
go test ./...
go build -trimpath -ldflags="-s -w -H=windowsgui" -o build/OCR-Viewer.exe .
```

Kiểm tra đầy đủ bằng `ohmygo audit`, `ohmygo fix --apply`, `ohmygo gate`. Bật CGO và dùng trình biên dịch C hỗ trợ MinGW khi chạy kiểm tra race trên Windows. Tệp phát hành chạy độc lập với CGO tắt.
