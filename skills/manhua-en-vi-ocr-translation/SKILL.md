---
name: manhua-en-vi-ocr-translation
description: "OCR và dịch manhua nguồn tiếng Anh sang tiếng Việt theo chương hoặc tập. Bản Anh trung gian hoặc gốc, chuẩn hóa chữ hoa theo câu và loại chữ cùng SFX tiếng Trung còn sót. Xác định thứ tự cuộn dọc hoặc trang in, rà bóng cắt giữa ảnh, trau chuốt, lập hồ sơ và kiểm chéo. Tự tra SQLite của bộ trước từng lượt OCR và dịch. Xuất tọa độ JSON và kiểm chéo từng vùng chữ gồm cả viền. Chọn font TPL, dàn chữ Việt và kiểm chéo bố cục."
---

# OCR và dịch manhua Anh–Việt

Tạo bản dịch rõ nghĩa, đúng người nói, tự nhiên và nhất quán qua nhiều chương; mỗi đoạn phải truy ngược được về ảnh và nguyên văn. Skill này chứa đủ phương pháp làm việc cho một dự án mới, không phụ thuộc cuộc trò chuyện đã tạo ra skill.

Đây là quy trình dành cho agent có khả năng đọc ảnh. Không phải một engine OCR tự chạy, và không bảo đảm hết lỗi chỉ nhờ kiểm tra bằng mã.

**Tiếng Anh là ngôn ngữ nguồn cần dịch sang tiếng Việt.** Không kế thừa quy tắc giữ nguyên toàn bộ lời Anh từ một dự án dịch tiếng Trung. Chỉ giữ tên, mã hoặc lời có dụng ý ngôn ngữ theo chứng cứ và quy ước cụ thể. Nếu bản Anh là bản dịch trung gian, ghi giới hạn ấy; không tự nhận đã kiểm nghĩa với nguyên tác chưa có.

**OCR giao dùng cách viết bình thường:** hoa đầu câu, `I`, tên riêng và chữ viết tắt; bỏ kiểu IN HOA cả câu do font. Giữ nguyên mã/mật khẩu nhạy hoa/thường và dấu hiệu kiểu chữ có chức năng trong cốt truyện. Bản thô giữ riêng để truy vết; xem [quy tắc chuẩn hóa OCR](references/ocr-workflow.md).

**Bản tiếng Anh: không OCR chữ hoặc SFX tiếng Trung còn trong ảnh**, kể cả thoại, lời dẫn, biển hiệu, chữ nền và chú thích chữ nhỏ. Không chép, phiên âm hay dịch bù phần ấy vào file OCR hoặc TXT dịch. Nếu có bản dịch/chú giải tiếng Anh đi kèm, chỉ lấy phần tiếng Anh trong phạm vi được giao. Phần Trung được loại có chủ đích, không tính là thiếu OCR; vẫn giữ header của mọi trang.

**Hướng đọc.** Với manhua cuộn dọc, đọc từ trên xuống. Bản ngang hiện đại thường đọc trái sang phải trong từng hàng. Bản in có thể đi từ phải sang trái, nhất là khi chữ xếp dọc. Kiểm tra hướng thực tế của ấn bản, kể cả trang đôi. Không suy hướng khung từ giản thể hay phồn thể. Mở [hai mép ảnh liền nhau](references/ocr-workflow.md) trước khi chốt thứ tự.

**Bóng thoại đôi luôn giữ hai đơn vị.** Hai khoang có chữ riêng vẫn là hai dòng OCR và hai cặp nguồn–Việt theo thứ tự đọc, dù dính viền, có eo nối, chung đuôi, cùng người nói, lặp chữ hoặc nối thành một câu. Đọc cả câu để hiểu, chia lời Việt theo từng khoang. Nếu hai bên viền thu hẹp về đường cắt rồi mở rộng lại quanh cụm chữ thứ hai, kiểm tra eo nối ngay ở mép. Khi chưa rõ, giữ riêng hai phần và đánh dấu trong QA.

**Ảnh cắt ngang một khoang.** Chỉ khi xem cả hai mép và xác nhận đó là cùng một khoang thì ghép các mảnh của riêng khoang ấy dưới mã ảnh chứa chữ đầu tiên. Giữ header ảnh sau và ghi cả hai mã vào QA. `image_boundary` chỉ nhắc kiểm ảnh, không yêu cầu gộp.

