# Biên tập, kiểm tra và giao file

Các lượt tự rà bên dưới thuộc công việc của agent chính. Với OCR/dịch/trau chuốt, còn phải thực hiện [kiểm tra chéo từng đơn vị](independent-review.md) bằng sub-agent khác, chấm theo tiêu chí và kiểm lại bản sửa. Quy tắc điểm, điều kiện đạt và mẫu báo cáo nằm ở tài liệu ấy; script không cấp kết quả nghiệm thu nội dung.

## 1. Tách các lượt đọc

### Rà nghĩa song ngữ

Đọc nguồn đã sửa OCR và bản dịch, mở lại ảnh khi có nghi vấn. Kiểm tra:
- Ai làm gì, với ai; có lược nhầm tác nhân/tân ngữ không?
- Khẳng định/phủ định, điều kiện, thời gian, mức chắc chắn và ý định.
- Lời nói dối, lời suy đoán và lời kể khách quan có bị nhập làm một không?
- Tên, chữ nhỏ thuộc phạm vi, số, đơn vị, tuổi, ngày, tiền và thuật ngữ; phủ định/dạng rút gọn, đại từ mơ hồ, thành ngữ và mức lịch sự của câu Anh.
- Chi tiết thuộc tranh được dùng để chọn nghĩa hay đã bị thêm thành lời thoại?
- Những câu “hay” hơn có làm nhân vật thông minh, đạo đức, thân mật hoặc gay gắt hơn nguồn không?

Không dùng back-translation làm bằng chứng duy nhất. Một câu sai nghĩa vẫn có thể dịch ngược thành câu nghe hợp lý.

### Rà riêng tiếng Việt từ đầu chương

Tạm bỏ dòng Anh khỏi bản xem, nhưng không xóa nguồn trong file giao. Đọc đủ chương theo mạch cảnh:
- Có đọc thành lời tự nhiên không?
- Một ý có bị giải thích hai lần?
- Đại từ/nội dung có lặp trong cả dòng dù bị chia bằng dấu chấm?
- Hai dòng kế cùng người nói có lặp chủ ngữ hoặc cấu trúc?
- Xưng hô có trôi giữa hai bóng? Người kể có vô cớ đổi “tôi” sang “mình”?
- Cảm xúc có đúng nhịp tranh, hay dấu câu làm quá lên?
- Từ khóa có bị đổi thành đồng nghĩa khiến người đọc tưởng là vật khác?

Đừng rà từng câu cô lập rồi gọi là đã đọc lại chương. Phải kiểm tra cả câu đầu sau chuyển trang và các đoạn nối cảnh.

### Sau sửa

Đối chiếu lại nguồn ở tất cả chỗ đã đổi tác nhân, mệnh đề, quan hệ nhân quả, mức chắc chắn, hàm ý hoặc xưng hô. Sửa chính tả nhỏ không cần phát động lại cả một vòng kiểm tra; sửa ý lớn thì cần đọc lại đoạn liên quan và phần nối.

## 2. Kiểm tra phủ trang và phủ đoạn

Đếm theo khoang thoại. Với bóng đôi, đối chiếu đủ 2 dòng OCR và 2 cặp dịch, đúng vị trí và thứ tự. Chỉ nối mảnh trong cùng một khoang.

Đối chiếu vùng nối của từng cặp ảnh cuộn, từng lô và từng trang đôi. Một khoang bị cắt có một bản chép thuộc ảnh chứa chữ đầu tiên của khoang ấy. Hai bóng nối ý vẫn có hai cặp. Giữ đủ header của mọi ảnh gốc, kể cả ảnh chỉ chứa phần nối.

`series.py check` cảnh báo `image_boundary` khi đơn vị cuối trước lúc đổi ảnh kết thúc bằng chữ hoặc số. Xem cả hai mép, ghi kết luận vào QA. Dòng không có dấu câu vẫn có thể là bóng hoàn chỉnh. Luôn kiểm cả các điểm nối không có cảnh báo.

Chữ/SFX Hàn còn trên bản Anh bị loại có chủ đích, không tính là thiếu đơn vị hoặc chưa đọc rõ. Kiểm file OCR và cả hai phía nguồn–đích của TXT dịch để bảo đảm không chép, phiên âm hay dịch bù phần Hàn; chỉ lấy chú giải Anh nếu có và thuộc phạm vi. Trang chỉ có chữ Hàn vẫn giữ header. Script không xác định được ngôn ngữ và phạm vi từ ảnh, nên phải kiểm bằng mắt.

Đối chiếu danh sách ảnh với các header của file:
- không thiếu, không trùng, không đảo thứ tự ngoài quy ước;
- mọi trang im lặng vẫn có header;
- không chèn một câu giả cho trang trắng chỉ để đủ cặp;
- một câu nguồn không được dịch hai lần vì OCR trùng;
- phần thuộc phạm vi bị thiếu do OCR được bổ sung từ ảnh, ghi lại trong sổ.

