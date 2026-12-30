# Sổ tay chuyến đi gia đình

Web Go cho chuyến Quy Nhơn 4 ngày 3 đêm (09–12/02/2027). Khi mở trang, Go API tải trạng thái chuyến đi từ PostgreSQL. Mọi thay đổi được tự lưu vào PostgreSQL; các thiết bị cùng mở app sẽ đọc cùng dữ liệu và tự nhận cập nhật mới.

## Chạy local với pgAdmin và PostgreSQL

1. Trong pgAdmin, tạo database tên `family_trip` trên PostgreSQL local.
2. Sao chép `.env.example` thành `.env` rồi điền đúng user và mật khẩu PostgreSQL trong `DATABASE_URL`.
3. Chạy:

   ```powershell
   go run .
   ```

4. Mở `http://localhost:8080`.

Go tự tạo bảng `family_trip_state` và bản ghi chuyến đi khi khởi động lần đầu. Không cần chạy SQL thủ công. Tệp `.env` không được đưa vào Git.

## Đưa lên server

Chạy cùng ứng dụng Go và cấu hình biến môi trường `DATABASE_URL` trỏ tới PostgreSQL online. Mọi người dùng chung URL của server; dữ liệu được tải từ database khi mở trang, không cần gửi link mới sau mỗi thay đổi.

## Xuất trang tĩnh

`go run . -export dist` chỉ xuất HTML tĩnh để xem trước. Bản tĩnh không có API PostgreSQL; cần chạy Go server để tải và lưu dữ liệu chung.
