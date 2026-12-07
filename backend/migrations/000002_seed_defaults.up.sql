-- Seed default settings
INSERT INTO settings (key, value) VALUES
('site_name', '"HaluMart"'),
('disclaimer_text', '"Situs simulasi/parodi — tidak ada transaksi nyata, Saldo Halu tidak bernilai uang asli."'),
('maintenance_mode', 'false'),
('email_verification_required', 'false'),
('topup_mode', '"auto"'),
('signup_bonus_amount', '1000000'),
('daily_claim_amount', '50000'),
('max_wallet_balance', '100000000'),
('daily_topup_limit', '20000000'),
('shipping_methods', '[
  {"code": "merpati_turbo", "name": "Kurir Merpati Turbo", "eta": "1-2 Hari Halu", "cost": 15000},
  {"code": "roket_kardus", "name": "Ekspedisi Roket Kardus", "eta": "30 Menit (Jika Tidak Nyasar)", "cost": 35000},
  {"code": "jalan_kaki_santai", "name": "Kurir Jalan Santai", "eta": "3-7 Hari Halu", "cost": 5000}
]'::jsonb)
ON CONFLICT (key) DO NOTHING;

-- Seed demo admin & seller user (password demo untuk keduanya: password)
-- Hash bcrypt standar untuk "password"
INSERT INTO users (id, name, email, password_hash, role, status) VALUES
('11111111-1111-1111-1111-111111111111', 'Super Admin Halu', 'admin@halumart.local', '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', 'super_admin', 'active'),
('22222222-2222-2222-2222-222222222222', 'Juragan Grosir Mimpi', 'juragan@halumart.local', '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', 'user', 'active')
ON CONFLICT (email) DO NOTHING;

-- Wallets untuk user seed
INSERT INTO wallets (id, user_id, balance) VALUES
('aaaa1111-1111-1111-1111-111111111111', '11111111-1111-1111-1111-111111111111', 50000000),
('aaaa2222-2222-2222-2222-222222222222', '22222222-2222-2222-2222-222222222222', 1000000)
ON CONFLICT (user_id) DO NOTHING;

INSERT INTO wallet_transactions (wallet_id, direction, type, amount, balance_after, note, idempotency_key) VALUES
('aaaa1111-1111-1111-1111-111111111111', 'credit', 'signup_bonus', 50000000, 50000000, 'Saldo modal awal Super Admin Halu', 'seed-admin-wallet'),
('aaaa2222-2222-2222-2222-222222222222', 'credit', 'signup_bonus', 1000000, 1000000, 'Bonus pendaftaran Saldo Halu', 'seed-seller-wallet')
ON CONFLICT (idempotency_key) DO NOTHING;

-- Toko demo
INSERT INTO stores (id, owner_id, name, slug, city, description, status) VALUES
('33333333-3333-3333-3333-333333333333', '22222222-2222-2222-2222-222222222222', 'PT Angin Segar Sejahtera', 'pt-angin-segar-sejahtera', 'Wakanda Timur', 'Distributor grosir barang-barang tidak masuk akal dengan kualitas imajinasi tinggi.', 'active')
ON CONFLICT (slug) DO NOTHING;

-- Kategori bertingkat
INSERT INTO categories (id, parent_id, name, slug, sort_order) VALUES
('44441111-1111-1111-1111-111111111111', NULL, 'Elektronik Gaib', 'elektronik-gaib', 1),
('44442222-2222-2222-2222-222222222222', NULL, 'Alat Produktivitas Halu', 'alat-produktivitas-halu', 2),
('44443333-3333-3333-3333-333333333333', NULL, 'Fashion Sultan', 'fashion-sultan', 3),
('44444444-4444-4444-4444-444444444444', '44441111-1111-1111-1111-111111111111', 'Gadget Tenaga Doa', 'gadget-tenaga-doa', 1)
ON CONFLICT (slug) DO NOTHING;

