import { test, expect } from '@playwright/test';

test.describe('Shopping & Checkout Flow', () => {
  let cartItems = [];
  let cartTotal = 0;

  test.beforeEach(async ({ page }) => {
    // Reset cart state for each test
    cartItems = [];
    cartTotal = 0;

    // Mock user is already logged in
    await page.route('**/api/v1/auth/me', async route => {
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({
          data: { id: 1, name: 'Test User', email: 'test@example.com', role: 'user' }
        })
      });
    });

    // Mock categories
    await page.route('**/api/v1/categories', async route => {
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({
          data: [
            { id: 1, name: 'Điện thoại' }
          ]
        })
      });
    });

    // Mock products
    await page.route('**/api/v1/products', async route => {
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

    // Mock single product detail
    await page.route('**/api/v1/products/1', async route => {
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({
          data: { id: 1, name: 'iPhone 15', price: 20000000, image_url: '', description: 'Sản phẩm cao cấp', category_id: 1 }
        })
      });
    });

    // Mock cart GET and DELETE
    await page.route('**/api/v1/cart', async route => {
      if (route.request().method() === 'DELETE') {
        cartItems = [];
        cartTotal = 0;
        await route.fulfill({
          status: 200,
          contentType: 'application/json',
          body: JSON.stringify({
            data: { message: 'Cart cleared' }
          })
        });
      } else {
        await route.fulfill({
          status: 200,
          contentType: 'application/json',
          body: JSON.stringify({
            data: {
              items: cartItems,
              total: cartTotal
            }
          })
        });
      }
    });

    // Mock adding item to cart
    await page.route('**/api/v1/cart/items', async route => {
      if (route.request().method() === 'POST') {
        const payload = JSON.parse(route.request().postData() || '{}');
        cartItems.push({
          id: 100,
          product_id: payload.product_id,
          quantity: payload.quantity || 1,
          product: { id: 1, name: 'iPhone 15', price: 20000000, image_url: '' }
        });
        cartTotal += 20000000 * (payload.quantity || 1);

        await route.fulfill({
          status: 200,
          contentType: 'application/json',
          body: JSON.stringify({
            data: { message: 'Item added to cart' }
          })
        });
      }
    });

    // Mock order submission
    await page.route('**/api/v1/orders', async route => {
      await route.fulfill({
        status: 201,
        contentType: 'application/json',
        body: JSON.stringify({
          data: { id: 999, status: 'pending', total: cartTotal }
        })
      });
    });

    // Mock payment URL generation
    await page.route('**/api/v1/payment/vnpay-url', async route => {
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({
          data: { payment_url: 'http://localhost:5173/orders/999' }
        })
      });
    });
  });

  test('should add a product to cart and checkout successfully', async ({ page }) => {
    // 1. Visit Home to set context, initialize localStorage, and reload
    await page.goto('/');
    await page.evaluate(() => {
      localStorage.setItem('goshop_token', 'valid-token-123');
      localStorage.setItem('goshop_user', JSON.stringify({ id: 1, name: 'Test User', email: 'test@example.com', role: 'user' }));
    });
    await page.goto('/');
    await expect(page.locator('text=iPhone 15')).toBeVisible();

    // 2. Click on the product to navigate to details
    await page.click('text=iPhone 15');
    await expect(page).toHaveURL(/\/products\/1/);

    // Verify product page contains price and description
    await expect(page.locator('text=20.000.000').first()).toBeVisible();
    await expect(page.locator('text=Sản phẩm cao cấp')).toBeVisible();

    // 3. Add to cart
    await page.click('button:has-text("Thêm vào giỏ")');

    // Verify that the cart badge count in Navbar updates (contains "1")
    const cartLink = page.locator('a[href="/cart"]');
    await expect(cartLink).toContainText('1');

    // 4. Navigate to Cart
    await cartLink.click();
    await expect(page).toHaveURL('/cart');

    // Verify the item is listed in the cart page
    await expect(page.locator('text=iPhone 15')).toBeVisible();
    await expect(page.locator('text=20.000.000').first()).toBeVisible();

    // 5. Proceed to Checkout
    await page.click('button:has-text("Tiến hành đặt hàng")');
    await expect(page).toHaveURL('/checkout');

    // Fill in checkout details
    await page.fill('textarea[placeholder*="đường"]', '123 Main St, Hanoi');
    await page.fill('textarea[placeholder*="hành chính"]', 'Giao buồi sáng');

    // Submit Order
    await page.click('button:has-text("Đặt hàng")');

    // After placing the order, checkout page redirects to /orders/999
    await expect(page).toHaveURL(/\/orders\/999/);
  });
});
