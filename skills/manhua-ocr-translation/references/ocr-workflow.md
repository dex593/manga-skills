# OCR: từ ảnh đến văn bản có thể đối chiếu

## 1. Kiểm kê đầu vào

Tìm ảnh, PDF/CBZ nếu có, OCR, bản dịch và hướng dẫn. Ưu tiên công cụ liệt kê file; không đọc hàng loạt file nhị phân vào hội thoại.

Ghi cho mỗi chương:
- Danh sách ảnh theo thứ tự đọc, kiểu đánh số và số lượng.
- Trang bìa, trang đôi, trang trắng, ngoại truyện, trang lặp hoặc thiếu.
- File OCR tương ứng; ảnh nào đã được OCR, ảnh nào chưa có.
- Bản mẫu, bản nháp, bản đã giao; không nhầm bản mẫu với OCR thô.
- Phạm vi người dùng giao và phần chỉ dùng tham khảo; không suy việc được đọc chương mẫu thành quyền sửa đè chương ấy.

Sắp tên theo thứ tự số tự nhiên: 2 trước 10. Với tên không mang số, dùng thứ tự có chứng cứ từ cấu trúc file/trang. Chốt một bảng ánh xạ nếu tên ảnh và số in trên sách khác nhau.

Khoảng nhảy số chỉ là dấu hiệu cần kiểm tra. Đừng mặc định mọi số thiếu đều là trang truyện bị mất; có thể là bìa, quảng cáo hoặc quy ước scan. Nếu không xác định được, ghi “không có ảnh mang mã X trong bộ được cung cấp”.

Với PDF/CBZ, xuất hoặc mở trang bằng công cụ có sẵn; giữ nguyên file gốc, thứ tự và độ phân giải đủ đọc. Không tự cắt trang đôi rồi đổi thứ tự mà không lưu ánh xạ.

### Cả tập chưa chia chương

1. Lập danh sách **file ảnh thực có**, không suy số lượng từ mã lớn nhất. Phân biệt số ảnh với số trang in: một ảnh đôi vẫn là một file và thường dùng một header.
2. Đọc mục lục và trang tiêu đề để chốt điểm đầu/cuối mỗi chương; kiểm tra đoạn chuyển tiếp. Không chia đều theo số trang hoặc mặc định mọi trang trước tiêu đề đều thuộc chương kế.
3. Gán mỗi ảnh đúng một nơi: chương hoặc file bìa/phụ lục. Ảnh không có thoại vẫn có header. Với yêu cầu toàn thư mục, không bỏ bìa, quảng cáo, colophon hoặc trang trắng khỏi bảng kiểm kê; ghi phần nào không có chữ để chép.
4. Giữ nguyên tên ảnh bỏ phần mở rộng, kể cả chữ hoa, hậu tố, dấu và số 0 đầu. Ví dụ `001.png` và `1.jpg` phải có hai mã riêng `001` và `1`.
5. Kiểm tra trùng tên khi bỏ phần mở rộng. Áp dụng [chuẩn đầu ra và danh sách ảnh](series.md) cho các chương trong cùng thư mục.

6. Nghiệm thu bằng hợp các header của **mọi file OCR chương + bìa/phụ lục** so với danh sách ảnh. Kiểm tra thiếu, thừa và trùng xuyên file; tổng số bằng nhau vẫn có thể vừa thiếu một ảnh vừa lặp ảnh khác. Hồ sơ nhân vật, bản dịch và sổ ghi chú không thuộc tập file OCR cần đếm.

Ví dụ giả định: một thư mục có `page_a.png`, `page_a-extra.png`, `page_b.png`. Danh sách ảnh có ba mục riêng; không được bỏ file thứ hai chỉ vì tên gần giống file đầu. Chưa biết nội dung thì chưa kết luận đó là phụ lục hay ảnh trùng. Số ảnh và cách gán chương của dự án thật phải được kiểm kê lại từ đầu.

## 2. Chọn cách OCR

### Có công cụ xem ảnh, chưa có engine OCR

Đọc trực tiếp từng ảnh bằng thị giác và chép chữ. Đây là cách làm hợp lệ cho manhua; không cần cài một hệ thống OCR chỉ để có chữ thô. Đầu ra vẫn phải qua tất cả bước đối chiếu bên dưới.

### Có engine OCR phù hợp