Mã tên ảnh có thể khác số in trên sách; dùng đúng tên ảnh bỏ phần mở rộng, không bỏ số 0 đầu. Header phải giúp người dàn trang tìm đúng ảnh.

Kiểm tra số cặp nguồn–đích, nhưng số bằng nhau không chứng minh đúng nghĩa hoặc đủ chữ trong ảnh. Nếu chủ động sửa thứ tự, gộp/tách hay thêm đoạn thiếu, lưu lý do và vị trí.

Với cả tập, kiểm tra cả **trùng xuyên file** và hợp mã ảnh của các chương + bìa/phụ lục. Không ép số header bằng số trang in: mỗi ảnh đôi có một header. Giữ phần tên giúp phân biệt các ảnh; đối chiếu ánh xạ có chứng cứ thay vì coi khoảng nhảy số là thiếu ảnh. Chọn danh sách file OCR rõ ràng, loại hồ sơ và ghi chú khỏi lần đếm.

### Điều kiện giao OCR

Đối chiếu [JSON tọa độ và phiếu kiểm độc lập](regions.md) cùng TXT và ảnh gốc. Đếm riêng số dòng và số hộp, vì một dòng có thể có nhiều mảnh. Báo cáo số ảnh đã xem, số hộp đã kiểm, vị trí còn thiếu và mọi mảnh ở mép ảnh. Chỉ thông báo OCR mới đã duyệt khi cả nội dung và tọa độ đạt.

## 3. File TXT giao

Dùng [cây đầu ra và SQLite](series.md) cho cả sáu skill. Với **bản dịch** dùng quy tắc sau.
- lưu UTF-8, không mojibake và không ký tự thay thế U+FFFD;
- header `//trang <mã ảnh>`;
- dòng nguồn bắt đầu `//`, dòng đích ngay sau;
- không để một đoạn nguồn có hai dòng đích riêng lẻ ngoài quy ước;
- một dòng trống giữa trang;
- dòng nguồn Anh dùng cách viết bình thường sau đối chiếu, vẫn giữ từ ngữ và dấu câu; dòng đích dịch lời Anh thông thường, giữ các chuỗi đặc biệt theo quy ước;
- ghi chú biên tập ở file riêng, không chèn vào lời thoại.

Một đoạn nguồn dài có thể giữ các xuống dòng thị giác thành khoảng trắng nếu mẫu dùng một dòng/đoạn. Không cắt một cặp thành nhiều cặp chỉ để giới hạn độ dài kỹ thuật.

Tôn trọng bản mẫu, giữ nguyên file cũ. Chỉ xuất định dạng khác khi người dùng yêu cầu rõ.

Với **chỉ OCR**, giữ header nhưng nguồn không có tiền tố `//` và không có dòng dịch; không sửa lặp, tiếng vấp, ngữ pháp tiếng Anh của nguyên tác. Với **hồ sơ chương**, dùng mẫu riêng và kiểm tra nội dung theo [hướng dẫn hồ sơ](chapter-profiles.md), không chạy parser nguồn–đích vào file ấy.

OCR sạch và nguồn trong bản dịch phải chuẩn hóa kiểu chữ theo [quy trình OCR](ocr-workflow.md): hoa đầu câu, `I`, tên riêng, từ viết tắt; không để toàn câu IN HOA do font. Kiểm riêng mã nhạy hoa/thường, từ nối qua dòng/bóng và kiểu nhấn có dụng ý. Bản thô được giữ riêng; chuẩn hóa kiểu chữ không cho phép đổi từ, phủ định hoặc dấu ngắt.

Tên file, vị trí QA, báo cáo, hồ sơ và bộ nhớ phải theo [chuẩn giao chương](series.md). Chạy `series.py start` trước từng bước, `check` khi rà và sau kiểm chéo, `save` sau mỗi bản dịch đã duyệt. Chỉ OCR không ghi lịch sử dịch. Khi tra hoặc lưu thất bại, báo rõ phần chưa hoàn tất.

## 4. Kiểm tra bổ sung cho file rời và dữ liệu cũ

Lệnh dưới đây hỗ trợ tương thích với dữ liệu cũ. Không thay thế bước kiểm nghiêm ngặt bằng `series.py check` và đối chiếu ảnh.

`check_manga_txt.py` đọc TXT và **tên file ảnh**, không nhận chữ từ ảnh hay ghi đè nguồn/bản dịch. Nếu dùng `--report`, chỉ ghi báo cáo JSON vào đường dẫn được chỉ định; không được chọn trùng bất kỳ file đầu vào nào.

