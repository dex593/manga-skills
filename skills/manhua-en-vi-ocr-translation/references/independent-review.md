# Kiểm tra chéo từng đơn vị và vòng sửa–kiểm lại

Áp dụng cho OCR, dịch và trau chuốt. Mỗi lô do agent chính tạo phải được một sub-agent khác kiểm tra ngay sau khi lưu, trước khi đánh dấu hoàn tất. Kiểm tra bằng script chỉ hỗ trợ cấu trúc, không thay thế lượt đọc độc lập này. Với hồ sơ/tóm tắt, áp dụng cùng cơ chế nếu nhiệm vụ yêu cầu kiểm tra chéo.

## 1. Phân công và đầu vào

- **Agent chính:** kiểm kê, đọc nguồn, OCR/dịch, lưu phiên bản; nhận lỗi và sửa file.
- **Sub-agent kiểm tra:** đọc độc lập ảnh/nguồn, đối chiếu từng đơn vị, ghi lỗi, chấm điểm và kiểm lại bản sửa. Không tự sửa cùng file với agent chính, không chỉ xem bản diễn giải của người viết rồi chấp thuận.
- Dùng công cụ tạo sub-agent đang có và được phép sử dụng. Nếu môi trường không hỗ trợ, vẫn làm bản nháp và tự rà phần có thể làm, nhưng ghi **chưa kiểm tra chéo**, không tự đóng vai người kiểm tra độc lập hoặc đánh dấu đạt quy trình.

Chọn lô đủ nhỏ để xem trọn ảnh và giữ mạch cảnh, thường là một cảnh hoặc nhóm trang liên tiếp. Không tạo một agent riêng cho mỗi câu: một reviewer có thể kiểm nhiều đơn vị và tiếp tục các vòng sửa của cùng lô. Trước khi gửi kiểm, lưu file, gắn mã phiên bản hoặc hash và tạm ngừng sửa lô đó; reviewer phải biết mình đang đánh giá bản nào.

Gửi reviewer:
1. Yêu cầu thực tế, định dạng mẫu, bảng tên/xưng hô đã chốt của dự án và phạm vi cần kiểm; nêu rõ chữ/SFX Trung bị loại khỏi OCR của bản Anh.
2. Danh sách ảnh nguồn đúng thứ tự, quyền mở ảnh đủ độ phân giải và cảnh trước/sau cần thiết. Với bản dịch, gửi thêm nguyên văn đã đối chiếu; OCR không được là bằng chứng duy nhất nếu ảnh có thể kiểm được.
3. Bản OCR/dịch cần kiểm, phiên bản cụ thể và danh sách mã đơn vị dự kiến.
4. Đường dẫn riêng để ghi báo cáo, nếu lưu vào file; không cho hai agent cùng sửa bản thoại.

Lượt đầu không gửi điểm mong muốn, kết luận “đã đúng” hoặc lời biện hộ cho từng cách dịch. Reviewer được nhận quy ước đã duyệt, nhưng vẫn phải kiểm chữ/ý với nguồn. Lượt kiểm lại được nhận báo cáo cũ và danh sách chỗ sửa để truy vết lỗi.

## Kiểm chéo khi có TPL

Theo [phiếu duyệt dàn chữ](typesetting.md), đo độc lập thân từng khoang, chọn preset theo vai rồi đối chiếu từng mảnh với vùng type, PNG, chữ Việt và toàn trang. Chặn nghiệm thu khi thiếu một ID, sai phiên bản hoặc chưa duyệt hình học.

## Kiểm chéo tọa độ bắt buộc cho OCR

Áp dụng [quy trình vùng chữ](regions.md) cho từng lô và toàn chương. Trước khi xem các khung đề xuất, reviewer tự kiểm kê trang và đo sát rìa chữ, kể cả dấu nhỏ, nét kéo, stroke sáng/tối, khử răng cưa, bóng đổ thuộc chữ và chú âm trong phạm vi. Sau đó mở JSON, ảnh cắt và ảnh có lề, rà lần lượt bốn cạnh, bốn góc, vị trí, nội dung và mảnh nối. So cả trang để bắt vùng bị bỏ sót.

