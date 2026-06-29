# 🛒 GoShop — E-commerce REST API

Backend e-commerce viết bằng **Go + Gin + GORM + PostgreSQL**.

---

## 🚀 Chạy dự án

### Cách 1: Docker (khuyến nghị)
```bash
docker-compose up -d
```
API chạy tại `http://localhost:8080/api/v1`

### Cách 2: Chạy thủ công
```bash
# 1. Cài PostgreSQL và tạo database goshop
# 2. Copy .env
cp .env.example .env

# 3. Tải dependencies
go mod tidy

# 4. Chạy
go run main.go
```

---

## 🗂️ Cấu trúc project

```
backend/
├── main.go
├── config/
│   └── database.go      # connect, migrate, seed
├── models/
│   └── models.go        # User, Product, Category, Cart, Order
├── handlers/
│   ├── auth.go
│   ├── category.go
│   ├── product.go
│   ├── cart.go
│   ├── order.go
│   └── user.go
├── middleware/
│   └── auth.go          # JWT + Admin guard
├── routes/
│   └── routes.go
└── utils/
    ├── jwt.go
    └── response.go
```

---

## 🔑 Tài khoản mặc định (seed)

| Email | Password | Role |
|---|---|---|
| admin@goshop.com | admin123 | admin |

---

## 📮 API Reference — Test bằng Postman

Base URL: `http://localhost:8080/api/v1`

Header cần có (sau khi login):
```
Authorization: Bearer <token>
```

---

### 🔐 Auth

#### Register
```
POST /auth/register
Content-Type: application/json

{
  "name": "Nguyen Van A",
  "email": "user@example.com",
  "password": "123456",
  "phone": "0901234567",
  "address": "123 Hai Ba Trung, Ha Noi"
}
```

#### Login
```
POST /auth/login
Content-Type: application/json

{
  "email": "admin@goshop.com",
  "password": "admin123"
}
```
→ Copy `token` từ response để dùng cho các request cần auth.

#### Xem profile
```
GET /auth/me
Authorization: Bearer <token>
```

#### Cập nhật profile
```
PUT /auth/me
Authorization: Bearer <token>
Content-Type: application/json

{
  "name": "Nguyen Van B",
  "phone": "0909999999",
  "address": "456 Cau Giay, Ha Noi"
}
```

---

### 📦 Products

#### Danh sách sản phẩm (có filter)
```
GET /products
GET /products?search=iphone
GET /products?category_id=1
GET /products?min_price=100000&max_price=10000000
GET /products?page=1&limit=5
```

#### Chi tiết sản phẩm
```
GET /products/1
```

#### Tạo sản phẩm (Admin)
```
POST /admin/products
Authorization: Bearer <admin_token>
Content-Type: application/json

{
  "name": "Samsung Galaxy S24",
  "description": "Flagship 2024",
  "price": 22990000,
  "stock": 30,
  "image_url": "https://example.com/s24.jpg",
  "category_id": 1
}
```

#### Cập nhật sản phẩm (Admin)
```
PUT /admin/products/1
Authorization: Bearer <admin_token>
Content-Type: application/json

{
  "price": 21990000,
  "stock": 25
}
```

#### Xoá sản phẩm (Admin)
```
DELETE /admin/products/1
Authorization: Bearer <admin_token>
```

---

### 🗂️ Categories

#### Danh sách danh mục
```
GET /categories
```

#### Chi tiết + sản phẩm trong danh mục
```
GET /categories/1
```

#### Tạo danh mục (Admin)
```
POST /admin/categories
Authorization: Bearer <admin_token>
Content-Type: application/json

{
  "name": "Đồ gia dụng",
  "description": "Thiết bị nhà bếp, đồ dùng trong nhà"
}
```

---

### 🛒 Cart

#### Xem giỏ hàng
```
GET /cart
Authorization: Bearer <token>
```

#### Thêm sản phẩm vào giỏ
```
POST /cart/items
Authorization: Bearer <token>
Content-Type: application/json

{
  "product_id": 1,
  "quantity": 2
}
```

#### Cập nhật số lượng
```
PATCH /cart/items/1
Authorization: Bearer <token>
Content-Type: application/json

{
  "quantity": 3
}
```

#### Xoá 1 sản phẩm khỏi giỏ
```
DELETE /cart/items/1
Authorization: Bearer <token>
```

#### Xoá toàn bộ giỏ hàng
```
DELETE /cart
Authorization: Bearer <token>
```

---

### 📋 Orders

#### Đặt hàng (từ giỏ hàng hiện tại)
```
POST /orders
Authorization: Bearer <token>
Content-Type: application/json

{
  "shipping_address": "123 Hai Ba Trung, Ha Noi",
  "note": "Giao giờ hành chính"
}
```
→ Tự động: trừ tồn kho, xoá giỏ hàng, tạo đơn với snapshot giá.

#### Lịch sử đơn hàng của tôi
```
GET /orders
Authorization: Bearer <token>
```

#### Chi tiết đơn hàng
```
GET /orders/1
Authorization: Bearer <token>
```

#### Huỷ đơn (chỉ khi status = pending)
```
PATCH /orders/1/cancel
Authorization: Bearer <token>
```

#### [Admin] Tất cả đơn hàng
```
GET /admin/orders
GET /admin/orders?status=pending
Authorization: Bearer <admin_token>
```

#### [Admin] Cập nhật trạng thái đơn
```
PATCH /admin/orders/1/status
Authorization: Bearer <admin_token>
Content-Type: application/json

{
  "status": "processing"
}
```
Các status hợp lệ: `pending` → `processing` → `shipping` → `delivered` / `cancelled`

---

### 👥 Users (Admin only)

#### Danh sách users
```
GET /admin/users
Authorization: Bearer <admin_token>
```

#### Chi tiết user
```
GET /admin/users/1
Authorization: Bearer <admin_token>
```

#### Đổi role user
```
PATCH /admin/users/2/role
Authorization: Bearer <admin_token>
Content-Type: application/json

{
  "role": "admin"
}
```

---

## 📊 Response Format

Tất cả response đều theo format:

```json
// Thành công
{
  "success": true,
  "message": "...",
  "data": { ... }
}

// Lỗi
{
  "success": false,
  "error": "..."
}
```

---

## 🧠 Các điểm kỹ thuật nổi bật

| Feature | Cách xử lý |
|---|---|
| Tránh oversell | DB transaction + `FOR UPDATE` lock |
| Snapshot giá | Lưu `unit_price` vào `order_items` tại thời điểm mua |
| Hoàn tồn kho | Tự động cộng lại stock khi user huỷ đơn |
| Phân quyền | JWT claims + `AdminRequired` middleware |
| Soft delete | `gorm.DeletedAt` — data không bị xoá thật |