## Bắt buộc trước mỗi chương

**Mọi agent dùng thư mục làm việc ban đầu của phiên (cwd) làm gốc bộ**, kể cả khi chỉ có một chương. Giữ đường dẫn tuyệt đối trước khi đổi thư mục. Chạy `python "<skill>/scripts/series.py" root --images "chapter 1"` từ cwd ban đầu, thay tên thư mục theo thực tế. Mở phiên tại `a/` thì ảnh ở `a/chapter 1/`, còn SQLite, sổ, TXT, hồ sơ và QA đều ở `a/`. Chỉ chọn gốc khác khi người dùng chỉ định hoặc xác định được bộ riêng trong dự án nhiều bộ. Nếu gặp DB cũ ở vị trí khác, đối chiếu trước khi ghi theo [quy tắc chọn gốc](references/series.md).

Đọc [chuẩn đầu ra và bộ nhớ SQLite](references/series.md) trước khi làm. Tự tìm đúng gốc bộ và mã bộ, dùng chung `BO_TRUYEN.sqlite3` cho mọi chương cùng bộ, kể cả khi đổi skill. Bộ mới chạy `scripts/series.py init` một lần. Không tạo DB mới để bỏ qua lịch sử có sẵn.

- **Trước mỗi lượt OCR** chạy `scripts/series.py start <gốc> <bộ> <chương> --order <thứ_tự> --mode ocr`. **Trước mỗi lượt dịch hoặc trau chuốt** chạy lại với `--mode translation`, kể cả đã tra ở bước OCR. Không chờ người dùng nhắc. Khi đổi chương hoặc tiếp tục phiên dở phải tra lại.
- Đọc kết quả, sổ, quy ước, việc cần làm, tên, quan hệ có hướng, giọng nói, biệt danh, thuật ngữ, tóm tắt và điểm chưa chắc. Tra `find` nếu cần. Ghi các lưu ý áp dụng vào báo cáo, đưa cho reviewer. Không thay lời gốc bằng dữ liệu trong DB.
- Ghi đúng cây đầu ra của [series.md](references/series.md), giữ nguyên mã ảnh, dùng `series.py check` ở mỗi bước. Sau từng chương dịch đã duyệt, tổng hợp tóm tắt và dữ kiện vào `.memory.json`, kiểm lại rồi chạy `series.py save` trước khi sang chương kế. Không lưu bản nháp làm chuẩn. Nếu thiếu công cụ, không đọc hoặc không ghi được DB, nêu rõ trạng thái chưa hoàn tất.

## Tọa độ bắt buộc khi OCR

- Đọc [quy trình tọa độ](references/regions.md). Mỗi lần OCR, kể cả chỉ OCR, tự lưu `OCR/<mã>_regions.json` riêng cạnh TXT. Đo từng vùng trên ảnh gốc, bao đủ mọi nét, dấu, viền stroke, bóng đổ và chữ nhỏ thuộc đơn vị. Dùng pixel gốc `[x0,y0,x1,y1]`. Giữ từng khoang bóng đôi riêng. Một khoang bị cắt có nhiều hộp theo từng ảnh.
- Chạy `series.py regions` sau khi chép TXT, điền tọa độ đã đo, chạy lại với `--preview`. Sub-agent độc lập phải mở ảnh gốc, đo lại rìa chữ và kiểm 100% hộp, ảnh cắt, vùng xung quanh và trang trắng. Ghi kết quả tại `QA/OCR/<mã>.regions.review.json`.
- Chỉ nghiệm thu OCR khi kiểm chéo nội dung **và** tọa độ đều đạt. Thiếu công cụ, chưa có người kiểm, chữ lọt ngoài hộp hoặc không đủ căn cứ thì giữ nháp, sửa và kiểm lại. Cần Pillow cho bước tọa độ.
- **Kiểm tra mép là bắt buộc:** mở crop ở ít nhất 4×, so với ảnh gốc rộng hơn, đo `ink_bbox` độc lập và nới tối thiểu 2 px ở mỗi cạnh còn chỗ. Ruby, antialias và stroke chạm mép phải bị từ chối và đo lại. Quy tắc này không gộp hoặc đổi số đơn vị của bóng thoại đôi.