**Không coi crop vừa đủ nét đậm là đạt.** Reviewer phải mở crop đúng `bbox` ở ít nhất 4× và nhìn ảnh gốc rộng hơn ở cả bốn cạnh. Ruby/furigana nhỏ, dấu chấm dọc, antialias và viền trắng phải nằm trọn trong crop. Nếu một nét chạm mép hoặc còn tiếp tục ngoài mép, đánh `FAIL` và đo lại `ink_bbox` độc lập từ ảnh gốc. `ink_bbox` luôn là số đo độc lập, không được thay bằng `bbox` của agent chính.

Ghi `ink_bbox`, định danh reviewer và kết luận từng hộp, từng ảnh vào `QA/OCR/<mã>.regions.review.json`. Ghi rõ ID vùng, cạnh bị cắt, căn cứ và đề xuất sửa trong Markdown. Không nhập hai khoang bóng đôi vào một hộp. Sai hoặc thiếu một vùng cũng chặn duyệt, kể cả khi điểm chữ đạt 100. Sau khi sửa, xem lại tệp hiện hành và kiểm các vùng thay đổi cùng phần lân cận. Không sao chép mã băm hoặc trạng thái đạt từ bản cũ.

## 2. Bao phủ từng câu, từng bóng và cả phần bị bỏ sót

Bóng thoại đôi có hai khoang chữ phải có hai dòng OCR và hai cặp dịch, kể cả khi vắt qua mép ảnh. Chấm riêng từng khoang rồi rà ý nối. Gộp nhầm hoặc mất một khoang phải sửa và kiểm lại. Cùng đuôi hoặc liền nét chưa đủ căn cứ gộp. Với lời bị cắt qua tệp, trước khi xem TXT hãy tự lần theo hai bên viền, kiểm chỗ thắt ngay đường cắt. Nếu khó phân biệt, so bề rộng ở hai cụm chữ và ngay mép cắt theo [hướng dẫn OCR](ocr-workflow.md). Ghi hai mã ảnh, dấu hiệu hình học và số khoang dự kiến vào QA rồi so với số cặp.

Dùng mã ổn định theo cấu trúc `chương / mã ảnh / khối chữ`, lấy mã thật từ dự án. Một bóng có nhiều câu thì kiểm từng câu; thêm mã câu con hoặc chỉ rõ câu trong bóng. Một ý nối qua nhiều bóng thì kiểm từng phần **và cả ý nối**, không chấm từng mảnh mà bỏ quan hệ chủ thể/điều kiện.

Reviewer phải lập lại danh sách khối chữ thuộc phạm vi từ ảnh, rồi so với bản cần kiểm. Chỉ duyệt các dòng đã có sẽ không phát hiện bóng bị bỏ quên. Chữ/SFX Trung không thuộc tập đơn vị phải chép: không chấm 0 vì thiếu, không yêu cầu agent chính bổ sung. Nếu đã bị chép, phiên âm hoặc dịch bù vào OCR/TXT dịch, đánh dấu lỗi phạm vi bắt buộc sửa và kiểm lại; nếu có chú giải Anh, chỉ kiểm phần Anh. Trang chỉ có chữ Trung vẫn phải có header. Báo cáo phải có:
- Một kết quả cho mọi đơn vị, kể cả đơn vị đạt, theo thứ tự đọc.
- Dòng riêng cho đơn vị bị thiếu, bị chép thừa hoặc đặt sai vị trí; ghi nguồn/vị trí đủ để tìm lại.
- Xác nhận độ phủ ảnh, trang không có chữ thuộc phạm vi, chữ nhỏ và các loại chữ nằm trong phạm vi được giao.
- Cảnh hoặc trang trước/sau đã kiểm để xác định người nói, xưng hô và mạch câu.

Không tính ảnh bị công cụ cắt mất hoặc vùng chưa mở được là đã kiểm. Nếu không đọc được một chữ quyết định, ghi `CHUA_DU_CAN_CU`; không đoán rồi cho điểm đạt.

