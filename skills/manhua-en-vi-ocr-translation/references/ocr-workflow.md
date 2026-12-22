# OCR nguồn tiếng Anh: từ ảnh đến văn bản có thể đối chiếu

## Phạm vi ngôn ngữ bắt buộc

Khi làm bản tiếng Anh, **không OCR bất kỳ chữ hoặc SFX tiếng Trung nào còn trong ảnh**: thoại, lời dẫn, tiêu đề, biển hiệu, chữ nền, chú thích nguyên tác đều bị loại. Không chép lại, chuyển sang phiên âm Latin hoặc dịch bù phần Trung vào OCR hay TXT dịch. Các yêu cầu “đủ chữ”, “mọi bóng”, “không bỏ chữ nhỏ” bên dưới chỉ áp dụng cho nội dung thuộc phạm vi này.

- Nếu SFX/chữ Trung có bản dịch hoặc chú giải tiếng Anh, chỉ chép phần tiếng Anh theo phạm vi SFX/chữ nền đã chốt; không ghi cả hai thành hai đơn vị.
- Trong vùng pha Anh–Trung, chỉ chép phần Anh theo vị trí/thứ tự thực; không nối các mảnh thành câu mới hoặc đoán chữ thay phần Trung. Nếu cần giải thích cấu trúc, ghi vị trí vùng bị loại trong sổ, không chép nguyên văn Trung.
- Bỏ phần Trung có chủ đích không phải lỗi thiếu chữ hay chữ chưa đọc rõ: không thêm dòng trống giữ chỗ, dấu `[[CHUA_DOC_RO]]`, bản phiên âm hoặc lời giải thích vào OCR. Trang chỉ có chữ Trung vẫn giữ header, không có dòng nội dung; ghi lý do ngoài file giao nếu cần.
- Không coi tên Trung viết bằng Latin trong bản Anh là chữ Trung cần bỏ. Tên riêng, mã và từ vay mượn thuộc văn bản Anh vẫn giữ theo nguồn.

## 1. Kiểm kê đầu vào

Tìm ảnh, PDF/CBZ nếu có, OCR, bản dịch và hướng dẫn. Ưu tiên công cụ liệt kê file; không đọc hàng loạt file nhị phân vào hội thoại.

Ghi cho mỗi chương:
- Danh sách ảnh theo thứ tự đọc, kiểu đánh số và số lượng.
- Trang bìa, trang đôi, trang trắng, ngoại truyện, trang lặp hoặc thiếu.
- File OCR tương ứng; ảnh nào đã được OCR, ảnh nào chưa có.
- Bản mẫu, bản nháp, bản đã giao; không nhầm bản mẫu với OCR thô.
- Phạm vi người dùng giao và phần chỉ dùng tham khảo; không suy việc được đọc chương mẫu thành quyền sửa đè chương ấy.
- Phiên bản tiếng Anh: tác phẩm viết bằng tiếng Anh hay bản dịch trung gian; hướng trang/khung đã được xác nhận từ sách và bố cục. Không suy tên gốc hoặc chi tiết nguyên tác chưa có từ một lựa chọn của bản Anh.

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

Dùng để tạo bản nháp chữ và tọa độ nếu được hỗ trợ. Kiểm tra tài liệu chính thức của phiên bản đang dùng trước khi áp dụng cờ lệnh/API. Không giả định engine nhận tiếng Anh thì hiểu được bố cục manhua, font toàn chữ hoa, thoại xoay hoặc chữ SFX cách điệu.

Chọn tiếng Anh và vùng chữ thuộc phạm vi nếu công cụ hỗ trợ; không chạy thêm lượt nhận dạng tiếng Trung. Nếu engine tự trả chữ Trung, đối chiếu ảnh để loại phần ấy khỏi bản OCR làm việc/giao, không biến kết quả ngoài phạm vi thành đơn vị cần dịch. Log thô do công cụ tạo, nếu giữ để truy vết, phải tách khỏi file giao. Không xóa mọi ký tự Hán bằng regex: hệ chữ không tự xác định ngôn ngữ.