Dùng engine phù hợp với chữ nguồn để lấy bản thô và tọa độ nếu có. Xem tài liệu đúng phiên bản trước khi dùng cờ lệnh. Đọc được chữ chưa đảm bảo engine hiểu bố cục hay ranh giới bóng.

Thử trên ảnh có chữ nhỏ, chữ cách điệu, vùng cuộn dài và bóng cắt mép. Đánh giá bằng mắt trước khi áp dụng cả chương. Kiểm lại thứ tự bằng tranh kể cả khi chữ thô đúng.

Giữ raw OCR riêng. Chỉnh lỗi trên bản đối chiếu, kèm trang và vị trí. Không âm thầm “sửa” câu Trung thành câu nghe hợp lý chỉ vì OCR khó hiểu.

### Chỉ có OCR, không có ảnh

Có thể dịch hoặc rà văn phong nếu được giao. Ghi rõ chưa đối chiếu tranh, tên đọc và người nói chưa được kiểm chứng bằng hình. Khi người dùng đòi kiểm tra ảnh mà ảnh chưa truy cập được, yêu cầu phần còn thiếu; vẫn làm các kiểm tra độc lập. Không tự nhận hoàn thành khâu thị giác.

## 3. Xem ảnh theo ba lớp

Đo [tọa độ mỗi vùng](regions.md) trong lúc đọc ảnh, kể cả SFX, chữ nền và chú âm thuộc phạm vi. Ghi mã ảnh, dòng nguồn và các hộp bao đến tận rìa stroke. Ảnh xem tạm có thể bị thu nhỏ, phải quy đổi về lưới pixel gốc. Với một khoang vắt qua các ảnh, ghi riêng tọa độ từng mảnh. Bóng đôi có hai đơn vị riêng ngay cả khi dùng chung đuôi.

1. **Toàn trang:** nắm cảnh, vị trí nhân vật, chuyển thời gian, hồi tưởng, lời dẫn và hướng đọc.
2. **Từng khung/bóng:** xác định đuôi bóng, nét mặt, miệng, hướng nhìn; nhận ra thoại thường, suy nghĩ, tiếng từ ngoài khung, tiếng máy/điện thoại.
3. **Vùng chữ nhỏ:** phóng hoặc crop để đọc chú âm, tên trên biển, dấu phủ định, dấu kéo dài, chữ nhỏ chen cạnh bóng và âm thanh có nghĩa.

Crop chỉ để quan sát, không thay thế ảnh gốc. Chỉ phóng lớn không thể phục hồi chi tiết vốn không tồn tại; không đoán thêm nét chữ từ ảnh nhòe. Xem lại toàn trang sau crop để tránh mất chủ thể.

Đọc kích thước ảnh thật trước khi đặt tọa độ crop. Ảnh thu nhỏ trong công cụ không nhất thiết có cùng hệ tọa độ với file; không dùng chiều rộng của trang đơn cho trang đôi. Nếu crop ra sai chỗ hoặc trống, kiểm tra tỷ lệ/kích thước thay vì kết luận nguồn thiếu chữ. Lưu crop ở nơi làm việc riêng, không ghi đè ảnh truyện.

Mở ảnh theo lô nhỏ phù hợp ngữ cảnh, thường 2–4 trang. Nếu công cụ báo cắt bớt kết quả, các ảnh không hiện ra chưa được tính là đã xem. Không suy ra nội dung từ tên ảnh.

Sau mỗi lô có thể nối tiếp, lưu OCR rồi ghi mốc đã xem/đã chép/đã rà riêng. Trang đã mở có thể chưa được chép và lưu. Trước khi tiếp tục ở phiên khác, đọc đoạn cuối trong file cùng mốc ảnh để tránh chép trùng hoặc bỏ bóng nối trang.

## 4. Thứ tự đọc manhua và điểm nối ảnh

Với manhua cuộn dọc, đọc từ trên xuống. Bản ngang hiện đại thường đọc trái sang phải trong từng hàng. Bản in có thể đi từ phải sang trái, nhất là khi chữ xếp dọc. Kiểm tra hướng thực tế của ấn bản, kể cả trang đôi. Không suy hướng khung từ giản thể hay phồn thể. Chữ ngang đọc trái sang phải theo từng dòng từ trên xuống. Với chữ dọc truyền thống, đọc mỗi cột từ trên xuống, chuyển cột từ phải sang trái. Xác minh riêng chữ xoay, biển ngang, chữ cách điệu và giao diện.