Với truyện cuộn dọc, reviewer mở cả hai mép ở từng điểm nối. Đối chiếu bóng bị cắt hoặc vùng chồng với cả hai ảnh, kiểm tra mã ảnh chứa chữ đầu tiên và header ảnh sau. Phân biệt một bóng bị cắt với hai bóng nối ý. Ghi rõ mọi vùng chưa xem đủ.

## 3. Tiêu chí đối chiếu

**OCR Anh:** đúng chữ, số, dấu nháy, dạng rút gọn, phủ định, tên, từ ngắt dòng và chữ ngoại ngữ thuộc phạm vi; đủ các đơn vị trong phạm vi; đúng hướng trang/khung/bóng đã xác nhận, không suy hướng đọc từ chữ Anh. Kiểm chữ nhỏ thuộc phạm vi; không chép chữ/SFX Trung còn sót hoặc nhập hình trang trí thành lời thoại. Kiểm ánh xạ trang và bố cục TXT. Bản nguồn giữ tiếng vấp, điệp và lỗi có chủ đích của tác giả.

**Hoa/thường của OCR:** file giao và dòng nguồn trong bản dịch phải dùng sentence case, giữ `I`, tên riêng, từ viết tắt, thương hiệu và mã nhạy hoa/thường. So từ ngữ với ảnh và kiểm chuẩn hóa riêng; khác kiểu IN HOA của font không phải lỗi đọc nguồn. Chép cả câu IN HOA do font hoặc hạ sai tên/`I` là lỗi cần sửa; làm đổi mã hoặc manh mối kiểu chữ phải đánh giá theo ảnh hưởng nội dung. Không yêu cầu bản sạch giống từng chữ hoa của bản thô.

**Dịch/trau chuốt:** đúng tác nhân, hành động, đối tượng, phủ định, điều kiện, thời gian và mức chắc chắn; không thêm/bớt ý; tên/thuật ngữ đúng chứng cứ và quy ước; xưng hô đúng chiều nói/cảnh; giữ chức năng của ngoại ngữ và chơi chữ; tiếng Việt tự nhiên, đúng giọng, gọn nhưng đủ nghĩa. Bắt buộc rà lặp trong câu, các câu chung dòng và các dòng liên tiếp cùng lượt nói; xét cách hạn chế tối đa “nó” và rút câu tự hỏi/suy nghĩ đúng chức năng. Các nguyên tắc này áp dụng chung, không chờ dự án nhắc lại. Sau cùng kiểm nguyên văn–đích khớp nhau, không bị lệch một bóng.

Chấm **hai kết quả riêng** nếu cùng một lô vừa OCR vừa dịch. Bản Việt đọc hay không bù cho OCR sai. Nếu nguồn còn lỗi làm ảnh hưởng nghĩa, mở lại lỗi nguồn và rà lại những câu dịch phụ thuộc vào đó.

Với bản dịch Anh–Việt, lời Anh thông thường phải được dịch, kể cả khi mẫu dịch từ tiếng Trung giữ nguyên câu Anh. Rà `I/you/they/it`, đại từ quy chiếu, phủ định, tình thái, thành ngữ và tiếng lóng theo cả cảnh. Nếu chỉ có ấn bản Anh trung gian, kết luận đạt là so với nguồn được cung cấp, không chứng nhận đúng nguyên tác chưa xem.

## 4. Thang điểm nội bộ và điều kiện đạt

Điểm là công cụ theo dõi biên tập, không phải xác suất đúng, chứng nhận ATA/MQM hay bảo đảm không còn lỗi. Chấm trên bằng chứng cụ thể, không ghi chung “ổn, 95 điểm”.

| Tiêu chí OCR | Điểm tối đa |
|---|---:|
| Chính xác chữ, số, tên, chữ nhỏ thuộc phạm vi | 50 |
| Đủ nội dung trong phạm vi | 20 |
| Thứ tự và phân chia đơn vị | 15 |
| Mã trang, ký hiệu, hoa/thường và định dạng nguồn | 15 |