Ví dụ, thay đường dẫn trong dấu ngoặc bằng đường dẫn thật:

```text
python "<skill>/scripts/check_manga_txt.py" "<translation.txt>" --images "<image-folder>" --report "<report.json>"
```

Kiểm OCR toàn tập: truyền rõ các file nguồn và file phụ lục, dùng `--mode ocr`:

```text
python "<skill>/scripts/check_manga_txt.py" "<chapter-a-ocr.txt>" "<chapter-b-ocr.txt>" "<extras-ocr.txt>" --mode ocr --images "<image-folder>" --report "<report.json>"
```

`--images` chỉ đọc một thư mục ảnh phẳng, so stem với mã header và bỏ số 0 đầu phần số nhưng giữ hậu tố/dấu. Nếu cấu trúc thư mục hoặc ánh xạ của mẫu khác, kiểm kê theo ánh xạ ấy riêng; không đổi tên ảnh chỉ để thỏa script. Từng file được kiểm tra thứ tự riêng, nên file phụ lục chứa bìa đầu và trang cuối không gây báo đảo thứ tự xuyên chương.

Kết quả:
- **errors:** cặp dòng hỏng ở chế độ dịch; nguồn đứng trước trang hoặc có tiền tố `//` sai mẫu ở chế độ OCR; trang trùng trong/xuyên file, mã ảnh va chạm, thiếu/thừa header, không có trang, ký tự U+FFFD.
- **warnings chung:** thứ tự trang cần xét, thiếu dòng trống trước header, dấu chữ chưa đọc rõ và nguồn Latin toàn chữ hoa. Cảnh báo hoa/thường chỉ gợi chỗ rà: chữ viết tắt hoặc mã có thể hợp lệ. Chế độ OCR không áp các kiểm tra văn phong tiếng Việt lên nguyên tác.
- **warnings bản dịch:** luôn dò ứng viên lặp và “nó”; ngoài ra kiểm chữ Hàn hoặc Hanja còn ở đích và dòng có chữ Latin giữ y nguyên nguồn (không phân biệt hoa/thường). Dịch lời Anh làm nguồn–đích khác nhau là bình thường, không phải lỗi. Dòng được giữ có thể là tên/mã hợp lệ; helper không phát hiện được mọi tiếng Anh còn sót hoặc bản dịch thiếu nghĩa. Việc rút câu tự hỏi/suy nghĩ cần đọc xét theo nghĩa, không thể kết luận bằng bộ dò từ.
- **kiểm tra xưng hô theo dự án:** `--father-term` nhận một trong `bố`, `cha`, `ba`, `tía` khi dự án thật sự khóa một dạng dùng; không truyền thì kiểm tra này tắt. Dự án có nhiều cách gọi hợp lệ theo nhân vật phải xét theo bảng xưng hô, không ép một cờ cho toàn truyện.
- **exit 0:** không có lỗi cấu trúc do script phát hiện. Không nghĩa là đã sạch cảnh báo hoặc dịch đúng.
- **exit 1:** có lỗi cần xử lý; **exit 2:** lỗi đọc/ghi hoặc tham số.

Script không biết hai bóng liên tiếp có cùng người nói, không hiểu điệp tu từ và chỉ tách từ theo khoảng trắng/chữ Unicode. Các mục lặp là gợi ý cần xem trong ảnh. Không tự đổi tất cả ứng viên, cũng không bỏ qua cả danh sách vì có vài cảnh báo giả.

Nếu script báo quá nhiều, đọc báo cáo theo trang, không nhồi toàn bộ JSON vào hội thoại. Mỗi cảnh báo đáng kể cần được sửa hoặc được người biên tập xét là có chức năng; ghi những ngoại lệ thực sự quan trọng, không lập nhật ký cho từng tiếng chuông.

Có thể chạy `python "<skill>/scripts/test_check_manga_txt.py"` để kiểm tra helper khi cài sang môi trường mới. Kiểm thử này chỉ kiểm tra parser/bộ dò.

`source_script_review` nhắc đối chiếu Hangul/Hanja lẫn trong nguồn Anh với tranh và phạm vi đã chốt. Không tự xóa chuỗi chỉ dựa vào hệ chữ.

## 5. Kiểm tra tên, nhân xưng, tiếng Anh riêng

Tìm mọi cách viết tên và xưng hô trong phạm vi đã làm; so với sổ của chính dự án. Xét người nói, người nghe và cảnh trước khi kết luận một biến thể sai; tránh nhầm từ chỉ quan hệ với số từ hoặc tên riêng trùng âm.