Chạy thử trên vài trang đại diện: thoại toàn chữ hoa, chữ nghiêng/viết tay, chữ nhỏ, chữ đè nền, từ ngắt cuối dòng và câu pha ngoại ngữ. Đánh giá lỗi thực tế trước khi chạy cả tập. Nếu engine bỏ chữ nhỏ, tách sai bóng hoặc trả thứ tự sai, vẫn có thể dùng chữ thô nhưng không dùng thứ tự đó làm chuẩn.

Giữ raw OCR riêng. Chỉnh lỗi trên bản đối chiếu, kèm trang và vị trí. Không âm thầm sửa ngữ pháp câu Anh thành câu “đúng chuẩn” chỉ vì bản gốc dùng tiếng lóng, tiếng vấp hoặc lời vụng; phân biệt lỗi engine với chữ thực sự in trên ảnh.

### Chỉ có OCR, không có ảnh

Có thể dịch hoặc rà văn phong nếu được giao. Ghi rõ chưa đối chiếu tranh, tên đọc và người nói chưa được kiểm chứng bằng hình. Khi người dùng đòi kiểm tra ảnh mà ảnh chưa truy cập được, yêu cầu phần còn thiếu; vẫn làm các kiểm tra độc lập. Không tự nhận hoàn thành khâu thị giác.

## 3. Xem ảnh theo ba lớp

Đo [tọa độ mỗi vùng](regions.md) trong lúc đọc ảnh, kể cả SFX, chữ nền và chú âm thuộc phạm vi. Ghi mã ảnh, dòng nguồn và các hộp bao đến tận rìa stroke. Ảnh xem tạm có thể bị thu nhỏ, phải quy đổi về lưới pixel gốc. Với một khoang vắt qua các ảnh, ghi riêng tọa độ từng mảnh. Bóng đôi có hai đơn vị riêng ngay cả khi dùng chung đuôi.

1. **Toàn trang:** nắm cảnh, vị trí nhân vật, chuyển thời gian, hồi tưởng, lời dẫn và hướng đọc.
2. **Từng khung/bóng:** xác định đuôi bóng, nét mặt, miệng, hướng nhìn; nhận ra thoại thường, suy nghĩ, tiếng từ ngoài khung, tiếng máy/điện thoại.
3. **Vùng chữ nhỏ:** phóng hoặc crop để đọc dấu nháy trong dạng rút gọn, phủ định, tên trên biển, chú thích, chữ chen cạnh bóng và âm thanh có nghĩa thuộc phạm vi; bỏ chữ/SFX Trung, kể cả chú thích gốc.

Crop chỉ để quan sát, không thay thế ảnh gốc. Chỉ phóng lớn không thể phục hồi chi tiết vốn không tồn tại; không đoán thêm nét chữ từ ảnh nhòe. Xem lại toàn trang sau crop để tránh mất chủ thể.

Đọc kích thước ảnh thật trước khi đặt tọa độ crop. Ảnh thu nhỏ trong công cụ không nhất thiết có cùng hệ tọa độ với file; không dùng chiều rộng của trang đơn cho trang đôi. Nếu crop ra sai chỗ hoặc trống, kiểm tra tỷ lệ/kích thước thay vì kết luận nguồn thiếu chữ. Lưu crop ở nơi làm việc riêng, không ghi đè ảnh truyện.

Mở ảnh theo lô nhỏ phù hợp ngữ cảnh, thường 2–4 trang. Nếu công cụ báo cắt bớt kết quả, các ảnh không hiện ra chưa được tính là đã xem. Không suy ra nội dung từ tên ảnh.

Sau mỗi lô có thể nối tiếp, lưu OCR rồi ghi mốc đã xem/đã chép/đã rà riêng. Trang đã mở có thể chưa được chép và lưu. Trước khi tiếp tục ở phiên khác, đọc đoạn cuối trong file cùng mốc ảnh để tránh chép trùng hoặc bỏ bóng nối trang.

## 4. Thứ tự đọc manhua và điểm nối ảnh