| Tiêu chí bản dịch | Điểm tối đa |
|---|---:|
| Nghĩa, chủ thể, logic và mức chắc chắn | 40 |
| Tên riêng và thuật ngữ | 15 |
| Xưng hô và giọng nhân vật | 15 |
| Tiếng Việt, nhịp thoại, lặp và độ gọn | 20 |
| Ghép nguồn–đích, ngoại ngữ và định dạng | 10 |

Với mỗi đơn vị, bắt đầu từ điểm tối đa và ghi lý do mọi khoản trừ. Mỗi lỗi chỉ trừ ở một tiêu chí chính, các ảnh hưởng khác ghi chú để tránh trừ lặp:
- **Nghiêm trọng:** đảo nghĩa/phủ định, nhầm người, sai số làm đổi tình tiết, thiếu cả đơn vị hoặc sai danh tính. Tiêu chí chính về 0; bắt buộc sửa.
- **Lớn:** mất chi tiết có ý nghĩa, xưng hô/thuật ngữ sai quy ước, xử lý sai ngoại ngữ, sai thứ tự hoặc lặp/văn phong vi phạm nguyên tắc chung của skill hay yêu cầu cụ thể của dự án. Trừ 10 điểm trong tiêu chí chính, không xuống dưới 0; bắt buộc sửa.
- **Nhỏ:** lỗi cục bộ không đổi nghĩa, chẳng hạn dấu câu hoặc câu còn vụng nhẹ. Trừ 2 điểm trong tiêu chí chính. Lỗi có thể xác minh hoặc vi phạm quy ước vẫn phải sửa; nhận xét thuần lựa chọn văn phong có thể được ghi là gợi ý.
- **Chưa đủ căn cứ:** không kết luận đúng/sai khi nguồn cần thiết không đọc được hoặc không có; để điểm trống và chỉ rõ tư liệu thiếu. Không tính đơn vị ấy là đã kiểm đạt.

Riêng đơn vị **thuộc phạm vi bị bỏ hoàn toàn**, ghi 0/100 và lỗi nghiêm trọng do thiếu đơn vị. Các tiêu chí không có bản để xét ghi “không chấm”, không tự cộng điểm tối đa cho phần chưa tồn tại. Phân biệt trường hợp này với nguồn không đọc được: nguồn mờ là chưa đủ căn cứ, không phải bằng chứng người viết đã sai. Phần tiếng Trung được loại có chủ đích không thuộc trường hợp thiếu đơn vị.

Mặc định một đơn vị **ĐẠT** khi đạt ít nhất **95/100**, không còn lỗi nghiêm trọng/lớn, không còn lỗi xác minh được chưa xử lý hoặc vi phạm quy ước, và đã đủ căn cứ để kiểm. Điểm cao không được vượt qua các điều kiện này. Nếu dự án có thang riêng, ghi thang và ngưỡng trước khi chấm; không hạ ngưỡng sau khi thấy bản chưa đạt.

Một lô/chương chỉ **ĐẠT** khi tất cả đơn vị đều đạt, mọi ảnh/khối chữ trong phạm vi được đối chiếu và các kiểm tra liên kết giữa đơn vị đều đạt. Có thể báo điểm trung bình để tham khảo, nhưng luôn kèm điểm thấp nhất, số đơn vị chưa đạt và số đơn vị chưa đủ căn cứ; trung bình không được che một câu sai.

## 5. Báo cáo kiểm tra

Dùng một báo cáo Markdown cho mỗi chương và bước theo [chuẩn QA](series.md), nối các vòng theo phiên bản. Báo cáo từng lô chuyển vào `QA/_work/<mã>/` hoặc gộp vào báo cáo chương. Đối chiếu thêm các quy ước từ SQLite và dữ kiện mới. Chỉ ghi hai dòng kết thúc xác nhận mã băm và ĐẠT khi toàn bộ phạm vi đã đạt. Dùng bảng sau hoặc bảng có đủ dữ kiện tương đương.

