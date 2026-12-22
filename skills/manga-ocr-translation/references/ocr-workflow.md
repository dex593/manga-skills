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

Đọc trực tiếp từng ảnh bằng thị giác và chép chữ. Đây là cách làm hợp lệ cho manga; không cần cài một hệ thống OCR chỉ để có chữ thô. Đầu ra vẫn phải qua tất cả bước đối chiếu bên dưới.

### Có engine OCR phù hợp

Dùng để tạo bản nháp chữ và tọa độ nếu được hỗ trợ. Kiểm tra tài liệu chính thức của phiên bản đang dùng trước khi áp dụng cờ lệnh/API. Không giả định công cụ hiểu bố cục manga, chữ dọc hay furigana chỉ vì nhận được tiếng Nhật.

Chạy thử trên vài trang đại diện: thoại dọc, chữ nhỏ, chữ đè nền và câu pha tiếng Anh. Đánh giá lỗi thực tế trước khi chạy cả tập. Nếu engine bỏ ruby, tách sai bóng hoặc trả thứ tự sai, vẫn có thể dùng chữ thô nhưng không dùng thứ tự đó làm chuẩn.

Giữ raw OCR riêng. Chỉnh lỗi trên bản đối chiếu, kèm trang và vị trí. Không âm thầm “sửa” câu Nhật thành câu nghe hợp lý chỉ vì OCR khó hiểu.

### Chỉ có OCR, không có ảnh

Có thể dịch hoặc rà văn phong nếu được giao. Ghi rõ chưa đối chiếu tranh, tên đọc và người nói chưa được kiểm chứng bằng hình. Khi người dùng đòi kiểm tra ảnh mà ảnh chưa truy cập được, yêu cầu phần còn thiếu; vẫn làm các kiểm tra độc lập. Không tự nhận hoàn thành khâu thị giác.

## 3. Xem ảnh theo ba lớp

Đo [tọa độ mỗi vùng](regions.md) trong lúc đọc ảnh, kể cả SFX, chữ nền và chú âm thuộc phạm vi. Ghi mã ảnh, dòng nguồn và các hộp bao đến tận rìa stroke. Ảnh xem tạm có thể bị thu nhỏ, phải quy đổi về lưới pixel gốc. Với một khoang vắt qua các ảnh, ghi riêng tọa độ từng mảnh. Bóng đôi có hai đơn vị riêng ngay cả khi dùng chung đuôi.

1. **Toàn trang:** nắm cảnh, vị trí nhân vật, chuyển thời gian, hồi tưởng, lời dẫn và hướng đọc.
2. **Từng khung/bóng:** xác định đuôi bóng, nét mặt, miệng, hướng nhìn; nhận ra thoại thường, suy nghĩ, tiếng từ ngoài khung, tiếng máy/điện thoại.
3. **Vùng chữ nhỏ:** phóng hoặc crop để đọc ruby, tên trên biển, dấu phủ định, dấu kéo dài, chữ nhỏ chen cạnh bóng và âm thanh có nghĩa.

Crop chỉ để quan sát, không thay thế ảnh gốc. Chỉ phóng lớn không thể phục hồi chi tiết vốn không tồn tại; không đoán thêm nét chữ từ ảnh nhòe. Xem lại toàn trang sau crop để tránh mất chủ thể.

Đọc kích thước ảnh thật trước khi đặt tọa độ crop. Ảnh thu nhỏ trong công cụ không nhất thiết có cùng hệ tọa độ với file; không dùng chiều rộng của trang đơn cho trang đôi. Nếu crop ra sai chỗ hoặc trống, kiểm tra tỷ lệ/kích thước thay vì kết luận nguồn thiếu chữ. Lưu crop ở nơi làm việc riêng, không ghi đè ảnh truyện.

Mở ảnh theo lô nhỏ phù hợp ngữ cảnh, thường 2–4 trang. Nếu công cụ báo cắt bớt kết quả, các ảnh không hiện ra chưa được tính là đã xem. Không suy ra nội dung từ tên ảnh.