## Dàn chữ khi có Photoshop Tool Preset

Đọc [quy trình typeset](references/typesetting.md) khi được giao dàn chữ hoặc có `.tpl`. Mặc định nhận một TPL ở gốc bộ, nếu được chỉ định thì thêm `--tpl` vào từng lệnh start. Khi OCR, sau khi đo regions chạy `series.py typeset ... --plan`, đọc danh mục thật và tự điền loại thoại, căn cứ, preset và khoang an toàn độc lập vào `OCR/<mã>_type_plan.json`. Sub-agent đo lại từng khoang. Chỉ OCR thì dừng ở đây sau khi check đạt.

**Hai khoang của một bóng thoại đôi chỉ được chênh tối đa 2 pt.** Ngay khi lập kế hoạch, gắn cùng mã `double_balloon` cho đúng hai đơn vị OCR và mọi mảnh của chúng. Giữ hai lời, hai vị trí riêng. Tự cân cỡ và dàn lại từng khoang. Sub-agent phải xác nhận cặp trên ảnh gốc và đối chiếu `size_pt` sau khi dàn. Không duyệt nếu thiếu cặp, ghép sai, chênh quá 2 pt hoặc tràn chữ.

Sau khi có TXT dịch, bắt buộc chạy `series.py typeset`. Lấy font và kiểu từ TPL, bỏ qua cỡ mẫu và khoảng dòng cố định. Mặc định để trống trường `size` bằng cách bỏ hẳn khóa này. Đo thân từng bóng, loại đuôi và eo nối. Tự chọn cỡ theo khoang, vai lời và bề rộng trang. Căn giữa theo mực thật kể cả dấu và viền. Bóng cao ưu tiên khối nhiều dòng ngang xếp dọc, bóng tròn bo quả trứng với giữa rộng, hai đầu thu dần. Ô dẫn ưu tiên nhịp đọc và dòng đều. Giữ cụm nghĩa bằng `keep_together`. Bỏ khóa `lines` cũ khi dàn lại rồi so các cách ngắt. Mặc định tắt đậm giả, giữ font Bold thật và tránh viền trùng màu chữ. Rà từng ID trong `layout_flags.json` trên trang và layer, kể cả ngắt tay. Ghi lý do nếu giữ ngoại lệ. Mỗi mảnh có `source_bbox`, `safe_bbox` và `type_bbox` riêng. Hai khoang bóng đôi luôn giữ hai đơn vị. Sub-agent đo và kiểm từng khoang, ảnh và layer. Chỉ phát hành `BAN_DICH/<mã>_typeset.json` qua check sau khi cả bản dịch và bố cục được duyệt. Không tự gán PASS.

## Khởi động đúng phạm vi

1. Đọc yêu cầu hiện tại, hướng dẫn trong dự án và các mẫu được người dùng chỉ định. Chốt chế độ: **chỉ OCR**, **dịch**, **trau chuốt** hoặc **hồ sơ/tóm tắt**; có thể kết hợp nếu được giao. Kiểm kê ảnh/OCR/bản dịch đã có, xác định chương cần làm, nơi lưu và file phải giữ nguyên. Yêu cầu chỉ OCR không tự bao gồm dịch hay viết hồ sơ.
2. Tiếp tục phần đang dở nếu có sổ theo dõi; không khởi động lại toàn bộ dự án sau khi mất ngữ cảnh.
3. Dùng sổ ghi chú của dự án hiện tại; nếu chưa có, lập từ [mẫu ghi chú](assets/project-notes.template.md). Số ảnh, tên file, ranh giới chương, tên nhân vật, xưng hô và diễn biến phải lấy từ tư liệu của chính dự án này. Các ô trống trong mẫu là thông tin cần xác định, không phải mặc định đã chốt.
4. Người dùng đã quyết định thì làm theo. Dùng định dạng thống nhất bên dưới. Chỉ đổi đầu ra khi người dùng yêu cầu rõ. Chỉ hỏi những điều thật sự cản trở; trong lúc chờ vẫn kiểm kê, đọc ảnh và làm các phần độc lập.
5. Không sửa đè bản mẫu/OCR gốc khi chưa có yêu cầu. Chỉnh bản đã giao trong phạm vi được giao; với bản mẫu dùng để học phong cách, tạo bản `_trau_chuot.txt` riêng.
6. Công cụ phải có trong môi trường hiện tại. Không giả định có OCR CLI, GPU, Python hoặc dịch vụ đám mây. Nếu đọc được ảnh bằng công cụ thị giác, có thể OCR trực tiếp. Không đọc được ảnh thì nói rõ giới hạn; bản chỉ dựa vào OCR chưa phải bản đã đối chiếu tranh.