1. Nhận dạng cuộn dọc, trang đơn hay trang đôi. Tách thứ tự tệp, dải cảnh, khung, bóng và dòng chữ. Không sắp mọi bóng bằng một phép so tọa độ. Dùng khoảng trắng, đường viền, đuôi bóng, lời đáp và hành động để kiểm tra. Hai khung lệch tầng không nhất thiết cùng hàng.
2. Với ảnh dài, xem lần lượt các vùng từ trên xuống ở độ phóng đủ đọc, có phần chồng để theo được cả bóng. Đánh dấu vùng cuối đã xem. Mở đồng thời đáy ảnh trước và đầu ảnh sau khi có đường cắt. Giữ các vùng xem tạm ở `QA/_work/<mã>/`, không tạo header cho vùng crop.
3. Khi **một khoang duy nhất** bị cắt qua hai ảnh gốc, ghép phần chữ nhìn thấy theo mạch, chép đúng một lần dưới mã ảnh có phần chữ đầu tiên. Trước khi ghép, ghi cả hai mã, hình dạng hai bên viền và số khoang vào QA. Nếu có eo nối giữa hai cụm chữ, giữ hai đơn vị theo mục bóng thoại đôi bên dưới. Ảnh sau vẫn có header dù hết chữ khác. Nếu là **hai bóng khác nhau** nối cùng câu, giữ hai đơn vị và dịch theo nhịp tương ứng. Chỉ bỏ trùng khi đối chiếu tranh xác nhận cùng nét vẽ và chữ ở vùng chồng. Không xóa câu lặp có chủ ý.
4. Phân biệt lời dẫn nổi giữa hai khung, độc thoại, âm thanh, tin nhắn, thông báo hệ thống và thoại trong cảnh. Đọc luồng trò chuyện theo thời gian có căn cứ. Không gán cho nhân vật bên cạnh chỉ vì chữ ở gần.
5. Với OCR đã chốt, giữ thứ tự trừ khi tranh xác nhận lỗi. Ghi căn cứ sửa và kiểm lại cả hai phía điểm nối, kể cả ranh giới lô của hai reviewer.

### Ưu tiên nhận diện bóng thoại đôi

**Khi đường cắt trùng eo bóng đôi**, xem hai mép cùng tỉ lệ, thẳng hàng, đủ rộng để thấy trọn hai cụm chữ. Lần theo cả hai bên viền từ trên xuống dưới. Nếu khoang trên phình quanh cụm chữ thứ nhất, thu hẹp về mép cắt rồi lại nở ra quanh cụm chữ thứ hai, đó là dấu hiệu của bóng đôi dù không có nét ngăn ngang. Nếu chỉ có một lòng bóng liên tục, chữ cách nhau như các dòng trong cùng đoạn, có thể là một khoang bị cắt. Không dùng riêng khoảng cách chữ, số dòng, dấu câu hoặc khả năng ghép thành câu để quyết định.

Khi khó nhận diện, so chiều rộng lòng bóng tại **ba vị trí** trên cùng tỉ lệ, qua tâm cụm chữ trên, tại mép cắt và qua tâm cụm chữ dưới. Ước lượng bằng mắt hoặc đo khoảng cách giữa hai viền, bỏ qua đuôi bóng. Ví dụ `460 → 255 → 460` với hai cụm chữ nằm giữa hai vùng phình cho thấy eo nối, giữ **hai** đơn vị. Hai mép khớp nhau chỉ xác nhận ảnh nối đúng, chưa xác nhận số khoang. Với `440 → 460 → 440`, viền cong đều quanh một khối chữ liên tục có thể là một khoang. Các số chỉ minh họa, không đặt ngưỡng tự gộp. Nếu viền bị che hoặc có dấu hiệu mâu thuẫn, giữ riêng để kiểm lại.