Sau mỗi lô có thể nối tiếp, lưu OCR rồi ghi mốc đã xem/đã chép/đã rà riêng. Trang đã mở có thể chưa được chép và lưu. Trước khi tiếp tục ở phiên khác, đọc đoạn cuối trong file cùng mốc ảnh để tránh chép trùng hoặc bỏ bóng nối trang.

## 4. Chốt thứ tự manga

Manga Nhật thường đọc khung từ phải sang trái, trên xuống dưới, nhưng bố cục trang là bằng chứng quyết định. Phân biệt:
- thứ tự trang trong tập;
- thứ tự khung trong một trang;
- thứ tự bóng trong một khung;
- thứ tự cột chữ dọc trong một bóng;
- câu liên tục bị ngắt sang bóng hoặc trang tiếp.

Không dùng một phép sắp x/y duy nhất cho cả bốn tầng. Hai khung có độ cao gần nhau vẫn có thể thuộc hai dải đọc khác nhau. Bóng lấn khung, lời ngoại cảnh, trang đôi và chuyển cảnh có thể làm quy tắc tọa độ đơn giản sai.

Nếu người dùng cung cấp OCR đã sắp thứ tự manga chuẩn, lấy đó làm trật tự gốc. Chỉ đổi khi ảnh cho thấy lỗi rõ ràng; ghi thay đổi và giữ khả năng truy ngược.

Một câu có thể kéo qua hai bóng. Hiểu trọn câu trước rồi phân phối phần Việt theo nhịp tương ứng. Đừng tự dồn hết vào bóng đầu hoặc đảo người nói chỉ để câu tròn.

### Ưu tiên nhận diện bóng thoại đôi

**Khi đường cắt trùng eo bóng đôi**, xem hai mép cùng tỉ lệ, thẳng hàng, đủ rộng để thấy trọn hai cụm chữ. Lần theo cả hai bên viền từ trên xuống dưới. Nếu khoang trên phình quanh cụm chữ thứ nhất, thu hẹp về mép cắt rồi lại nở ra quanh cụm chữ thứ hai, đó là dấu hiệu của bóng đôi dù không có nét ngăn ngang. Nếu chỉ có một lòng bóng liên tục, chữ cách nhau như các dòng trong cùng đoạn, có thể là một khoang bị cắt. Không dùng riêng khoảng cách chữ, số dòng, dấu câu hoặc khả năng ghép thành câu để quyết định.

Khi khó nhận diện, so chiều rộng lòng bóng tại **ba vị trí** trên cùng tỉ lệ, qua tâm cụm chữ trên, tại mép cắt và qua tâm cụm chữ dưới. Ước lượng bằng mắt hoặc đo khoảng cách giữa hai viền, bỏ qua đuôi bóng. Ví dụ `460 → 255 → 460` với hai cụm chữ nằm giữa hai vùng phình cho thấy eo nối, giữ **hai** đơn vị. Hai mép khớp nhau chỉ xác nhận ảnh nối đúng, chưa xác nhận số khoang. Với `440 → 460 → 440`, viền cong đều quanh một khối chữ liên tục có thể là một khoang. Các số chỉ minh họa, không đặt ngưỡng tự gộp. Nếu viền bị che hoặc có dấu hiệu mâu thuẫn, giữ riêng để kiểm lại.