Với manhua cuộn dọc, đọc từ trên xuống. Bản ngang hiện đại thường đọc trái sang phải trong từng hàng. Bản in có thể đi từ phải sang trái, nhất là khi chữ xếp dọc. Kiểm tra hướng thực tế của ấn bản, kể cả trang đôi. Không suy hướng khung từ giản thể hay phồn thể. Chữ Anh trong bóng đọc từ trái sang phải. Giữ thứ tự khung của chính ấn bản, kiểm tra bản đã lật hay sắp chữ lại.

1. Nhận dạng cuộn dọc, trang đơn hay trang đôi. Tách thứ tự tệp, dải cảnh, khung, bóng và dòng chữ. Không sắp mọi bóng bằng một phép so tọa độ. Dùng khoảng trắng, đường viền, đuôi bóng, lời đáp và hành động để kiểm tra. Hai khung lệch tầng không nhất thiết cùng hàng.
2. Với ảnh dài, xem lần lượt các vùng từ trên xuống ở độ phóng đủ đọc, có phần chồng để theo được cả bóng. Đánh dấu vùng cuối đã xem. Mở đồng thời đáy ảnh trước và đầu ảnh sau khi có đường cắt. Giữ các vùng xem tạm ở `QA/_work/<mã>/`, không tạo header cho vùng crop.
3. Khi **một khoang duy nhất** bị cắt qua hai ảnh gốc, ghép phần chữ nhìn thấy theo mạch, chép đúng một lần dưới mã ảnh có phần chữ đầu tiên. Trước khi ghép, ghi cả hai mã, hình dạng hai bên viền và số khoang vào QA. Nếu có eo nối giữa hai cụm chữ, giữ hai đơn vị theo mục bóng thoại đôi bên dưới. Ảnh sau vẫn có header dù hết chữ khác. Nếu là **hai bóng khác nhau** nối cùng câu, giữ hai đơn vị và dịch theo nhịp tương ứng. Chỉ bỏ trùng khi đối chiếu tranh xác nhận cùng nét vẽ và chữ ở vùng chồng. Không xóa câu lặp có chủ ý.
4. Phân biệt lời dẫn nổi giữa hai khung, độc thoại, âm thanh, tin nhắn, thông báo hệ thống và thoại trong cảnh. Đọc luồng trò chuyện theo thời gian có căn cứ. Không gán cho nhân vật bên cạnh chỉ vì chữ ở gần.
5. Với OCR đã chốt, giữ thứ tự trừ khi tranh xác nhận lỗi. Ghi căn cứ sửa và kiểm lại cả hai phía điểm nối, kể cả ranh giới lô của hai reviewer.

Một câu có thể kéo qua hai bóng. Hiểu trọn câu trước rồi phân phối phần Việt theo nhịp tương ứng. Đừng tự dồn hết vào bóng đầu hoặc đảo người nói chỉ để câu tròn.

### Ưu tiên nhận diện bóng thoại đôi

**Khi đường cắt trùng eo bóng đôi**, xem hai mép cùng tỉ lệ, thẳng hàng, đủ rộng để thấy trọn hai cụm chữ. Lần theo cả hai bên viền từ trên xuống dưới. Nếu khoang trên phình quanh cụm chữ thứ nhất, thu hẹp về mép cắt rồi lại nở ra quanh cụm chữ thứ hai, đó là dấu hiệu của bóng đôi dù không có nét ngăn ngang. Nếu chỉ có một lòng bóng liên tục, chữ cách nhau như các dòng trong cùng đoạn, có thể là một khoang bị cắt. Không dùng riêng khoảng cách chữ, số dòng, dấu câu hoặc khả năng ghép thành câu để quyết định.

Khi khó nhận diện, so chiều rộng lòng bóng tại **ba vị trí** trên cùng tỉ lệ, qua tâm cụm chữ trên, tại mép cắt và qua tâm cụm chữ dưới. Ước lượng bằng mắt hoặc đo khoảng cách giữa hai viền, bỏ qua đuôi bóng. Ví dụ `460 → 255 → 460` với hai cụm chữ nằm giữa hai vùng phình cho thấy eo nối, giữ **hai** đơn vị. Hai mép khớp nhau chỉ xác nhận ảnh nối đúng, chưa xác nhận số khoang. Với `440 → 460 → 440`, viền cong đều quanh một khối chữ liên tục có thể là một khoang. Các số chỉ minh họa, không đặt ngưỡng tự gộp. Nếu viền bị che hoặc có dấu hiệu mâu thuẫn, giữ riêng để kiểm lại.