1. Xem cả hình bóng và từng khối chữ, kể cả hai bên đường cắt ảnh. Nếu có hai khoang thoại riêng (chạm nhau, thắt eo, có cầu nối hoặc chung đuôi), tính **hai đơn vị**. Giữ thứ tự và mã ảnh bắt đầu chữ của từng khoang. Không gộp chỉ vì cùng người nói, viền liền, câu còn dang dở, hai lời giống nhau hay phần mềm OCR trả về một khối.
2. Chỉ ghép các mảnh thuộc **cùng một khoang** bị chia do cắt tệp hoặc vùng xem tạm. Một khoang có thể chứa nhiều dòng chữ do dàn trang. Nếu đường cắt đi qua một trong hai khoang của bóng đôi, chỉ nối mảnh của khoang đó, tổng vẫn là hai đơn vị. Đặt mỗi đơn vị ở ảnh có chữ đầu tiên của chính nó và giữ mọi header.
3. Với hai khoang nối thành một câu, hiểu trọn câu rồi dịch thành hai cặp theo nhịp gốc. Không dồn hết nghĩa sang một bên. Không tự thêm dấu kết câu, viết hoa lại đầu phần nối hay xóa điệp. Nếu chưa phân biệt được, giữ các phần riêng trong bản nháp, ghi `CHUA_DU_CAN_CU` kèm hai vị trí và kiểm ảnh trước khi duyệt.

## 5. Nhận dạng chữ và tên riêng

Giữ nguyên giản thể, phồn thể và biến thể như ảnh, kể cả khi dùng lẫn trong cùng trang. So nét ở 末/未, 己/已/巳, 土/士, 人/入, phân biệt 一 với gạch ngang và 口 với ô giao diện. Không tự đổi hệ chữ hoặc chèn khoảng trắng giữa các chữ chỉ vì xuống dòng.

Kiểm tra dấu câu toàn chiều rộng, dấu lửng, chú âm, pinyin và chữ nhỏ cạnh tên. Giữ chú âm có vai trò phân biệt nghĩa, không chép thành bóng thứ hai. Kiểm lại phủ định `不/没/沒/别/別`, tên riêng, số viết bằng chữ, đơn vị tiền và ký hiệu cấp bậc trên giao diện.

Lưu đúng chữ Hán gốc, đối chiếu biến thể và chữ đa âm theo người, địa danh, thời đại. Phân biệt họ kép như `欧阳` với tên riêng. Chỉ dùng Hán–Việt, pinyin hoặc dạng chính thức theo quy ước đã chốt. Không suy tên chỉ từ âm Latin. Kiểm âm của từng chữ khi chuyển sang Hán–Việt.

Kiểm tra lần xuất hiện đầu, cách gọi ở cảnh khác, bảng nhân vật và nguồn chính thức. Lưu phần chưa chắc kèm mã ảnh và vùng cần kiểm. Nếu chương sau giải đáp tên tạm, ghi mốc xác nhận và rà các bản được phép sửa. Giữ nguyên chữ thật ở từng lần xuất hiện.

## 6. Ngôn ngữ pha trộn

Trong OCR, chép nguyên mọi ngôn ngữ thực sự xuất hiện: chữ hoa/thường, tên, dấu kéo dài và cách ngắt có dụng ý. Engine ưu tiên tiếng Trung có thể bỏ đoạn ngoại ngữ; phải dò bằng ảnh. Cách dịch hoặc giữ nguyên những đoạn này là lựa chọn riêng của bản dịch.

Chép đúng chữ Hán, chú âm có dụng ý và chuỗi Latin. Không tự phiên âm chữ Hán trong OCR. Chữ Latin có thể là pinyin, mã, biệt danh, nhãn kỹ năng hoặc tiếng nước ngoài. Từ vay mượn không tự chứng minh nhân vật chuyển ngôn ngữ.

## 7. Chữ nhỏ, SFX và chữ trong cảnh

Không bỏ chữ vì kích thước nhỏ. Xét lời lẩm bẩm, chú thích, thông báo điện thoại, biển chỉ dẫn, bảng giá, ngày tháng, tiêu đề và SFX có vai trò kể chuyện.

Phạm vi SFX:
- Mẫu dịch cả SFX thì làm tương tự; nếu chưa có mẫu, dịch những tiếng có thể đọc và có tác dụng với cảnh.
- Đừng tự thêm tiếng động không có chữ nguồn.
- Giữ dấu nguồn không đọc được ở sổ, không đặt một SFX “hợp cảnh” thay thế như thể đã đọc chắc.
- Các nhãn trong nền không liên quan có thể theo phạm vi đã chốt; ghi rõ nếu không xử lý, đừng nói đã OCR toàn bộ chữ.

