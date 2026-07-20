package email

import "fmt"

func welcomeEmailBody(name string) string {
	return fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
  <meta charset="UTF-8">
  <style>
    body { font-family: Arial, sans-serif; background-color: #f4f4f4; margin: 0; padding: 0; }
    .container { max-width: 600px; margin: 40px auto; background: #ffffff; border-radius: 8px; overflow: hidden; }
    .header { background-color: #4F46E5; padding: 32px; text-align: center; }
    .header h1 { color: #ffffff; margin: 0; font-size: 28px; }
    .body { padding: 32px; color: #374151; }
    .body h2 { color: #111827; }
    .button { display: inline-block; margin-top: 24px; padding: 12px 28px;
              background-color: #4F46E5; color: #ffffff; text-decoration: none;
              border-radius: 6px; font-weight: bold; }
    .footer { padding: 16px 32px; background-color: #F9FAFB; text-align: center;
              color: #9CA3AF; font-size: 13px; }
  </style>
</head>
<body>
  <div class="container">
    <div class="header">
      <h1>🛍️ GoShop</h1>
    </div>
    <div class="body">
      <h2>Xin chào %s! 👋</h2>
      <p>Chào mừng bạn đến với <strong>GoShop</strong> — nơi mua sắm tiện lợi và nhanh chóng.</p>
      <p>Tài khoản của bạn đã được tạo thành công. Bạn có thể bắt đầu mua sắm ngay bây giờ!</p>
      <a href="https://goshop.example.com" class="button">Bắt đầu mua sắm</a>
      <p style="margin-top: 32px;">Nếu bạn có bất kỳ câu hỏi nào, hãy liên hệ với chúng tôi qua email support@goshop.com</p>
    </div>
    <div class="footer">
      © 2024 GoShop. All rights reserved.
    </div>
  </div>
</body>
</html>
`, name)
}

func passwordResetEmailBody(otp string) string {
	return fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
  <meta charset="UTF-8">
  <style>
    body { font-family: Arial, sans-serif; background-color: #f4f4f4; margin: 0; padding: 0; }
    .container { max-width: 600px; margin: 40px auto; background: #ffffff; border-radius: 8px; overflow: hidden; }
    .header { background-color: #DC2626; padding: 32px; text-align: center; }
    .header h1 { color: #ffffff; margin: 0; font-size: 28px; }
    .body { padding: 32px; color: #374151; }
    .body h2 { color: #111827; }
    .otp { display: inline-block; margin-top: 16px; padding: 14px 24px; background: #FEE2E2; color: #991B1B; font-size: 28px; font-weight: bold; letter-spacing: 4px; border-radius: 8px; }
    .footer { padding: 16px 32px; background-color: #F9FAFB; text-align: center; color: #9CA3AF; font-size: 13px; }
  </style>
</head>
<body>
  <div class="container">
    <div class="header">
      <h1>🔐 GoShop</h1>
    </div>
    <div class="body">
      <h2>Đổi mật khẩu</h2>
      <p>Mã OTP của bạn là:</p>
      <div class="otp">%s</div>
      <p style="margin-top: 24px;">Mã này có hiệu lực trong 15 phút. Nếu bạn không yêu cầu đổi mật khẩu, vui lòng bỏ qua email này.</p>
    </div>
    <div class="footer">
      © 2024 GoShop. All rights reserved.
    </div>
  </div>
</body>
</html>
`, otp)
}