1. Xem cả hình bóng và từng khối chữ, kể cả hai bên đường cắt ảnh. Nếu có hai khoang thoại riêng (chạm nhau, thắt eo, có cầu nối hoặc chung đuôi), tính **hai đơn vị**. Giữ thứ tự và mã ảnh bắt đầu chữ của từng khoang. Không gộp chỉ vì cùng người nói, viền liền, câu còn dang dở, hai lời giống nhau hay phần mềm OCR trả về một khối.
2. Chỉ ghép các mảnh thuộc **cùng một khoang** bị chia do cắt tệp hoặc vùng xem tạm. Một khoang có thể chứa nhiều dòng chữ do dàn trang. Nếu đường cắt đi qua một trong hai khoang của bóng đôi, chỉ nối mảnh của khoang đó, tổng vẫn là hai đơn vị. Đặt mỗi đơn vị ở ảnh có chữ đầu tiên của chính nó và giữ mọi header.
3. Với hai khoang nối thành một câu, hiểu trọn câu rồi dịch thành hai cặp theo nhịp gốc. Không dồn hết nghĩa sang một bên. Không tự thêm dấu kết câu, viết hoa lại đầu phần nối hay xóa điệp. Nếu chưa phân biệt được, giữ các phần riêng trong bản nháp, ghi `CHUA_DU_CAN_CU` kèm hai vị trí và kiểm ảnh trước khi duyệt.

## 5. Chữ Anh dễ nhầm, chữ nhỏ và tên riêng

Đối chiếu kỹ `I/l/1`, `O/0`, `rn/m`, `cl/d`, dấu nháy thẳng/cong, dấu chấm, phẩy, gạch nối và gạch ngắt lời. Bản OCR thô giữ kiểu chữ nguồn để truy vết; bản giao chuẩn hóa hoa/thường theo phần dưới, vẫn giữ nguyên từ ngữ, chính tả và dấu câu đã xác minh. Font toàn chữ hoa không tự chứng minh nhân vật đang hét. Nếu kiểu nhấn đậm/nghiêng mang ý nghĩa mà TXT không thể hiện, ghi trong sổ hoặc theo ký hiệu đã chốt, không tự chèn lời giải thích vào bóng.

### Chuẩn hóa chữ hoa/thường cho OCR giao

Font manhua tiếng Anh có thể làm mọi chữ trông như IN HOA. **Bản OCR giao phải dùng cách viết bình thường (sentence case)**: hoa đầu câu, đại từ `I` và các dạng `I'm/I'll/I'd/I've`, tên riêng, địa danh, chữ viết tắt và cách viết chính thức. Không viết thường toàn bộ và không viết hoa đầu từng từ kiểu tiêu đề.

1. Đọc đúng nội dung rồi mới chuẩn hóa; không dùng `.lower()`, `.capitalize()` hay `.title()` hàng loạt để quyết định tên và ranh giới câu.
2. Xác định câu có nối sang bóng tiếp theo không. Đầu bóng không tự là đầu câu; phần nối giữa câu không tự viết hoa. Chú ý dấu chấm trong viết tắt, dấu ba chấm và lời trích.
3. Khóa tên đã xác minh, từ viết tắt, thương hiệu có cách viết riêng. Khi tên chưa rõ, ghi nghi vấn thay vì đoán từ chữ hoa trong font.
4. Giữ nguyên mã, mật khẩu, URL, địa chỉ email, ký hiệu và chuỗi mà hoa/thường là dữ kiện. Không chuẩn hóa các lần nhập sai/cố ý viết khác thành một chuỗi đúng chung.
5. Chữ hoa có dụng ý nhấn giọng phải được ghi nhận riêng để dịch đúng; không suy mọi bóng chữ hoa đều là tiếng hét. Nếu dạng chữ là manh mối của câu đố, bảo toàn dạng ấy và ghi ngoại lệ thay vì làm mất chứng cứ.

