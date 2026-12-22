# Hồ sơ nhân vật, xưng hô và tóm tắt từng chương

Dùng khi người dùng yêu cầu tài liệu hỗ trợ cho từng chương. Không tự thêm hồ sơ vào mọi nhiệm vụ chỉ OCR/dịch. Hồ sơ phải đọc được độc lập, giúp dịch tiếp và truy lại chứng cứ; không thay thế nguyên văn, bản dịch hoặc sổ chung.

Tệp hồ sơ xuất theo yêu cầu. Tóm tắt và dữ kiện cho [bộ nhớ SQLite](series.md) vẫn cần lưu sau mỗi chương dịch đã duyệt.

## 1. Đọc và chọn dữ kiện

1. Xác định đúng chương, tên chương và phạm vi ảnh theo bảng kiểm kê. Đọc OCR **cùng tranh**, kể cả cảnh không thoại; nếu chỉ có chữ, ghi giới hạn ấy.
2. Đọc quy ước và chương mẫu để lấy cách gọi đã dùng. Khi cần tên đầy đủ, tra chéo các chương đã có; ghi rõ nguồn nằm ngoài chương đang lập hồ sơ.
3. Lập danh sách người trực tiếp xuất hiện, người chỉ được nhắc và người vô danh có vai trò. Đừng biến mọi tên công ty trong màn hình thành nhân vật; không thêm người không có vai trò chỉ để kéo dài danh sách.
4. Với từng khẳng định, phân biệt: tranh/lời dẫn xác nhận; lời tự thuật; lời của người khác; suy đoán; điều chưa rõ. Lưu trang cho tên, quan hệ hoặc diễn biến có thể gây tranh cãi.

## 2. File đầu ra và năm phần

Dùng `HO_SO/<mã>_nhan_vat_va_tom_tat.txt`, UTF-8, theo [mẫu hồ sơ](../assets/chapter-profile.template.txt). Thay phần trong ngoặc vuông bằng dữ kiện, bỏ mục không có thông tin; không để placeholder trong bản giao. Không dùng header `//trang` cho các dẫn chiếu ảnh trong hồ sơ, để tránh nhầm với OCR.

### 1. Quy ước sử dụng

Ghi ngắn: phạm vi chương; cách viết tên riêng và nguồn quy ước; nguồn mẫu của cách xưng hô; cách phân biệt điều đã chốt và đề xuất. Các quy tắc chung chỉ cần nhắc đủ để đọc file độc lập, không chép cả skill vào mỗi chương.

### 2. Nhân vật

Mỗi mục gồm:
- Tên dùng chính, tên in trong bản Anh, dạng gốc/cách đọc nếu có tài liệu chính thức bổ sung; không OCR chữ Trung còn trên ảnh Anh để điền hồ sơ. Thứ tự họ tên và kiểu phiên âm theo dự án. Dạng tên phụ dùng để tra cứu phải được ghi rõ chức năng, tránh tạo nhiều cách gọi chính mâu thuẫn nhau.
- Trạng thái bằng chứng: đã đọc rõ trong bản Anh / đã xác minh nguyên tác / tạm đọc / chưa rõ, cùng nguồn và trang xác nhận. Không phục dựng chữ gốc hoặc tên Hán–Việt từ Latin khi chưa xác định được chữ gốc.
- Vai trò và việc làm **trong chương**; quan hệ liên quan có chứng cứ. Tách “xuất hiện” với “được nhắc”; hồi tưởng cũng cần chỉ rõ.
- Xưng hô đã dùng trong mẫu hoặc phương án đề xuất cho bản dịch sau. Tránh đoán tuổi chính xác, nhánh họ, chức vụ, quan hệ yêu đương từ hình dáng hoặc một lời gọi.

Ghi riêng họ tên, tên tự, biệt hiệu, tước vị và vai vế đồng môn khi truyện có chứng cứ. Tránh gộp hai nhân vật chỉ vì trùng âm hoặc chức danh.

Người vô danh dùng nhãn mô tả ổn định như “người phụ nữ tại quầy”; không tự đặt tên. Nếu chỉ có họ, ghi họ, không hoàn thiện tên từ một người nổi tiếng trùng họ. Nếu tên đầy đủ xác nhận ở chương sau, viết “chương này gọi X; tên đầy đủ tra chéo ảnh Y, chương Z”.

### 3. Quan hệ và xưng hô có hướng

Viết riêng A → B và B → A, kèm **xưng / gọi / thời điểm hoặc cảnh**. Ví dụ giả định: mẫu đã chốt cách nói giữa cô giáo và học sinh trong giờ học:

```text
- Cô giáo → học sinh: cô / em; trong giờ học, theo mẫu.
- Học sinh → cô giáo: em / cô; trong giờ học, theo mẫu.
```