## Chọn tài liệu theo công việc

- **Ảnh → OCR, hoặc OCR đáng ngờ:** đọc [quy trình OCR](references/ocr-workflow.md). Với OCR có sẵn, vẫn áp dụng phần thứ tự đọc, phạm vi ngôn ngữ và đối chiếu ảnh.
- **Dịch mới/tiếp nối mẫu/trau chuốt:** đọc [biên dịch và phong cách](references/translation-style.md); tra [ví dụ quyết định](references/examples.md) khi gặp lỗi tương ứng.
- **Hồ sơ nhân vật, xưng hô và tóm tắt từng chương:** đọc [hồ sơ chương](references/chapter-profiles.md), dùng [mẫu TXT](assets/chapter-profile.template.txt) nếu chưa có mẫu dự án.
- **Trước khi giao bất kỳ chương nào:** dùng [biên tập và nghiệm thu](references/quality-and-delivery.md).
- **Sau mỗi lô OCR/dịch/trau chuốt:** bắt buộc dùng [kiểm tra chéo bằng sub-agent](references/independent-review.md): đối chiếu từng đơn vị, chấm điểm, sửa và kiểm lại đến khi đạt. Đọc quy trình trước khi chia lô.
- **Cần hiểu căn cứ phương pháp hoặc giải quyết xung đột giữa trôi chảy và trung thành:** đọc [nguồn và giới hạn](references/sources.md). Đây là tài liệu phương pháp, không phải kho câu để sao chép.

## Phương pháp chung và quy ước từng dự án

Áp dụng yêu cầu hiện tại và những quy ước còn hiệu lực của **cùng dự án**; học các điểm chưa được quy định từ mẫu được chỉ định. Không tự kế thừa thiết lập của truyện khác. Khi thiếu một lựa chọn biên tập, chọn theo bối cảnh và ghi rõ là đề xuất; chỉ hỏi nếu các lựa chọn khác nhau làm thay đổi đáng kể đầu ra.

Ghi các lựa chọn ảnh hưởng xuyên chương vào sổ:

| Lựa chọn | Căn cứ cần lấy từ dự án |
|---|---|
| Phạm vi ngôn ngữ | Dịch lời Anh; loại chữ/SFX Trung khỏi OCR và TXT dịch; chốt cách xử lý các ngoại ngữ khác và dấu hiệu chuyển ngôn ngữ |
| Phiên bản và hướng đọc | Bản Anh gốc hay bản dịch trung gian; hướng trang/khung thực tế, không suy từ tiếng Anh |
| Tên riêng | Cách viết trong bản Anh, dạng chính thức, thứ tự họ tên; chỉ chuyển hệ khi có chứng cứ và quy ước |
| Xưng hô và giọng | Từng chiều nói, quan hệ, thời điểm; cách gọi người thân theo mẫu và bối cảnh |
| Giọng và trình bày | Mức khẩu ngữ, đặc trưng từng nhân vật, dấu câu và yêu cầu bổ sung |
| Đầu ra | Giữ nguyên mã ảnh và cây chuẩn trong series.md, ghi phạm vi SFX/chữ nền |

Phương pháp dùng chung: đọc cả chữ và tranh; xác minh tên bằng chứng cứ; giữ tác nhân, phủ định, mức chắc chắn và giọng; rà nghĩa rồi đọc riêng tiếng Việt trọn chương. Sửa lặp vụng trong câu và cả đoạn, nhưng phân biệt điệp có chức năng. Diễn đạt gọn không được làm mất ý hoặc đổi quan hệ. OCR giữ nguyên chữ nguồn, không áp dụng các lựa chọn biên tập tiếng Việt lên nguyên tác.