Ví dụ giả định: `I CAN'T MEET MAY AT NASA TODAY.` → `I can't meet May at NASA today.` khi cảnh xác nhận **May** là tên người và **NASA** là chữ viết tắt. `ENTER aB12 NOW.` → `Enter aB12 now.` khi `aB12` là mã. Không áp cách viết tên trong ví dụ cho câu khác chưa rõ nghĩa.

Áp dụng cùng quy tắc cho file OCR sạch và dòng nguồn trong TXT dịch. Giữ bản thô riêng nếu đã tạo; không đổi ảnh hoặc xóa dấu vết đối chiếu. Reviewer phải phân biệt sự chuẩn hóa hợp lệ với lỗi đọc chữ hoặc làm hỏng mã.

Đặc biệt rà `can't/can`, `won't/wont`, `we're/were`, `it's/its`, `I'll/ill`. Không tự mở rộng `he's`, `I'd`, `ain't`, `gonna` hoặc sửa tiếng địa phương ở bước OCR. Một dấu nháy mất có thể đổi cả phủ định, thì hoặc chủ thể.

**Ngắt cuối dòng:** chỉ ghép `to-` cuối dòng với `morrow` đầu dòng thành `tomorrow` khi ảnh và bố cục xác nhận đây là ngắt từ dàn trang. Giữ gạch nối thật trong từ ghép, tiếng lắp (`I-I...`) và lời bị cắt ngang (`I was—`). Nếu chưa chắc, lưu phần đọc được cùng nghi vấn; không dùng thao tác xóa mọi dấu gạch cuối dòng.

Tên Latin chứng minh cách ghi trong bản Anh. Kiểm từng dấu, đối chiếu các lần xuất hiện, nguồn tác giả và nhà xuất bản. Không tự phục dựng chữ gốc, đảo thứ tự họ tên hoặc đổi sang một tên quen thuộc. Ghi tên tạm và trang cần xác minh.

Không lấy chữ Trung hoặc chú thích chữ nhỏ còn trên trang Anh làm một phần OCR. Khi cần xác minh tên, dùng tên in trong phần Anh và nguồn chính thức bổ sung có dẫn chứng; không phục dựng chữ gốc từ Latin hoặc thêm chữ Trung vào dòng nguồn.

Bằng chứng mới ở chương sau có thể xác nhận tên tạm ở chương trước. Ghi trang xác nhận và rà các cách viết trong phạm vi được giao; không viết lại lịch sử rằng tên đầy đủ đã xuất hiện từ đầu. Tên nhãn hàng đọc phỏng đoán từ chữ viết tay không có cùng độ chắc với tên nhân vật in rõ.

## 6. Ngôn ngữ pha trộn

Trong OCR, chép đủ nội dung thuộc phạm vi, tên, dấu kéo dài và cách ngắt có dụng ý; tiếng Trung luôn bị loại theo quy tắc đầu tài liệu. Chuẩn hóa kiểu chữ Anh đúng quy tắc trên; không dịch hay sửa lời trong dòng OCR. Engine ưu tiên tiếng Anh có thể làm mất ký tự có dấu trong ngoại ngữ khác thuộc phạm vi; phải dò bằng ảnh.

Trong bản dịch, **lời Anh thông thường phải được dịch**. Việc bản Anh trình bày toàn bộ truyện bằng cùng một ngôn ngữ không chứng minh các nhân vật trong thế giới truyện đều nói tiếng Anh. Chỉ xác nhận chuyển ngôn ngữ khi có bằng chứng như lời dẫn, phản ứng không hiểu, ký hiệu được chú giải hoặc nguyên tác được cung cấp; chữ nghiêng đơn lẻ cũng có thể chỉ là nhấn giọng.

Tên Latin, phiên âm Latin, tiếng kêu và mã không tự đồng nghĩa với một câu Anh. Chữ/SFX Trung còn trong nền không được chép hoặc phiên âm để đưa trở lại OCR. Dấu ngoặc chỉ ngôn ngữ hoặc ghi chú tiếng Anh của dịch giả trong ấn bản cần phân biệt với lời nhân vật; không tự đưa vào miệng người nói.