```text
Chế độ: OCR / dịch
Phạm vi và ảnh đã xem:
File + phiên bản/hash được kiểm:
Reviewer:
Vòng kiểm:
Quy ước, thang điểm và ngưỡng:

Mã đơn vị | Vị trí nguồn | Bản đang kiểm | Điểm từng tiêu chí/tổng | Lỗi + mức độ + căn cứ | Yêu cầu sửa | Trạng thái
...

Độ phủ: số ảnh và đơn vị dự kiến / đã đối chiếu / thiếu hoặc thừa
Liên kết giữa bóng/trang và xưng hô xuyên cảnh:
Điểm thấp nhất; số đạt / chưa đạt / chưa đủ căn cứ:
Kết luận và phần phải kiểm lại:
```

Với đơn vị đạt, vẫn ghi điểm và nguồn/vị trí đã kiểm; không cần diễn giải dài nếu không có vấn đề. Với lỗi, dẫn chữ hoặc chi tiết ảnh làm căn cứ và mô tả sai khác cụ thể. Phân biệt **bắt buộc sửa** với **gợi ý diễn đạt**. Đề xuất câu sửa chỉ là phương án; agent chính vẫn phải kiểm nghĩa khi áp dụng.

## 6. Vòng sửa–kiểm lại

1. Reviewer kiểm toàn bộ lô đã lưu và trả báo cáo.
2. Agent chính sửa mọi lỗi bắt buộc, lưu phiên bản mới, ghi mã lỗi/đơn vị đã xử lý. Không sửa điểm hoặc đổi trạng thái thay reviewer.
3. Gửi lại bản mới cùng nguồn, báo cáo trước và danh sách thay đổi. Reviewer mở bản mới, kiểm lại từng lỗi, các câu trước/sau liên quan và phát hiện lỗi phát sinh. Đóng lỗi bằng chứng cứ bản sửa, không dựa vào lời báo “đã sửa”.
4. Nếu chưa đạt, tiếp tục sửa và kiểm lại. Không tự giới hạn số vòng rồi coi lỗi còn lại là đạt. Khi tranh luận, quay về nguồn/quy ước; không sửa theo sở thích reviewer nếu điều đó làm sai nguyên tác.
5. Nếu thật sự thiếu tư liệu, chữ không thể đọc, hoặc tiêu chí xung đột không thể tự giải quyết, tách phần ấy thành `CHUA_DU_CAN_CU` cùng điều cần bổ sung; hoàn tất phần độc lập. Không lặp vô ích cùng một kiểm tra, bịa đáp án hoặc hạ chuẩn để đóng lô.
6. Sau khi các lô đạt, agent chính đọc liền toàn chương; reviewer kiểm lần cuối các đoạn nối lô, tên/xưng hô xuyên chương và độ phủ bản ghép. Mọi sửa đổi sau duyệt làm mở lại phần bị ảnh hưởng; chỉ giao trạng thái đạt cho phiên bản cuối đã được kiểm.

Khi phải dừng hoặc đổi phiên, lưu phiên bản, vòng đang làm, lỗi còn mở và việc cần kiểm tiếp. Có thể giao bản nháp có nhãn rõ; không gọi bản chưa kiểm độc lập là bản đã nghiệm thu.

## 7. Mẫu giao việc cho reviewer

```text
Bạn là reviewer độc lập cho [OCR/dịch] của [phạm vi].
Đọc quy trình kiểm tra chéo và quy ước dự án được đính kèm.
Nguồn: [ảnh, thứ tự đọc, cảnh liên quan; OCR đã đối chiếu nếu có].
Bản cần kiểm: [đường dẫn + phiên bản/hash].
Phạm vi chữ và đầu ra: [quy định cụ thể của dự án].
Đối chiếu từng đơn vị với nguồn, tự dò đơn vị bị thiếu, ghi kết quả cho cả phần đạt.
Chấm theo từng tiêu chí, nêu chứng cứ của lỗi và áp đúng điều kiện đạt.
Ghi báo cáo vào tệp QA được giao theo series.md; không sửa file bản thảo.
Nếu không xem được nguồn, ghi rõ phần chưa kiểm; không suy rằng đã đạt.
```