**Ba nguyên tắc biên tập bắt buộc cho mọi dự án dùng skill:**
- Tránh lặp từ/cụm mang nghĩa trong một câu, hai câu liền nhau cùng dòng và các dòng nối cùng đoạn/lượt nói. Ưu tiên lược hoặc viết lại cấu trúc; không đổi thuật ngữ, tên riêng hay xưng hô chỉ để né lặp. Phân biệt lặp vụng với điệp có dụng ý của nguồn và giữ chức năng khi diễn đạt lại.
- Hạn chế tối đa “nó”. Ưu tiên lược chủ thể đã rõ hoặc tái cấu trúc; không thay bằng đại từ làm đổi thái độ, và không làm câu mơ hồ chỉ để bỏ từ.
- Rút các câu tự hỏi/suy nghĩ cho tự nhiên: “tôi tự hỏi…” thường thành câu hỏi trực tiếp; “tôi nghĩ…” được xử lý theo ý kiến, suy đoán, niềm tin hay ý định thực tế. Không thay máy móc thành “liệu”, “hình như” hoặc làm đổi mức chắc chắn.

Áp dụng cả khi tạo bản dịch, trau chuốt và viết hồ sơ/tóm tắt tiếng Việt. Phần chỉ OCR phải giữ nguyên lời của tác giả.

## Vòng làm việc mỗi chương

1. Kiểm kê trang và chốt ánh xạ tên ảnh ↔ số trang TXT. Với cả tập, xác nhận ranh giới chương bằng trang tiêu đề/mục lục; tính cả bìa, phụ lục và tên ảnh có hậu tố đặc biệt.
2. Xem toàn bộ ảnh theo thứ tự; xác định cảnh, người nói, thời điểm. OCR hoặc hiệu đính OCR, đánh dấu chữ chưa chắc.
3. Chốt tên riêng, quan hệ xưng hô và thuật ngữ mới dựa trên bằng chứng; cập nhật sổ ngay khi xuất hiện.
4. **Chỉ OCR:** đọc rà nguyên văn cùng ảnh, giữ tiếng vấp/điệp của tác giả; không áp dụng quy tắc trau chuốt tiếng Việt vào nguồn. **Dịch/trau chuốt:** xử lý từng đơn vị theo cảnh trước/sau; rà song ngữ về nghĩa, chủ thể, phủ định, số liệu, tên và ngoại ngữ; đọc phần Việt của lô để sửa nhịp câu, xưng hô và lặp, rồi đối chiếu lại các chỗ đổi ý/cấu trúc.
5. **Nếu có yêu cầu hồ sơ:** lập danh sách nhân vật xuất hiện/được nhắc, bảng xưng hô có hướng và tóm tắt theo tiến trình chương. Phân biệt sự kiện, lời kể, suy đoán và điều chưa giải đáp.
6. Sau mỗi lô OCR/dịch/trau chuốt đã lưu, giao một sub-agent khác kiểm độc lập từng câu/bóng với nguồn và chấm điểm. Agent chính sửa lỗi, reviewer kiểm lại phiên bản mới đến khi đạt; điểm trung bình không bù cho một đơn vị chưa đạt. Nếu không có khả năng kiểm độc lập, ghi đúng trạng thái chưa kiểm tra chéo.
7. Đọc liền toàn chương sau khi các lô đạt; reviewer kiểm phần nối và tính nhất quán. Kiểm tra cấu trúc đúng chế độ, độ phủ từng chương/toàn tập. Lưu bản cuối đã duyệt cùng báo cáo, lỗi còn mở nếu có và vị trí tiếp tục cụ thể.

Làm theo từng chương để giảm trôi nhân xưng. Nếu được giao nhiều chương, tiếp tục đến hết phạm vi; đừng dừng ở bản nháp chương đầu hoặc chỉ gửi kế hoạch.

## TXT bản dịch thống nhất

```text
//trang page_a
//I can't go tomorrow.
Mai tôi không đi được.
//See you!
Hẹn gặp lại!

//trang page_b
//Let's wait here.
Đợi ở đây nhé.
```