-- Produk katalog parodi
INSERT INTO products (id, store_id, category_id, title, slug, description, status, moq, is_featured, rating_avg, rating_count, sold_count) VALUES
(
    '55551111-1111-1111-1111-111111111111',
    '33333333-3333-3333-3333-333333333333',
    '44444444-4444-4444-4444-444444444444',
    'Powerbank Tenaga Harapan 999.999 mAh (Edisi Grosir)',
    'powerbank-tenaga-harapan-999999-mah',
    'Tidak perlu dicolok ke PLN. Cukup didekatkan dengan niat baik dan optimisme pagi hari. Cocok untuk reseller kebutuhan motivasi.',
    'active',
    5,
    TRUE,
    4.90,
    128,
    1540
),
(
    '55552222-2222-2222-2222-222222222222',
    '33333333-3333-3333-3333-333333333333',
    '44442222-2222-2222-2222-222222222222',
    'Keyboard Mekanik Anti-Typo Saat Deadline',
    'keyboard-mekanik-anti-typo-saat-deadline',
    'Dilengkapi switch khusus yang otomatis menahan jari Anda sebelum mengirim chat salah ke atasan atau klien.',
    'active',
    1,
    TRUE,
    4.85,
    64,
    420
),
(
    '55553333-3333-3333-3333-333333333333',
    '33333333-3333-3333-3333-333333333333',
    '44443333-3333-3333-3333-333333333333',
    'Jas Rapat Zoom Bagian Atas Saja (Bawah Koloran)',
    'jas-rapat-zoom-bagian-atas-saja',
    'Efisiensi maksimal untuk pekerja remote. Jahitan rapi di kamera 720p, super adem karena tidak ada celananya.',
    'active',
    10,
    FALSE,
    4.70,
    31,
    890
)
ON CONFLICT (slug) DO NOTHING;

-- Varian produk
INSERT INTO product_variants (id, product_id, sku, name, stock) VALUES
('66661111-1111-1111-1111-111111111111', '55551111-1111-1111-1111-111111111111', 'PB-HRP-01', 'Putih Optimis', 500),
('66661112-1111-1111-1111-111111111111', '55551111-1111-1111-1111-111111111111', 'PB-HRP-02', 'Hitam Pasrah', 350),
('66662221-2222-2222-2222-222222222222', '55552222-2222-2222-2222-222222222222', 'KB-TYP-01', 'Switch Senyap Subuh', 120),
('66663331-3333-3333-3333-333333333333', '55553333-3333-3333-3333-333333333333', 'JAS-ZM-01', 'Navy Eksekutif (L)', 2000)
ON CONFLICT (sku) DO NOTHING;

-- Harga bertingkat (B2B wholesale tiers)
INSERT INTO price_tiers (product_id, min_qty, max_qty, price) VALUES
('55551111-1111-1111-1111-111111111111', 5, 19, 120000),
('55551111-1111-1111-1111-111111111111', 20, 99, 95000),
('55551111-1111-1111-1111-111111111111', 100, NULL, 75000),
('55552222-2222-2222-2222-222222222222', 1, 9, 450000),
('55552222-2222-2222-2222-222222222222', 10, NULL, 380000),
('55553333-3333-3333-3333-333333333333', 10, 49, 85000),
('55553333-3333-3333-3333-333333333333', 50, NULL, 60000)
ON CONFLICT (product_id, min_qty) DO NOTHING;

-- Voucher demo (1 voucher saldo + 1 voucher diskon)
INSERT INTO vouchers (code, purpose, discount_type, value, max_discount, min_spend, quota, per_user_limit, starts_at, ends_at) VALUES
('HALUGAJIAN', 'wallet_topup', 'fixed', 250000, NULL, 0, 1000, 1, NOW() - INTERVAL '1 day', NOW() + INTERVAL '365 days'),
('DISKONHALU20', 'checkout_discount', 'percent', 20, 100000, 100000, 500, 3, NOW() - INTERVAL '1 day', NOW() + INTERVAL '365 days')
ON CONFLICT (code) DO NOTHING;

-- Banner beranda
INSERT INTO banners (title, image_url, link_url, sort_order, active) VALUES
('Cuci Gudang Imajinasi — Belanja Grosir Pakai Saldo Halu!', 'https://placehold.co/1200x360/f97316/ffffff?text=HaluMart+Grosir+Simulasi', '/products', 1, TRUE),
('Klaim Saldo Harian Rp Halu 50.000 Setiap Hari!', 'https://placehold.co/1200x360/1e293b/f8fafc?text=Top+Up+Halu+Instan', '/wallet', 2, TRUE);
