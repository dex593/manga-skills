# Tọa độ vùng chữ khi OCR

Áp dụng cho mọi lần tạo hoặc sửa OCR, kể cả chỉ OCR. Agent chính tạo `OCR/<mã>_regions.json` cùng `OCR/<mã>_ocr.txt`. Giữ nguyên ảnh gốc. Đầu ra để định vị và cắt chữ, không phải khung bao toàn bộ bóng. Cần Python 3.9+ và Pillow đọc được định dạng ảnh. Nếu thiếu, dùng `python -m pip install Pillow` trong môi trường dự án. Nếu không thể đọc đúng pixel hoặc không có sub-agent xem được ảnh, giữ bản nháp, ghi rõ phần thiếu, không ký duyệt.

## 1. Đo tại ảnh gốc

- Mở đúng tệp, kiểm tra kích thước gốc. Tọa độ tuyệt đối bằng pixel trên lưới lưu trong tệp, trước xoay theo EXIF. Gốc trên trái, x sang phải, y xuống dưới. Không đo trên thumbnail. Khi đã phóng, xoay, ghép hay crop để quan sát, đổi ngược về ảnh gốc, làm tròn mép trái/trên xuống và phải/dưới lên. Kiểm lại ở tỉ lệ 1:1 hoặc lớn hơn.
- `bbox = [x0, y0, x1, y1]` gồm pixel đầu, loại mép phải và dưới. Theo [quy ước pixel của Pillow](https://pillow.readthedocs.io/en/stable/handbook/concepts.html#coordinate-system), dùng bốn số nguyên, `0 ≤ x0 < x1 ≤ width` và `0 ≤ y0 < y1 ≤ height`. Cắt chính xác bằng `image.crop((x0, y0, x1, y1))`. Ví dụ chữ kể cả viền nằm từ cột 20 đến 89 và hàng 40 đến 69 thì khung sát nét là `[20,40,90,70]`, khung giao nên là `[18,38,92,72]`.
- Đo đến **pixel ngoài cùng của toàn bộ chữ**. Tính cả stroke nhiều lớp sáng/tối, rìa khử răng cưa, bóng đổ thuộc chữ, dấu câu rời, dấu thanh, chấm, chú âm, chữ nhỏ và nét kéo dài thuộc đơn vị. Rà cả bốn cạnh và góc trên nền sáng lẫn tối. Không chỉ đo phần ruột chữ, không cộng cố định vài pixel vào hộp OCR thô rồi coi là đủ.
- Với nhiều cột, ruby hoặc dấu rời, lấy hợp tất cả thành phần cùng đơn vị. Kiểm nét xa nhất ở từng cạnh trước khi cộng đệm. Với viền trắng trên nền chấm hoặc hoa văn, so độ tương phản ngay cạnh chữ để tránh bỏ sót viền sáng.
- Sau khi đã tính đủ nét, bắt buộc nới ít nhất 2 px ngoài `ink_bbox` ở mỗi cạnh còn chỗ, tối đa 6 px. Chỉ được chạm mép ảnh khi chữ thật sự chạm mép ảnh. Mở crop đúng `bbox` ở ít nhất 4× và kiểm bốn cạnh, bốn góc trên ảnh gốc rộng hơn. Nếu ruby, dấu, antialias, stroke sáng/tối hoặc nét chữ còn chạm hay tiếp tục ra ngoài mép, đánh `FAIL`, đo lại từ ảnh gốc rồi tạo preview mới. Không dùng connected component của nét đậm riêng lẻ làm biên. Nếu chính ảnh bị cụt chữ, khoanh đủ phần thấy được, tìm mảnh nối và ghi rõ phần thiếu. Không xác nhận phần không thấy. Tránh khoanh cả bóng, khung tranh hay chữ bên cạnh.
- Lưu theo đúng phạm vi ngôn ngữ/SFX của skill. Mỗi dòng nguồn ứng với một `unit` theo thứ tự TXT, gồm mã trang, số dòng OCR trên trang tính từ 1 (bỏ header và dòng trắng), nguyên văn và danh sách `boxes`. Mỗi khung mang mã ảnh thật của phần chữ ấy. Chữ nghiêng, cong, rời, nhiều cột hoặc phụ chú xa có thể cần nhiều khung nhỏ cho một dòng. Không tạo thêm lời thoại để khớp số khung.
- **Bóng đôi luôn là hai đơn vị có các khung riêng.** Một khoang bị cắt qua tệp vẫn là một dòng ở ảnh có chữ đầu tiên, với các hộp riêng trên từng ảnh theo thứ tự. Không dùng một hộp vượt biên hoặc tọa độ ảnh ghép. Ảnh chỉ có phần tiếp nối hoặc không chữ vẫn có mục trong `pages` và header trong TXT. Đối chiếu cả vùng ảnh chồng nhau, không chép trùng lời.

## 2. Tạo và kiểm tra JSON

Làm từ gốc đã xác minh theo [quy trình chương](series.md). Đo và ghi các vùng ngay khi OCR từng lô. Agent phụ kiểm độc lập từng lô, sau đó kiểm tra lại trên tệp chương hoàn chỉnh. Chạy `start --mode ocr` trước khi OCR như thường lệ. Khi đủ header và dòng nguồn, tạo khung JSON từ TXT bằng lệnh dưới. Mọi lệnh dùng cùng `--manifest` khi có danh sách trang riêng.

```sh
python "<skill>/scripts/series.py" regions tau-dem chuong_01 --images "chapter 1"
```

Lần đầu lệnh tạo `OCR/chuong_01_regions.json` với tọa độ trống. Agent điền kết quả đo vào `boxes`, giữ nguyên tên ảnh, kích thước, thứ tự, mã băm và nội dung TXT. Nếu đã có file, lệnh chỉ tạo lại mẫu trống ở `QA/_work/chuong_01/regions.template.json`. Khi đổi ảnh hay OCR, đối chiếu từng dòng rồi cập nhật đúng file giao. Không sao chép mù các hộp theo số thứ tự cũ.

Ví dụ một phần tử trong `units` có chữ trên hai ảnh liên tiếp.

```json
{"page":"001","line":3,"text":"Wait for me!","boxes":[
  {"page":"001","bbox":[70,962,203,1000]},
  {"page":"002","bbox":[68,0,228,46]}
]}
```

Sau khi điền xong, tạo ảnh kiểm, không sửa ảnh truyện.

```sh
python "<skill>/scripts/series.py" regions tau-dem chuong_01 --images "chapter 1" --preview
```

Thư mục `QA/_work/chuong_01/regions/<đầu mã băm>/` chứa `review.template.json` và hai PNG cho mỗi khung. ID `0003-02` chỉ đơn vị thứ 3 của toàn chương, hộp thứ 2 của đơn vị đó. `0003-02.png` là phần cắt đúng tọa độ, `0003-02.context.png` mở rộng 40 px quanh hộp nếu còn chỗ. Vạch xanh ở lề ngoài chỉ cột và hàng đầu/cuối được lấy. Chúng không che chữ. Tọa độ trên ảnh xem thử không dùng làm tọa độ giao.

## 3. Nghiệm thu độc lập từng vùng

1. Giao sub-agent khác đọc ảnh gốc, kiểm kê cả trang và tự đo từng vùng tại kích thước gốc **trước khi xem tọa độ của agent chính**. Dùng ảnh gốc để tìm chữ bỏ sót ngoài mọi hộp. Đo riêng hình chữ nhật sát toàn bộ nét và stroke (`ink_bbox`) không thêm đệm. Không lấy số của agent chính rồi trừ đệm suy ngược.
2. Sau đó so với TXT, từng `bbox`, ảnh cắt và ảnh có lề. Đối chiếu đúng ảnh, đúng dòng, đủ dấu và nét, không lấy nhầm bóng khác. Với nền phức tạp, phóng từng cạnh và đo lại. Chỉ nhìn crop cắt sẵn không thể phát hiện phần chữ bị bỏ ngoài khung. Với bóng đôi và mảnh qua tệp, kiểm cả số đơn vị và tất cả các hộp.

**Không coi crop vừa đủ nét đậm là đạt.** Reviewer phải làm một lượt kiểm mép riêng ở ít nhất 4×, so crop với ảnh gốc rộng hơn và tự đo `ink_bbox` trước khi xem `bbox` của agent chính. Ruby/furigana, dấu chấm dọc, antialias, viền trắng và stroke phải nằm trọn trong crop. Chỉ cần một nét chạm hoặc lọt ngoài mép là `FAIL`, không được sửa `ink_bbox` theo `bbox` hiện hành hay kế thừa PASS cũ.
3. Sub-agent điền bản sao của `review.template.json` vào `QA/OCR/chuong_01.regions.review.json`. Giữ `regions_sha256`, ghi `reviewer` là định danh thật của người kiểm. Đánh dấu từng mã ảnh trong `pages`, kể cả trang trắng. Ở từng ID trong `boxes`, giữ `page`, điền `ink_bbox` độc lập và `status`. Chỉ ghi `PASS` cho ảnh hoặc hộp đã đạt. Ghi `FAIL` hoặc `CHUA_DU_CAN_CU` khi cần sửa hoặc chưa đủ chứng cứ. Ghi cạnh bị lỗi, tọa độ đề xuất, bằng chứng và vòng sửa trong báo cáo Markdown. Khi chia lô, reviewer tổng hợp kiểm đủ các kết quả trước khi xác nhận toàn chương.
4. Sai một nét, thiếu một hộp, sai ảnh hoặc nhập nhầm hai khoang đều chặn nghiệm thu, bất kể điểm OCR. Agent chính sửa JSON hoặc TXT. Tạo lại preview và giao reviewer đối chiếu bản mới. Không tự điền PASS, đổi mã băm thay reviewer hoặc coi lệnh thành công là đã kiểm nội dung.
5. Chạy `series.py check ... --ocr-only`. Xem `OCR.regions.reviewed` và `OCR.reviewed`, cả hai phải đúng khi hoàn tất OCR mới. Dấu duyệt tọa độ gắn với toàn bộ JSON, bao gồm mã băm TXT và từng ảnh. Check và save kiểm lại kích thước, thứ tự, mã băm, nguồn, hộp và độ bao so với phép đo độc lập. Script không tự phân biệt nét chữ với tranh và không thể xác thực danh tính người kiểm.

Khi tiếp tục dịch chương cũ đã có trong SQLite, nếu OCR đúng bản đã lưu, còn tệp ngữ cảnh OCR cũ, chưa bắt đầu lượt OCR mới và chưa có JSON vùng, có thể tiếp tục theo bản cũ với cảnh báo `legacy_without_regions`. Không gọi đó là chương đã duyệt tọa độ. Mọi lượt OCR mới đều phải đo và kiểm chéo.