- UTF-8; một cặp nguồn–dịch cho mỗi đơn vị OCR đã chốt.
- `page_a`, `page_b` là mã giả minh họa cú pháp, phải thay bằng mã ảnh thực của dự án. Ví dụ giả định người trưởng thành xưng “tôi”, các câu Anh là lời thoại thông thường cần dịch; cách xưng thật phải lấy từ cảnh và mẫu.
- Bình thường mỗi nguồn một dòng `//`, ngay sau là một dòng đích; không thêm tên người nói, số thứ tự, nhận xét hay dòng “Bản dịch:” vào file giao nếu mẫu không có.
- Dòng nguồn giữ đúng từ ngữ, dấu câu và các ngôn ngữ thuộc phạm vi sau đối chiếu, không chứa phần tiếng Trung bị loại; chữ Anh chuẩn hóa theo quy tắc OCR, không để cả câu in hoa do font. Dòng đích chứa bản Việt hoặc phần cần giữ theo quy ước. Giữ OCR thô riêng để truy vết.
- Đúng một dòng trống giữa hai trang. Giữ nguyên tên ảnh bỏ phần mở rộng, kể cả số 0 đầu và hậu tố. Trang không chữ chỉ có header.
- Đọc [quy tắc giao file](references/quality-and-delivery.md) cho trang trắng, OCR thiếu, lỗi chưa xác minh và các định dạng mẫu khác.

**TXT chỉ OCR** dùng header tương tự nhưng nguồn không có tiền tố `//` và không có dòng Việt xen kẽ; xem mẫu trong [quy trình OCR](references/ocr-workflow.md). Hồ sơ/tóm tắt là file riêng, không chèn vào OCR hoặc bản thoại.

## Kiểm tra bổ sung cho TXT cũ

Bộ kiểm tra dưới đây phục vụ rà từng file rời. Khi bàn giao dùng quy trình bắt buộc tại [series.md](references/series.md).

`scripts/check_manga_txt.py` chỉ đọc TXT và danh sách tên ảnh. Mặc định kiểm tra bản dịch xen kẽ nguồn–đích; `--mode ocr` kiểm tra nguồn thuần. Có thể truyền nhiều file chương/phụ lục để kiểm tra độ phủ toàn tập. Không đọc chữ trong ảnh, tự sửa văn bản, xác định người nói hay chứng nhận đúng nghĩa.

Nếu có Python 3.9 trở lên:

```text
python "<skill>/scripts/check_manga_txt.py" "<chapter>_trans.txt" --images "<chapter-folder>" --report "<qa-report>.json"
python "<skill>/scripts/check_manga_txt.py" "<chap1_ocr.txt>" "<chap2_ocr.txt>" "<extras.txt>" --mode ocr --images "<volume-folder>" --report "<volume-qa>.json"
```

Chỉ bật `--father-term` khi dự án đã khóa một cách gọi người bố; mặc định không chọn sẵn từ nào. Chế độ dịch luôn dò lặp và “nó” để người biên tập xét lại. Chọn rõ các file OCR, không gom cả hồ sơ/ghi chú bằng `*.txt`. Công cụ hỗ trợ định dạng minh họa trên; với cấu trúc hoặc ánh xạ khác, kiểm theo mẫu thực tế thay vì sửa tài liệu để khớp công cụ. Cảnh báo cần được đọc xét, không phải lệnh thay thế từ.

Với nguồn Anh, việc dòng đích khác nguồn là bình thường. Helper nhắc kiểm các dòng Latin giữ y nguyên và chữ Hán còn ở đích; tên/mã được giữ hợp lệ vẫn có thể bị nhắc. Không có bộ dò nào ở đây chứng minh một câu Anh đã được dịch đủ và đúng.

## Báo cáo trung thực

Nêu file đã làm, phạm vi ảnh thực sự đã xem và những điểm còn thiếu chứng cứ. Không gọi việc “mở thư mục”, “đếm trang” hay “chạy script” là đã đọc ảnh. Không nhận rằng đã có biên tập viên/người bản ngữ kiểm duyệt nếu chỉ tự rà bằng agent.