1. Xem cả hình bóng và từng khối chữ, kể cả hai bên đường cắt ảnh. Nếu có hai khoang thoại riêng (chạm nhau, thắt eo, có cầu nối hoặc chung đuôi), tính **hai đơn vị**. Giữ thứ tự và mã ảnh bắt đầu chữ của từng khoang. Không gộp chỉ vì cùng người nói, viền liền, câu còn dang dở, hai lời giống nhau hay phần mềm OCR trả về một khối.
2. Chỉ ghép các mảnh thuộc **cùng một khoang** bị chia do cắt tệp hoặc vùng xem tạm. Một khoang có thể chứa nhiều dòng chữ do dàn trang. Nếu đường cắt đi qua một trong hai khoang của bóng đôi, chỉ nối mảnh của khoang đó, tổng vẫn là hai đơn vị. Đặt mỗi đơn vị ở ảnh có chữ đầu tiên của chính nó và giữ mọi header.
3. Với hai khoang nối thành một câu, hiểu trọn câu rồi dịch thành hai cặp theo nhịp gốc. Không dồn hết nghĩa sang một bên. Không tự thêm dấu kết câu, viết hoa lại đầu phần nối hay xóa điệp. Nếu chưa phân biệt được, giữ các phần riêng trong bản nháp, ghi `CHUA_DU_CAN_CU` kèm hai vị trí và kiểm ảnh trước khi duyệt.

## 5. Furigana/ruby và tên riêng

Đọc cả chữ chính lẫn chữ nhỏ. Ruby có thể là:
- Cách đọc tên riêng.
- Cách đọc đặc biệt do tác giả đặt.
- Một lớp nghĩa khác với kanji, tiếng nước ngoài hoặc từ chơi chữ.
- Lời nói thực tế khác với cách viết mang nghĩa.

Không đoán cách đọc tên từ kanji rồi đánh dấu “đã xác nhận”. Ví dụ giả định: ảnh ghi `和子` với ruby `かずこ`, đủ căn cứ chuyển âm thành `Kazuko` theo hệ romaji đã chọn. Chỉ có chữ `和子` thì chưa thể xác nhận riêng tên của nhân vật đó bằng một cách đọc thông dụng.

Trình tự giải quyết tên chưa rõ:
1. Tìm ruby trong lần xuất hiện đầu, phần giới thiệu nhân vật và các trang đã có.
2. Tìm cách gọi bằng kana trong thoại; đối chiếu người được gọi.
3. Tra nguồn chính thức của tác giả/nhà xuất bản hoặc tài liệu được người dùng cung cấp nếu có.
4. Nếu vẫn chưa chắc, ghi kanji, phương án tạm và bằng chứng còn thiếu. Tên phiên âm tạm phải nhất quán và được báo rõ.

Một kết quả tìm kiếm chung về cách đọc kanji không xác nhận tên của nhân vật. Không dùng bản dịch fan làm chứng cứ duy nhất khi ảnh mâu thuẫn.

Trong nguồn đối chiếu có thể ghi `和子（かずこ）` để giữ ruby, nếu mẫu cho phép. Không nối ruby vào dòng chính thành hai từ lặp. Nếu ruby mang nghĩa riêng, lưu cả hai lớp trong sổ trước khi quyết định dịch.

Giữ ruby tên riêng, cách đọc bất thường và ruby có dụng ý; không chép lặp toàn bộ cách đọc kanji thông thường nếu mẫu không yêu cầu. Ruby trên tên có thể là một lời gọi theo quan hệ chứ không phải cách đọc tên thật. Với ruby mang lớp nghĩa khác chữ chính, ghi cả hai lớp và xét chức năng trong cảnh; xem ví dụ tự đủ ngữ cảnh ở [ví dụ quyết định](examples.md). Không coi ruby là một bóng thoại riêng.

Bằng chứng mới ở chương sau có thể xác nhận tên tạm ở chương trước. Ghi trang xác nhận và rà các cách viết trong phạm vi được giao; không viết lại lịch sử rằng tên đầy đủ đã xuất hiện từ đầu. Tên nhãn hàng đọc phỏng đoán từ chữ viết tay không có cùng độ chắc với tên nhân vật có ruby in rõ.

## 6. Ngôn ngữ pha trộn