Tìm các đoạn ngoại ngữ thuộc phạm vi trong ảnh rồi đối chiếu đích theo quy ước dịch/giữ/chú giải; không chỉ tìm bằng regex nguồn OCR, vì OCR có thể đã bỏ chúng. Phần trộn ngôn ngữ cần xét thủ công; không yêu cầu bổ sung chữ Hàn hoặc chú thích gốc đã loại.

Không cam kết “mọi tên đều chuẩn nguyên tác” chỉ vì đọc được tên Latin trong bản Anh. Tách dạng đã xác nhận của ấn bản đang dùng với chữ gốc/cách đọc chưa có chứng cứ.

Khi đổi quy ước tên hoặc có bằng chứng tên/cách đọc mới từ tài liệu chính thức, rà tất cả file Việt liên quan trong phạm vi chỉnh: bảng tên, xưng hô, hồ sơ, tóm tắt, bản dịch. Kiểm riêng tên đầy đủ và dạng gọi ngắn. Nguyên văn OCR thuộc phạm vi phải được giữ; nếu chỉ thay phần Việt, có thể so nội dung/hash nguồn trước–sau để xác nhận không sửa lẫn. Không thay mật khẩu sai, lời cố ý gọi nhầm hoặc tên trích trong chứng cứ thành một dạng “chuẩn” chung.

## 6. Khả năng tiếp tục ở phiên khác

Cập nhật sổ sau mỗi lô đã lưu và khi kết thúc chương:
- các file đã tạo và trạng thái: OCR / đã đối chiếu ảnh / dịch nháp / rà nghĩa / đọc lại tiếng Việt / sẵn sàng giao;
- trang cuối thực sự đã xem;
- trang/bóng cuối đã chép vào file, trang đã rà lại và vị trí tiếp tục; các mốc này có thể khác nhau;
- bảng gán ảnh cho chương/phụ lục, kết quả kiểm tra độ phủ và hồ sơ đã tạo nếu được giao;
- các quyết định mới về tên, xưng hô, thuật ngữ;
- lỗi nguồn đã sửa và những chỗ còn thiếu chứng cứ;
- các yêu cầu mới của người dùng có hiệu lực cho những chương nào.

Đánh dấu trạng thái theo việc đã làm, không theo dự định. Khi đọc sổ ở phiên mới, kiểm tra file thực sự tồn tại; đừng coi một kế hoạch cũ là kết quả.

## 7. Tiêu chí kết thúc và báo cáo

Khi có TPL, nghiệm thu thêm [kế hoạch và bố cục tiếng Việt](typesetting.md). Kiểm tên file, phiên bản, đủ ID, hash, preset, font và từng phiếu sub-agent. Chỉ giao bản xuất đúng phiên bản.

Hoàn tất phạm vi được giao khi:
1. Mọi ảnh có trong phạm vi đã được đọc/đối chiếu, hoặc giới hạn không truy cập được đã nói rõ.
2. Nếu chỉ OCR: đã chép/rà nguồn thuộc phạm vi và đánh dấu phần chưa rõ; chữ/SFX Hàn đã loại đúng quy tắc. Nếu dịch: các đoạn đã dịch và biên tập, ngoại ngữ có chủ đích thuộc phạm vi được xử lý đúng quy ước. Nếu hồ sơ: đủ file và dữ kiện đúng mức chứng cứ.
3. Tên, xưng hô, quy ước và các con số đã rà.
4. Đã đọc lại toàn chương; phần Việt được rà lặp cả câu lẫn đoạn, nguyên tác giữ đúng chữ và dụng ý lặp.
5. Đã tra ngữ cảnh đúng bước, TXT qua `series.py check`, xác minh báo cáo chéo đúng bản và đã lưu bộ nhớ nếu có dịch.
6. Không còn lỗi đã biết mà có thể tự sửa bằng tư liệu hiện có.
7. Phần chưa xác minh được ghi riêng, không giả vờ là đã chắc chắn.
8. Phiên bản cuối của các đơn vị đã qua reviewer độc lập, đạt ngưỡng và không còn lỗi bắt buộc sửa; phần nối lô đã được kiểm. Nếu thiếu công cụ hoặc nguồn để kiểm chéo, báo là bản nháp/chưa nghiệm thu thay vì tự xác nhận đạt.

Báo cáo cuối ngắn: đường dẫn file, chương/trang đã hoàn tất, các giới hạn có ảnh hưởng. Không liệt kê mọi sửa dấu phẩy. Không nói “100% chuẩn”, “đã được người bản ngữ duyệt” hoặc “đạt chuẩn ATA/MQM” chỉ vì dùng phương pháp tham khảo.

Nếu thiếu vài ảnh, hoàn tất phần còn lại và chỉ rõ mã ảnh cần bổ sung. Không bịa đoạn nối, không giữ toàn bộ công việc ở trạng thái chưa giao chỉ vì một tên còn cần xác minh.