Ngày tháng và tiền phải chép theo ảnh trước. Không “cập nhật” tuổi thành niên, giá hoặc ngày trong câu chuyện thành dữ kiện hiện hành. Đây là thế giới và thời điểm của tác phẩm.

Chữ bị khung/bóng che phải giữ giới hạn nhìn thấy: chép phần xác minh được, ghi vị trí phần thiếu ở sổ, không hoàn thành từ bằng suy đoán. Dấu báo thiếu do người chép thêm phải phân biệt với dấu ba chấm thật của nguồn. Ký hiệu, chữ ký hoặc nét trang trí chưa chắc là chữ/số; xem lại cả vật thể trước khi quyết định chép.

Với màn hình nhiều cửa sổ hoặc giấy tờ dày chữ, phóng đọc phần có thể xác minh, đặc biệt tên, ngày, mật khẩu và thông báo làm thay đổi tình tiết. Ghi rõ dòng nào cắt mép/không đủ nét; không dựng một nội dung “hợp lý” để lấp chữ nền. Ưu tiên chi tiết cốt truyện không đồng nghĩa được tuyên bố đã đọc hết phần còn mờ.

Mật khẩu, mã và câu thử sai phải chép đúng từng lần xuất hiện. Nếu cốt truyện phân biệt một lần nhập sai với lần đúng, không chuẩn hóa cả hai thành cùng chuỗi. Khi có chơi chữ, lưu chữ/âm/ký hiệu liên quan cùng chứng cứ trong cảnh.

## 8. Cửa kiểm tra OCR trước khi dịch

Đối chiếu từng đơn vị:
- có trong ảnh, đúng người nói và đúng thứ tự;
- không bỏ một bóng, không lặp một bóng hai lần;
- kiểm chữ gần nét, biến thể, dấu câu, chữ số, lượng từ và phủ định,
- tên, cách gọi, số tiền, ngày và thứ hạng khớp,
- chữ Anh, chữ nhỏ và chuyển trang được nhận ra;
- mọi khoảng không chắc đã ghi trang/vị trí cụ thể.

“Không đọc được” là trạng thái tư liệu, không phải giấy phép bịa. Tiếp tục các đoạn rõ; trước khi giao, tách phần còn thiếu thành ghi chú dễ xử lý.

## 9. OCR TXT thống nhất

Dùng một TXT OCR kèm một [JSON tọa độ](regions.md) cho mỗi chương, một dòng cho mỗi bóng/đơn vị nguồn. Mã `page_a`, `page_b` dưới đây chỉ minh họa cú pháp, phải thay bằng mã thật:

```text
//trang page_a
早上好！
等等！
See you

//trang page_b
一起走吧。
```

Đây là file chỉ chứa nguồn, khác với file dịch xen kẽ nguồn–đích. Khi tạo bản dịch, thêm `//` vào từng dòng nguồn, rồi đặt dòng Việt tương ứng ngay sau. Không thêm `//` lần nữa vào header.

Hai bóng nối ý vẫn là hai đơn vị. Với một bóng bị cắt, áp dụng quy tắc ở mục 4 và giữ cả hai mã ảnh trong báo cáo.

Nếu bắt buộc lưu OCR làm dở, dùng dấu rõ như `[[CHUA_DOC_RO: <ma-anh>/<vi-tri>]]` và ghi vấn đề trong sổ; thay phần trong ngoặc nhọn bằng vị trí thực. Đây không phải chữ nguyên tác. Không biến dấu ấy thành lời thoại ở bản dịch giao cuối. Không tự bỏ cả đơn vị để che chỗ thiếu.

Đọc lại file OCR cùng ảnh trước khi chuyển sang dịch. Không coi lần nhận chữ đầu tiên là bản nguồn sạch chỉ vì đã lưu đủ số dòng.

Nếu nhiệm vụ dừng ở OCR, vẫn phải giao JSON tọa độ, kiểm chéo từng khung và ghi rõ các chỗ không đọc được. Không tự thêm bản dịch vào nguồn; giữ nguyên mọi ngôn ngữ thực sự xuất hiện. Những yêu cầu về văn phong và cách viết tên trong bản Việt không cho phép biên tập lời nguyên tác.
