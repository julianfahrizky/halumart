CREATE TABLE IF NOT EXISTS seller_chat_rooms (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    store_a_id UUID NOT NULL REFERENCES stores(id) ON DELETE CASCADE,
    store_b_id UUID NOT NULL REFERENCES stores(id) ON DELETE CASCADE,
    last_message_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_seller_chat_store_order CHECK (store_a_id < store_b_id),
    CONSTRAINT uq_seller_chat_stores UNIQUE (store_a_id, store_b_id)
);

CREATE INDEX IF NOT EXISTS idx_seller_chat_rooms_store_a ON seller_chat_rooms(store_a_id, last_message_at DESC);
CREATE INDEX IF NOT EXISTS idx_seller_chat_rooms_store_b ON seller_chat_rooms(store_b_id, last_message_at DESC);

CREATE TABLE IF NOT EXISTS seller_chat_messages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    room_id UUID NOT NULL REFERENCES seller_chat_rooms(id) ON DELETE CASCADE,
    sender_store_id UUID NOT NULL REFERENCES stores(id) ON DELETE CASCADE,
    product_id UUID NULL REFERENCES products(id) ON DELETE SET NULL,
    content TEXT NOT NULL,
    read_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_seller_chat_messages_room ON seller_chat_messages(room_id, created_at ASC);
CREATE INDEX IF NOT EXISTS idx_seller_chat_messages_unread ON seller_chat_messages(room_id, sender_store_id) WHERE read_at IS NULL;