Trong OCR, chép nguyên mọi ngôn ngữ thực sự xuất hiện: chữ hoa/thường, tên, dấu kéo dài và cách ngắt có dụng ý. Engine ưu tiên tiếng Nhật có thể bỏ đoạn ngoại ngữ; phải dò bằng ảnh. Cách dịch hoặc giữ nguyên những đoạn này là lựa chọn riêng của bản dịch.

Katakana không tự động là tiếng Anh có chủ đích. Từ vay mượn thông dụng như `パソコン` trong lời Nhật thường có thể dịch theo nghĩa. Với lời chuyển sang ngoại ngữ hoặc ruby thể hiện cách nói riêng, lưu dấu hiệu ấy để bản dịch xử lý theo quy ước dự án.

Với lời ngoại ngữ được viết bằng kana, OCR vẫn giữ kana của nguồn. Chỉ chuyển thành cách viết ngoại ngữ trong bản dịch nếu có đủ căn cứ và phù hợp quy ước; ghi quyết định khi có nhiều khả năng. Không suy ra mọi katakana khác trong cùng chương cũng thuộc trường hợp ấy.

Chỗ chỉ có romaji có thể là tên Nhật, âm thanh hoặc chơi chữ, chưa chắc là tiếng Anh. Phải phân loại theo cảnh.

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
- không nhầm っ/つ, ゃ/や, ー/一, phủ định, chữ gần nét hoặc dấu câu có ý nghĩa;
- tên và ruby khớp; số tiền/ngày/thứ hạng khớp;
- chữ Anh, chữ nhỏ và chuyển trang được nhận ra;
- mọi khoảng không chắc đã ghi trang/vị trí cụ thể.

“Không đọc được” là trạng thái tư liệu, không phải giấy phép bịa. Tiếp tục các đoạn rõ; trước khi giao, tách phần còn thiếu thành ghi chú dễ xử lý.

## 9. OCR TXT thống nhất

Dùng một TXT OCR kèm một [JSON tọa độ](regions.md) cho mỗi chương, một dòng cho mỗi bóng/đơn vị nguồn. Mã `page_a`, `page_b` dưới đây chỉ minh họa cú pháp, phải thay bằng mã thật:

```text
//trang page_a
日本語の台詞。
次の台詞。
See you

//trang page_b
続きの台詞。
```

Đây là file chỉ chứa nguồn, khác với file dịch xen kẽ nguồn–đích. Khi tạo bản dịch, thêm `//` vào từng dòng nguồn, rồi đặt dòng Việt tương ứng ngay sau. Không thêm `//` lần nữa vào header.

Nếu câu nối qua hai bóng, vẫn lưu hai đơn vị theo thứ tự và đánh dấu liên kết trong sổ. Ruby cần giữ có thể viết `和子（かずこ）`, nhưng phải phân biệt ngoặc chép ruby với ngoặc thực sự in trong câu nếu điều đó ảnh hưởng nghĩa.

Nếu bắt buộc lưu OCR làm dở, dùng dấu rõ như `[[CHUA_DOC_RO: <ma-anh>/<vi-tri>]]` và ghi vấn đề trong sổ; thay phần trong ngoặc nhọn bằng vị trí thực. Đây không phải chữ nguyên tác. Không biến dấu ấy thành lời thoại ở bản dịch giao cuối. Không tự bỏ cả đơn vị để che chỗ thiếu.

Đọc lại file OCR cùng ảnh trước khi chuyển sang dịch. Không coi lần nhận chữ đầu tiên là bản nguồn sạch chỉ vì đã lưu đủ số dòng.

Nếu nhiệm vụ dừng ở OCR, vẫn phải giao JSON tọa độ, kiểm chéo từng khung và ghi rõ các chỗ không đọc được. Không tự thêm bản dịch vào nguồn; giữ nguyên mọi ngôn ngữ thực sự xuất hiện. Những yêu cầu về văn phong và cách viết tên trong bản Việt không cho phép biên tập lời nguyên tác.