## 7. Chữ nhỏ, SFX và chữ trong cảnh

Không bỏ chữ thuộc phạm vi vì kích thước nhỏ. Xét lời lẩm bẩm, chú thích, thông báo điện thoại, biển chỉ dẫn, bảng giá, ngày tháng, tiêu đề và SFX có vai trò kể chuyện; quy tắc này không mở rộng sang phần tiếng Trung đã loại.

Phạm vi SFX:
- Mẫu dịch cả SFX thì làm tương tự trong phạm vi ngôn ngữ cho phép; nếu chưa có mẫu, dịch những tiếng có thể đọc và có tác dụng với cảnh. SFX Trung vẫn bị loại, dù mẫu cũ từng chép chúng.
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
- không bỏ một bóng thuộc phạm vi, không lặp một bóng hai lần; không đưa chữ/SFX Trung vào file;
- không nhầm chữ gần nét, mất `not/n't`, dấu nháy hoặc gạch ngắt; kiểm việc ghép từ cuối dòng;
- tên/chữ nhỏ thuộc phạm vi khớp; số tiền/ngày/thứ hạng khớp;
- các ngôn ngữ thuộc phạm vi, kiểu nhấn có dụng ý và chuyển trang được nhận ra;
- bản giao viết hoa/thường bình thường; `I`, tên và viết tắt đúng dạng, mã nhạy hoa/thường được bảo toàn, phần nối bóng không bị viết hoa máy móc;
- mọi khoảng không chắc đã ghi trang/vị trí cụ thể.

“Không đọc được” là trạng thái tư liệu, không phải giấy phép bịa. Tiếp tục các đoạn rõ; trước khi giao, tách phần còn thiếu thành ghi chú dễ xử lý.

## 9. OCR TXT thống nhất

Dùng một TXT OCR kèm một [JSON tọa độ](regions.md) cho mỗi chương, một dòng cho mỗi bóng/đơn vị nguồn. Mã `page_a`, `page_b` dưới đây chỉ minh họa cú pháp, phải thay bằng mã thật:

```text
//trang page_a
I can't go tomorrow.
See you!

//trang page_b
Let's wait here.
```

Đây là file chỉ chứa nguồn, khác với file dịch xen kẽ nguồn–đích. Khi tạo bản dịch, thêm `//` vào từng dòng nguồn, rồi đặt dòng Việt tương ứng ngay sau. Không thêm `//` lần nữa vào header.

Nếu câu nối qua hai bóng, vẫn lưu hai đơn vị theo thứ tự và đánh dấu liên kết trong sổ. Ghi chú chữ nhỏ thuộc phạm vi, kiểu nhấn và dấu ngắt phải theo quy ước đã chốt; không làm người đọc tưởng ghi chú do OCR thêm là chữ có sẵn trong câu.

Nếu bắt buộc lưu OCR làm dở, dùng dấu rõ như `[[CHUA_DOC_RO: <ma-anh>/<vi-tri>]]` và ghi vấn đề trong sổ; thay phần trong ngoặc nhọn bằng vị trí thực. Đây không phải chữ nguyên tác. Không biến dấu ấy thành lời thoại ở bản dịch giao cuối. Không tự bỏ cả đơn vị để che chỗ thiếu.

Đọc lại file OCR cùng ảnh trước khi chuyển sang dịch. Không coi lần nhận chữ đầu tiên là bản nguồn sạch chỉ vì đã lưu đủ số dòng.

Nếu nhiệm vụ dừng ở OCR, vẫn phải giao JSON tọa độ, kiểm chéo từng khung và ghi rõ các chỗ thuộc phạm vi chưa đọc được. Không tự thêm bản dịch vào nguồn; giữ nguyên lời thuộc phạm vi, loại chữ/SFX Trung theo quy tắc trên. Những yêu cầu về văn phong và cách viết tên trong bản Việt không cho phép biên tập lời nguyên tác.
