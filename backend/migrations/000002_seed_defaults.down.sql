DELETE FROM banners;
DELETE FROM vouchers WHERE code IN ('HALUGAJIAN', 'DISKONHALU20');
DELETE FROM price_tiers;
DELETE FROM product_variants;
DELETE FROM products;
DELETE FROM categories;
DELETE FROM stores;
DELETE FROM wallet_transactions WHERE idempotency_key IN ('seed-admin-wallet', 'seed-seller-wallet');
DELETE FROM wallets WHERE user_id IN ('11111111-1111-1111-1111-111111111111', '22222222-2222-2222-2222-222222222222');
DELETE FROM users WHERE email IN ('admin@halumart.local', 'juragan@halumart.local');
DELETE FROM settings;

