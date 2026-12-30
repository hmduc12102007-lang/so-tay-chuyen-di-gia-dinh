# Sổ tay chuyến đi gia đình

Trang lịch trình 4 ngày 3 đêm ở Quy Nhơn (09–12/02/2027). Go server dựng trang bằng `html/template`; phần tương tác hiện lưu trong trình duyệt và có thể mang theo trong link chia sẻ.

Gia đình tự thêm quán, món ngon, địa chỉ, người gợi ý, link video review và ảnh; mỗi quán có link Google Maps. Bạn chuyển sang “Duyệt & chỉnh sửa” để chọn ngày và duyệt quán vào lịch. Bảng chi tiêu ghi khoản nào, ai trả và số tiền rồi cộng tổng tự động. Danh sách cần mang cho phép tự thêm món, ghi chú riêng, chỉnh sửa và đánh dấu đã chuẩn bị. Chưa có PostgreSQL: dữ liệu lưu ở trình duyệt và đi theo link khi được chia sẻ.

## Chạy web bằng Go

```powershell
go run .
```

Mở `http://localhost:8080`.

## Xuất bản tĩnh

```powershell
go run . -export dist
```

Thư mục `dist` chứa `index.html` để xuất bản trên Sites. Bản hiện tại chưa dùng PostgreSQL; khi thêm database, có thể thay phần lưu trình duyệt bằng Go API và repository PostgreSQL.
