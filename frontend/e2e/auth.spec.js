import { test, expect } from '@playwright/test';

test.describe('Authentication Flows', () => {
  test.beforeEach(async ({ page }) => {
    // Mock the basic API endpoints loaded by home/navbar
    await page.route('**/api/v1/categories', async route => {
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({
          data: [
            { id: 1, name: 'Điện thoại' },
            { id: 2, name: 'Máy tính' }
          ]
        })
      });
    });

    await page.route('**/api/v1/products*', async route => {
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({
          data: [
            { id: 1, name: 'iPhone 15', price: 20000000, image_url: '', category_id: 1 }
          ],
          total: 1
        })
      });
    });

    await page.route('**/api/v1/auth/me', async route => {
      // Return 401 by default unless token is passed
      const headers = route.request().headers();
      if (headers['authorization']) {
        await route.fulfill({
          status: 200,
          contentType: 'application/json',
          body: JSON.stringify({
            data: { id: 1, name: 'Test User', email: 'test@example.com', role: 'user' }
          })
        });
      } else {
        await route.fulfill({
          status: 401,
          contentType: 'application/json',
          body: JSON.stringify({ message: 'Unauthorized' })
        });
      }
    });
  });

  test('should display mismatch error when passwords do not match during registration', async ({ page }) => {
    await page.goto('/register');

    // Fill in registration form with mismatched passwords
    await page.fill('input[type="text"]', 'Test Name');
    await page.locator('input[type="email"]').fill('mismatch@example.com');
    // First password input
    await page.locator('input[type="password"]').first().fill('password123');
    // Second password input (Xác nhận mật khẩu)
    await page.locator('input[type="password"]').nth(1).fill('password456');

    // Submit form
    await page.click('button[type="submit"]');

    // Verify error banner is visible with matching text
    const errorBanner = page.locator('text=Mật khẩu xác nhận không khớp.');
    await expect(errorBanner).toBeVisible();
  });

  test('should successfully register and redirect when passwords match', async ({ page }) => {
    // Mock the register endpoint
    await page.route('**/api/v1/auth/register', async route => {
      await route.fulfill({
        status: 201,
        contentType: 'application/json',
        body: JSON.stringify({
          data: {
            token: 'mock-token-xyz',
            user: { id: 1, name: 'Test User', email: 'test@example.com', role: 'user' }
          }
        })
      });
    });

    await page.goto('/register');

    await page.fill('input[type="text"]', 'Test User');
    await page.locator('input[type="email"]').fill('test@example.com');
    await page.locator('input[type="password"]').first().fill('securepassword123');
    await page.locator('input[type="password"]').nth(1).fill('securepassword123');

    // Submit
    await page.click('button[type="submit"]');

    // Check we redirect to home page
    await expect(page).toHaveURL('/');
  });

  test('should display error message on login failure', async ({ page }) => {
    // Mock failed login
    await page.route('**/api/v1/auth/login', async route => {
      await route.fulfill({
        status: 401,
        contentType: 'application/json',
        body: JSON.stringify({
          message: 'Email hoặc mật khẩu không chính xác.'
        })
      });
    });

    await page.goto('/login');

    await page.locator('input[type="email"]').fill('wrong@example.com');
    await page.locator('input[type="password"]').fill('wrongpass');
    await page.click('button[type="submit"]');

    // Assert error message shown
    const errorBanner = page.locator('text=Email hoặc mật khẩu không chính xác.');
    await expect(errorBanner).toBeVisible();
  });

  test('should successfully login and then logout', async ({ page }) => {
    // Mock successful login
    await page.route('**/api/v1/auth/login', async route => {
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({
          data: {
            token: 'valid-token-123',
            user: { id: 1, name: 'Test User', email: 'test@example.com', role: 'user' }
          }
        })
      });
    });

    await page.goto('/login');

    await page.locator('input[type="email"]').fill('test@example.com');
    await page.locator('input[type="password"]').fill('password123');
    await page.click('button[type="submit"]');

    // Verify redirected to home
    await expect(page).toHaveURL('/');

    // Check header contains user profile link or name
    const profileBtn = page.locator('a[href="/profile"]');
    await expect(profileBtn).toBeVisible();

    // Perform logout
    const logoutBtn = page.locator('button:has-text("Đăng xuất")');
    if (await logoutBtn.count() > 0) {
      await logoutBtn.click();
      await expect(profileBtn).not.toBeVisible();
    }
  });

  test('should complete forgot password OTP flow successfully', async ({ page }) => {
    // Mock Forgot Password API
    await page.route('**/api/v1/auth/forgot-password', async route => {
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({ message: 'Password reset OTP sent to email' })
      });
    });

    // Mock Verify OTP API
    await page.route('**/api/v1/auth/verify-otp', async route => {
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({ message: 'OTP verified successfully' })
      });
    });

    // Mock Reset Password API
    await page.route('**/api/v1/auth/reset-password', async route => {
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({ message: 'Password reset successfully' })
      });
    });

    await page.goto('/forgot-password');

    // Step 1: Send OTP
    await page.locator('input[type="email"]').fill('test@example.com');
    await page.click('button[type="submit"]');

    // Wait for text or next step transition
    await expect(page.locator('text=Xác minh OTP')).toBeVisible();

    // Step 2: Fill OTP and Verify
    await page.locator('input[type="text"]').fill('123456');
    await page.click('button[type="submit"]');

    // Wait for password step
    await expect(page.locator('label:has-text("Mật khẩu mới")')).toBeVisible();

    // Step 3: Enter new password and reset
    await page.locator('input[type="password"]').first().fill('newpassword123');
    await page.click('button[type="submit"]');

    // Wait for the success page (done state)
    await expect(page.locator('text=Mật khẩu đã được cập nhật').first()).toBeVisible();

    // Click the login link
    await page.locator('a[href="/login"]:has-text("đăng nhập")').first().click();

    // Verify redirected back to login page
    await expect(page).toHaveURL('/login');
  });
});
