-- ============================================================================
-- HaluMart PostgreSQL 16+ Initial Schema (29 Tables)
-- ============================================================================

CREATE EXTENSION IF NOT EXISTS pgcrypto;
CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- 1. AUTENTIKASI, PENGGUNA & TOKO
CREATE TABLE users (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name              VARCHAR(120) NOT NULL,
    email             VARCHAR(255) NOT NULL UNIQUE,
    password_hash     TEXT NOT NULL,
    role              VARCHAR(30) NOT NULL DEFAULT 'user'
                      CHECK (role IN ('user', 'super_admin')),
    status            VARCHAR(20) NOT NULL DEFAULT 'active'
                      CHECK (status IN ('active', 'suspended')),
    token_version     INTEGER NOT NULL DEFAULT 1,
    avatar_url        TEXT,
    email_verified_at TIMESTAMPTZ,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE refresh_tokens (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash  VARCHAR(128) NOT NULL UNIQUE,
    user_agent  TEXT,
    ip_address  INET,
    expires_at  TIMESTAMPTZ NOT NULL,
    revoked_at  TIMESTAMPTZ,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE password_resets (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash  VARCHAR(128) NOT NULL UNIQUE,
    expires_at  TIMESTAMPTZ NOT NULL,
    used_at     TIMESTAMPTZ,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE addresses (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id       UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    label         VARCHAR(50) NOT NULL DEFAULT 'Rumah Halu',
    recipient     VARCHAR(120) NOT NULL,
    phone         VARCHAR(30) NOT NULL,
    city          VARCHAR(100) NOT NULL,
    address_text  TEXT NOT NULL,
    is_default    BOOLEAN NOT NULL DEFAULT FALSE,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE stores (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id         UUID NOT NULL UNIQUE REFERENCES users(id) ON DELETE RESTRICT,
    name             VARCHAR(120) NOT NULL,
    slug             VARCHAR(140) NOT NULL UNIQUE,
    city             VARCHAR(100) NOT NULL,
    description      TEXT,
    logo_url         TEXT,
    virtual_revenue  BIGINT NOT NULL DEFAULT 0 CHECK (virtual_revenue >= 0),
    status           VARCHAR(20) NOT NULL DEFAULT 'active'
                     CHECK (status IN ('active', 'suspended')),
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 2. KATALOG, PRODUK, VARIAN & HARGA BERTINGKAT
CREATE TABLE categories (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    parent_id   UUID REFERENCES categories(id) ON DELETE RESTRICT,
    name        VARCHAR(100) NOT NULL,
    slug        VARCHAR(120) NOT NULL UNIQUE,
    sort_order  INTEGER NOT NULL DEFAULT 0,
    is_active   BOOLEAN NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE products (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    store_id      UUID NOT NULL REFERENCES stores(id) ON DELETE RESTRICT,
    category_id   UUID NOT NULL REFERENCES categories(id) ON DELETE RESTRICT,
    title         VARCHAR(200) NOT NULL,
    slug          VARCHAR(220) NOT NULL UNIQUE,
    description   TEXT NOT NULL,
    status        VARCHAR(20) NOT NULL DEFAULT 'draft'
                  CHECK (status IN ('draft', 'active', 'archived', 'suspended')),
    moq           INTEGER NOT NULL DEFAULT 1 CHECK (moq >= 1),
    is_featured   BOOLEAN NOT NULL DEFAULT FALSE,
    rating_avg    NUMERIC(3, 2) NOT NULL DEFAULT 0.00,
    rating_count  INTEGER NOT NULL DEFAULT 0,
    sold_count    INTEGER NOT NULL DEFAULT 0,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE product_variants (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id  UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    sku         VARCHAR(80) NOT NULL UNIQUE,
    name        VARCHAR(120) NOT NULL,
    stock       INTEGER NOT NULL DEFAULT 0 CHECK (stock >= 0),
    image_url   TEXT,
    is_active   BOOLEAN NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE price_tiers (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id  UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    min_qty     INTEGER NOT NULL CHECK (min_qty >= 1),
    max_qty     INTEGER CHECK (max_qty IS NULL OR max_qty >= min_qty),
    price       BIGINT NOT NULL CHECK (price >= 0),
    UNIQUE (product_id, min_qty)
);

CREATE TABLE product_images (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id  UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    url         TEXT NOT NULL,
    sort_order  INTEGER NOT NULL DEFAULT 0
);

-- 3. KERANJANG & WISHLIST
CREATE TABLE carts (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE cart_items (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    cart_id     UUID NOT NULL REFERENCES carts(id) ON DELETE CASCADE,
    variant_id  UUID NOT NULL REFERENCES product_variants(id) ON DELETE CASCADE,
    qty         INTEGER NOT NULL CHECK (qty >= 1),
    selected    BOOLEAN NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (cart_id, variant_id)
);

CREATE TABLE wishlists (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    product_id  UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (user_id, product_id)
);

-- 4. MESIN SALDO HALU (LEDGER APPEND-ONLY)
CREATE TABLE wallets (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID NOT NULL UNIQUE REFERENCES users(id) ON DELETE RESTRICT,
    balance     BIGINT NOT NULL DEFAULT 0 CHECK (balance >= 0),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE wallet_transactions (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    wallet_id        UUID NOT NULL REFERENCES wallets(id) ON DELETE RESTRICT,
    direction        VARCHAR(10) NOT NULL CHECK (direction IN ('credit', 'debit')),
    type             VARCHAR(30) NOT NULL CHECK (
                         type IN (
                             'signup_bonus',
                             'daily_claim',
                             'topup',
                             'voucher_redeem',
                             'purchase',
                             'refund',
                             'admin_adjust'
                         )
                     ),
    amount           BIGINT NOT NULL CHECK (amount > 0),
    balance_after    BIGINT NOT NULL CHECK (balance_after >= 0),
    ref_type         VARCHAR(40),
    ref_id           UUID,
    note             TEXT,
    idempotency_key  VARCHAR(128) UNIQUE,
    created_by       UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE daily_claims (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id       UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    claim_date    DATE NOT NULL,
    amount        BIGINT NOT NULL CHECK (amount > 0),
    wallet_tx_id  UUID NOT NULL REFERENCES wallet_transactions(id) ON DELETE RESTRICT,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (user_id, claim_date)
);

CREATE TABLE topup_requests (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id            UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    amount             BIGINT NOT NULL CHECK (amount > 0),
    status             VARCHAR(20) NOT NULL DEFAULT 'pending'
                       CHECK (status IN ('pending', 'approved', 'rejected')),
    mode               VARCHAR(10) NOT NULL DEFAULT 'auto'
                       CHECK (mode IN ('auto', 'manual')),
    halu_payment_code  VARCHAR(64) NOT NULL UNIQUE,
    channel_label      VARCHAR(60) NOT NULL,
    idempotency_key    VARCHAR(128) NOT NULL UNIQUE,
    reviewed_by        UUID REFERENCES users(id) ON DELETE SET NULL,
    reviewed_at        TIMESTAMPTZ,
    note               TEXT,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 5. VOUCHER
CREATE TABLE vouchers (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code            VARCHAR(50) NOT NULL UNIQUE,
    purpose         VARCHAR(30) NOT NULL
                    CHECK (purpose IN ('wallet_topup', 'checkout_discount')),
    discount_type   VARCHAR(20) NOT NULL
                    CHECK (discount_type IN ('fixed', 'percent')),
    value           BIGINT NOT NULL CHECK (value > 0),
    max_discount    BIGINT CHECK (max_discount IS NULL OR max_discount > 0),
    min_spend       BIGINT NOT NULL DEFAULT 0 CHECK (min_spend >= 0),
    quota           INTEGER NOT NULL CHECK (quota >= 1),
    used            INTEGER NOT NULL DEFAULT 0 CHECK (used >= 0 AND used <= quota),
    per_user_limit  INTEGER NOT NULL DEFAULT 1 CHECK (per_user_limit >= 1),
    starts_at       TIMESTAMPTZ NOT NULL,
    ends_at         TIMESTAMPTZ NOT NULL,
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (ends_at > starts_at),
    CHECK (NOT (purpose = 'wallet_topup' AND discount_type = 'percent')),
    CHECK (NOT (discount_type = 'percent' AND value > 100))
);

-- 6. CHECKOUT MULTI-TOKO, PESANAN & TRACKING SIMULASI
CREATE TABLE checkout_groups (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id          UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    total_amount     BIGINT NOT NULL CHECK (total_amount >= 0),
    wallet_tx_id     UUID NOT NULL REFERENCES wallet_transactions(id) ON DELETE RESTRICT,
    idempotency_key  VARCHAR(128) NOT NULL UNIQUE,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE orders (
    id                        UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_no                  VARCHAR(40) NOT NULL UNIQUE,
    checkout_group_id         UUID NOT NULL REFERENCES checkout_groups(id) ON DELETE RESTRICT,
    user_id                   UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    store_id                  UUID NOT NULL REFERENCES stores(id) ON DELETE RESTRICT,
    voucher_id                UUID REFERENCES vouchers(id) ON DELETE SET NULL,
    status                    VARCHAR(30) NOT NULL DEFAULT 'pending_confirmation'
                              CHECK (
                                  status IN (
                                      'pending_confirmation',
                                      'processing',
                                      'shipped',
                                      'in_transit',
                                      'completed',
                                      'cancelled',
                                      'refunded'
                                  )
                              ),
    subtotal                  BIGINT NOT NULL CHECK (subtotal >= 0),
    discount                  BIGINT NOT NULL DEFAULT 0 CHECK (discount >= 0),
    shipping_cost             BIGINT NOT NULL DEFAULT 0 CHECK (shipping_cost >= 0),
    total                     BIGINT NOT NULL CHECK (total >= 0),
    address_snapshot          JSONB NOT NULL,
    shipping_method_snapshot  JSONB NOT NULL,
    cancelled_reason          TEXT,
    completed_at              TIMESTAMPTZ,
    created_at                TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at                TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE voucher_redemptions (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    voucher_id    UUID NOT NULL REFERENCES vouchers(id) ON DELETE RESTRICT,
    user_id       UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    order_id      UUID REFERENCES orders(id) ON DELETE SET NULL,
    wallet_tx_id  UUID REFERENCES wallet_transactions(id) ON DELETE SET NULL,
    redeemed_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE order_items (
    id                     UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id               UUID NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    product_id             UUID NOT NULL REFERENCES products(id) ON DELETE RESTRICT,
    variant_id             UUID NOT NULL REFERENCES product_variants(id) ON DELETE RESTRICT,
    title_snapshot         VARCHAR(200) NOT NULL,
    variant_name_snapshot  VARCHAR(120) NOT NULL,
    unit_price             BIGINT NOT NULL CHECK (unit_price >= 0),
    qty                    INTEGER NOT NULL CHECK (qty >= 1),
    subtotal               BIGINT NOT NULL CHECK (subtotal >= 0)
);

CREATE TABLE order_tracking (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id     UUID NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    status       VARCHAR(30) NOT NULL,
    message      TEXT NOT NULL,
    occurred_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 7. ULASAN, NOTIFIKASI, KONTEN, AUDIT LOG & IDEMPOTENCY
CREATE TABLE reviews (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_item_id  UUID NOT NULL UNIQUE REFERENCES order_items(id) ON DELETE CASCADE,
    product_id     UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    user_id        UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    rating         SMALLINT NOT NULL CHECK (rating BETWEEN 1 AND 5),
    body           TEXT NOT NULL,
    status         VARCHAR(20) NOT NULL DEFAULT 'published'
                   CHECK (status IN ('published', 'hidden')),
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE notifications (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title       VARCHAR(160) NOT NULL,
    body        TEXT NOT NULL,
    ref_type    VARCHAR(40),
    ref_id      UUID,
    read_at     TIMESTAMPTZ,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE banners (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title       VARCHAR(160) NOT NULL,
    image_url   TEXT NOT NULL,
    link_url    TEXT,
    sort_order  INTEGER NOT NULL DEFAULT 0,
    active      BOOLEAN NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE settings (
    key         VARCHAR(80) PRIMARY KEY,
    value       JSONB NOT NULL,
    updated_by  UUID REFERENCES users(id) ON DELETE SET NULL,
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE audit_logs (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    admin_id     UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    action       VARCHAR(80) NOT NULL,
    entity       VARCHAR(60) NOT NULL,
    entity_id    VARCHAR(80),
    before_data  JSONB,
    after_data   JSONB,
    reason       TEXT,
    ip           INET,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE idempotency_keys (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id          UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    endpoint         VARCHAR(100) NOT NULL,
    idempotency_key  VARCHAR(128) NOT NULL,
    request_hash     VARCHAR(64) NOT NULL,
    response_status  INTEGER NOT NULL,
    response_body    JSONB NOT NULL,
    expires_at       TIMESTAMPTZ NOT NULL,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (user_id, endpoint, idempotency_key)
);

-- 8. INDEKS PERFORMA
CREATE INDEX idx_refresh_tokens_user_id ON refresh_tokens(user_id);
CREATE INDEX idx_addresses_user_id ON addresses(user_id);

CREATE INDEX idx_categories_parent_id ON categories(parent_id);
CREATE INDEX idx_products_catalog_filter ON products(status, category_id, moq, created_at DESC);
CREATE INDEX idx_products_store_status ON products(store_id, status);
CREATE INDEX idx_products_title_trgm ON products USING GIN (title gin_trgm_ops);
CREATE INDEX idx_product_variants_product_id ON product_variants(product_id);
CREATE INDEX idx_price_tiers_product_qty ON price_tiers(product_id, min_qty);

CREATE INDEX idx_wallet_tx_wallet_created ON wallet_transactions(wallet_id, created_at DESC);
CREATE INDEX idx_wallet_tx_ref ON wallet_transactions(ref_type, ref_id);
CREATE INDEX idx_topup_requests_status_created ON topup_requests(status, created_at DESC);
CREATE INDEX idx_topup_requests_user_created ON topup_requests(user_id, created_at DESC);

CREATE INDEX idx_voucher_redemptions_voucher_user ON voucher_redemptions(voucher_id, user_id);

CREATE INDEX idx_orders_user_created ON orders(user_id, created_at DESC);
CREATE INDEX idx_orders_store_status_created ON orders(store_id, status, created_at DESC);
CREATE INDEX idx_orders_worker_status_updated ON orders(status, updated_at)
    WHERE status IN ('processing', 'shipped', 'in_transit');
CREATE INDEX idx_order_items_order_id ON order_items(order_id);
CREATE INDEX idx_order_tracking_order_occurred ON order_tracking(order_id, occurred_at ASC);

CREATE INDEX idx_reviews_product_status ON reviews(product_id, status, created_at DESC);
CREATE INDEX idx_notifications_user_unread ON notifications(user_id, created_at DESC)
    WHERE read_at IS NULL;
CREATE INDEX idx_audit_logs_entity_created ON audit_logs(entity, created_at DESC);
CREATE INDEX idx_idempotency_expires_at ON idempotency_keys(expires_at);