Đây không phải cặp xưng hô áp dụng cho mọi quan hệ thầy trò. Nếu chuyển giọng lúc cãi vã hoặc đóng vai, ghi phạm vi chuyển; đừng để một câu “tao–mày” trở thành quy ước cả chương. Giữ cách gọi người thân theo dự án khi sửa lặp. Phân biệt quan hệ với cách xưng: gọi “chú” không tự chứng minh quan hệ huyết thống.

Đặc biệt với `I/you/they`, không suy tuổi, vai vế, giới hoặc số lượng chỉ từ một đại từ. `Uncle/aunt/cousin` cũng chưa đủ chốt nhánh họ. Ghi căn cứ từ tranh, lời giải thích và mẫu; nếu vẫn thiếu, giữ mức chưa rõ thay vì bịa quan hệ để hoàn thiện bảng.

### 4. Tóm tắt cốt truyện

Kể bằng các đoạn liên kết theo thứ tự tiết lộ trong chương, đủ mở cảnh → biến cố → lựa chọn → kết quả/điểm dừng. Khi vào hồi tưởng, nêu mốc rồi trở lại hiện tại rõ ràng. Không cần liệt kê từng bóng thoại hoặc đặt số lượng từ cứng; độ dài theo số diễn biến cần giữ.

Giữ các phân biệt sau:
- “A cho rằng/lo rằng/nghe B kể…” khác “sự thật là…”. Lời nói dối và giả thuyết chưa được kiểm chứng phải còn người phát ngôn.
- Ý định, lời hứa và kế hoạch khác hành động đã hoàn tất. “Muốn gặp” không thành “đã gặp”.
- Phân biệt sự kiện thật trong mạch kể với hồi tưởng, tưởng tượng, giả định và lời kể chưa được xác minh. Giữ dấu hiệu chuyển lớp kể; không chuyển chi tiết từ lớp này thành kết luận về lớp khác.
- Một dấu hiệu hoặc cảm xúc chưa đủ chứng minh nguyên nhân, cơ chế hoặc kết quả chưa được tác giả xác nhận.
- Một người thích người khác không tự thành tình cảm hai chiều; quà tặng không tự là lời tỏ tình.
- Sự kiện xảy ra sau nhau chưa chắc có quan hệ nhân quả. Không thêm động cơ để làm mạch kể “tròn”.

Không đưa tiết lộ ở chương sau vào diễn biến của chương trước. Ngoại lệ phục vụ tra cứu như tên đầy đủ phải nằm ở hồ sơ và được gắn nguồn, không âm thầm trở thành tri thức của nhân vật tại thời điểm đó. Giữ câu hỏi bỏ ngỏ ở cuối chương nếu tác giả chưa trả lời.

### 5. Điểm cần giữ khi dịch

Chọn các chi tiết thuộc phạm vi tác động đến quyết định dịch: chuyển ngôn ngữ, chơi chữ, lời gọi dễ hiểu nhầm, thuật ngữ có định nghĩa riêng, chỗ chữ bị cắt, bằng chứng tên còn thiếu. Không chép hoặc dịch bù chữ/SFX Trung bị loại vào hồ sơ hay tóm tắt. Mỗi điểm nêu trang và tác động cụ thể; không lặp lại toàn bộ tóm tắt.

## 3. Nghiệm thu hồ sơ

- Đủ một file cho mỗi chương được giao, đúng chương/phạm vi và năm phần nếu dùng mẫu mặc định.
- Mọi tên trong tiêu đề, danh sách, quan hệ và tóm tắt khớp sổ tên; tên tạm hoặc dạng chỉ xác nhận trong bản Anh không bị gọi là “chuẩn nguyên tác”.
- Quan hệ hai chiều và cảnh đổi giọng nhất quán; phương án mới được ghi là đề xuất, không giả là đã có trong bản dịch.
- Mỗi ý trong tóm tắt truy được về chương; không có tiết lộ tương lai hoặc kết luận vượt chứng cứ.
- Đọc riêng tiếng Việt, sửa lặp trong câu/hai câu liền nhau/cả đoạn bằng lược hoặc viết lại; hạn chế tối đa “nó”, rút câu suy nghĩ theo đúng chức năng khi có. Giữ đủ tên để không nhập nhằng chủ thể. Không lặp dài phần nhân vật trong phần tóm tắt.
- Không chèn ghi chú vào OCR và không tính các hồ sơ này vào kiểm tra độ phủ trang nguồn. Nếu chỉ sửa tên trong hồ sơ, kiểm tra phần nguồn không bị đổi theo.

Script kiểm tra TXT của skill không xác nhận chất lượng hồ sơ. Kiểm tra mục, tên và dẫn chiếu hỗ trợ việc đọc lại; vẫn phải đối chiếu nội dung với tranh và nguồn.
