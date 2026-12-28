-- The design's eight collections (docs/architecture/erd.md section 3). Every table carries
-- id, position, source, created_at, updated_at; constraint names are read by the
-- collections handler to name the field that was refused, so they are not abbreviated.

CREATE TABLE banks (
    id         text PRIMARY KEY DEFAULT gen_random_uuid()::text,
    position   integer NOT NULL,
    source     text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    name       text NOT NULL,
    bin        text NOT NULL,
    CONSTRAINT ck_banks_position_nonneg CHECK (position >= 0),
    CONSTRAINT ck_banks_name_length CHECK (char_length(name) BETWEEN 1 AND 60),
    CONSTRAINT ck_banks_bin_format CHECK (bin ~ '^[0-9]{1,8}$'),
    CONSTRAINT uq_banks_bin UNIQUE (bin)
);
CREATE INDEX idx_banks_updated_at_id ON banks (updated_at DESC, id);
CREATE INDEX idx_banks_position_id ON banks (position, id);

CREATE TABLE members (
    id               text PRIMARY KEY DEFAULT gen_random_uuid()::text,
    position         integer NOT NULL,
    source           text,
    created_at       timestamptz NOT NULL DEFAULT now(),
    updated_at       timestamptz NOT NULL DEFAULT now(),
    name             text NOT NULL,
    email            text NOT NULL,
    password_hash    text,
    role             text NOT NULL DEFAULT 'organizer',
    avatar           text,
    reminder_channel text NOT NULL DEFAULT 'email',
    bank_bin         text,
    account_no       text,
    account_name     text,
    joined           text NOT NULL DEFAULT to_char(now() AT TIME ZONE 'Asia/Ho_Chi_Minh', 'YYYY-MM-DD'),
    CONSTRAINT ck_members_position_nonneg CHECK (position >= 0),
    CONSTRAINT fk_members_bank_bin FOREIGN KEY (bank_bin) REFERENCES banks (id) ON DELETE SET NULL,
    CONSTRAINT ck_members_role CHECK (role IN ('organizer', 'admin')),
    CONSTRAINT ck_members_reminder_channel CHECK (reminder_channel IN ('email', 'zalo')),
    CONSTRAINT ck_members_name_length CHECK (char_length(name) BETWEEN 1 AND 80),
    CONSTRAINT ck_members_email_length CHECK (char_length(email) BETWEEN 1 AND 120),
    CONSTRAINT ck_members_account_no_format CHECK (account_no IS NULL OR account_no ~ '^[0-9]{1,24}$'),
    CONSTRAINT ck_members_account_name_length CHECK (account_name IS NULL OR char_length(account_name) <= 80),
    CONSTRAINT ck_members_joined_format CHECK (joined ~ '^\d{4}-\d{2}-\d{2}$')
);
CREATE UNIQUE INDEX uq_members_email ON members (lower(email));
CREATE INDEX idx_members_bank_bin ON members (bank_bin);
CREATE INDEX idx_members_role ON members (role) WHERE role = 'admin';
CREATE INDEX idx_members_updated_at_id ON members (updated_at DESC, id);
CREATE INDEX idx_members_position_id ON members (position, id);

CREATE TABLE venues (
    id         text PRIMARY KEY DEFAULT gen_random_uuid()::text,
    position   integer NOT NULL,
    source     text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    name       text NOT NULL,
    area       text NOT NULL DEFAULT '',
    kind       text NOT NULL DEFAULT 'coffee',
    notes      text NOT NULL DEFAULT '',
    created_by text,
    CONSTRAINT ck_venues_position_nonneg CHECK (position >= 0),
    CONSTRAINT fk_venues_created_by FOREIGN KEY (created_by) REFERENCES members (id) ON DELETE SET NULL,
    CONSTRAINT ck_venues_kind CHECK (kind IN ('coffee', 'tea')),
    CONSTRAINT ck_venues_name_length CHECK (char_length(name) BETWEEN 1 AND 80),
    CONSTRAINT ck_venues_area_length CHECK (char_length(area) <= 60),
    CONSTRAINT ck_venues_notes_length CHECK (char_length(notes) <= 300)
);
CREATE INDEX idx_venues_created_by ON venues (created_by) WHERE created_by IS NOT NULL;
CREATE INDEX idx_venues_updated_at_id ON venues (updated_at DESC, id);
CREATE INDEX idx_venues_position_id ON venues (position, id);

CREATE TABLE menu_items (
    id         text PRIMARY KEY DEFAULT gen_random_uuid()::text,
    position   integer NOT NULL,
    source     text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    venue      text NOT NULL,
    name       text NOT NULL,
    kind       text NOT NULL DEFAULT 'other',
    price_m    bigint NOT NULL,
    price_l    bigint,
    CONSTRAINT ck_menu_items_position_nonneg CHECK (position >= 0),
    CONSTRAINT fk_menu_items_venue FOREIGN KEY (venue) REFERENCES venues (id) ON DELETE CASCADE,
    CONSTRAINT ck_menu_items_kind CHECK (kind IN ('coffee', 'tea', 'milk_tea', 'other')),
    CONSTRAINT ck_menu_items_price_m_nonneg CHECK (price_m >= 0),
    CONSTRAINT ck_menu_items_price_l_nonneg CHECK (price_l IS NULL OR price_l >= 0),
    CONSTRAINT ck_menu_items_name_length CHECK (char_length(name) BETWEEN 1 AND 80)
);
CREATE INDEX idx_menu_items_venue_position ON menu_items (venue, position, id);
CREATE INDEX idx_menu_items_updated_at_id ON menu_items (updated_at DESC, id);
CREATE INDEX idx_menu_items_position_id ON menu_items (position, id);

CREATE TABLE meetups (
    id            text PRIMARY KEY DEFAULT gen_random_uuid()::text,
    position      integer NOT NULL,
    source        text,
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now(),
    name          text NOT NULL,
    description   text NOT NULL DEFAULT '',
    status        text NOT NULL DEFAULT 'surveying',
    organizer     text NOT NULL,
    venue         text,
    venue_options text[] NOT NULL DEFAULT '{}',
    slots         text[] NOT NULL DEFAULT '{}',
    chosen_slot   text,
    date          text NOT NULL,
    invite_code   text NOT NULL,
    invited       integer NOT NULL DEFAULT 0,
    guests        integer NOT NULL DEFAULT 0,
    orders_locked boolean NOT NULL DEFAULT false,
    bill_total    bigint NOT NULL DEFAULT 0,
    bill_shipping bigint NOT NULL DEFAULT 0,
    bill_discount bigint NOT NULL DEFAULT 0,
    bill_tip      bigint NOT NULL DEFAULT 0,
    split_mode    text NOT NULL DEFAULT 'by_order',
    paid_by       text,
    CONSTRAINT ck_meetups_position_nonneg CHECK (position >= 0),
    CONSTRAINT fk_meetups_organizer FOREIGN KEY (organizer) REFERENCES members (id) ON DELETE RESTRICT,
    CONSTRAINT fk_meetups_venue FOREIGN KEY (venue) REFERENCES venues (id) ON DELETE RESTRICT,
    CONSTRAINT fk_meetups_paid_by FOREIGN KEY (paid_by) REFERENCES members (id) ON DELETE RESTRICT,
    CONSTRAINT uq_meetups_invite_code UNIQUE (invite_code),
    CONSTRAINT ck_meetups_status CHECK (status IN ('surveying', 'locked', 'ordering', 'split', 'settled')),
    CONSTRAINT ck_meetups_split_mode CHECK (split_mode IN ('by_order', 'equal', 'custom')),
    CONSTRAINT ck_meetups_name_length CHECK (char_length(name) BETWEEN 1 AND 80),
    CONSTRAINT ck_meetups_description_length CHECK (char_length(description) <= 600),
    CONSTRAINT ck_meetups_invite_code_length CHECK (char_length(invite_code) BETWEEN 1 AND 24),
    CONSTRAINT ck_meetups_date_format CHECK (date ~ '^\d{4}-\d{2}-\d{2}$'),
    CONSTRAINT ck_meetups_chosen_slot_format CHECK (chosen_slot IS NULL OR chosen_slot ~ '^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}$'),
    CONSTRAINT ck_meetups_counts_nonneg CHECK (invited >= 0 AND guests >= 0),
    CONSTRAINT ck_meetups_bill_nonneg CHECK (bill_total >= 0 AND bill_shipping >= 0 AND bill_discount >= 0 AND bill_tip >= 0)
);
CREATE INDEX idx_meetups_organizer_date ON meetups (organizer, date DESC, id);
CREATE INDEX idx_meetups_venue ON meetups (venue);
CREATE INDEX idx_meetups_paid_by ON meetups (paid_by) WHERE paid_by IS NOT NULL;
CREATE INDEX idx_meetups_updated_at_id ON meetups (updated_at DESC, id);
CREATE INDEX idx_meetups_position_id ON meetups (position, id);

CREATE TABLE responses (
    id               text PRIMARY KEY DEFAULT gen_random_uuid()::text,
    position         integer NOT NULL,
    source           text,
    created_at       timestamptz NOT NULL DEFAULT now(),
    updated_at       timestamptz NOT NULL DEFAULT now(),
    meetup           text NOT NULL,
    member           text,
    name             text NOT NULL,
    rsvp             text NOT NULL DEFAULT 'pending',
    free_slots       text[] NOT NULL DEFAULT '{}',
    area             text NOT NULL DEFAULT '',
    budget           bigint,
    favourites       text NOT NULL DEFAULT '',
    allergies        text NOT NULL DEFAULT '',
    reminder_channel text,
    reminder_contact text,
    token_hash       text,
    CONSTRAINT ck_responses_position_nonneg CHECK (position >= 0),
    CONSTRAINT fk_responses_meetup FOREIGN KEY (meetup) REFERENCES meetups (id) ON DELETE CASCADE,
    CONSTRAINT fk_responses_member FOREIGN KEY (member) REFERENCES members (id) ON DELETE SET NULL,
    CONSTRAINT ck_responses_rsvp CHECK (rsvp IN ('going', 'not_going', 'pending')),
    CONSTRAINT ck_responses_reminder_channel CHECK (reminder_channel IS NULL OR reminder_channel IN ('email', 'zalo')),
    CONSTRAINT ck_responses_budget_nonneg CHECK (budget IS NULL OR budget >= 0),
    CONSTRAINT ck_responses_name_length CHECK (char_length(name) BETWEEN 1 AND 80),
    CONSTRAINT ck_responses_area_length CHECK (char_length(area) <= 60),
    CONSTRAINT ck_responses_favourites_length CHECK (char_length(favourites) <= 120),
    CONSTRAINT ck_responses_allergies_length CHECK (char_length(allergies) <= 120),
    CONSTRAINT ck_responses_reminder_contact_length CHECK (reminder_contact IS NULL OR char_length(reminder_contact) <= 120),
    CONSTRAINT ck_responses_not_going_no_slots CHECK (rsvp <> 'not_going' OR cardinality(free_slots) = 0)
);
CREATE UNIQUE INDEX uq_responses_meetup_member ON responses (meetup, member) WHERE member IS NOT NULL;
CREATE UNIQUE INDEX uq_responses_token_hash ON responses (token_hash) WHERE token_hash IS NOT NULL;
CREATE INDEX idx_responses_meetup ON responses (meetup, position, id);
CREATE INDEX idx_responses_member ON responses (member) WHERE member IS NOT NULL;
CREATE INDEX idx_responses_updated_at_id ON responses (updated_at DESC, id);
CREATE INDEX idx_responses_position_id ON responses (position, id);

CREATE TABLE orders (
    id         text PRIMARY KEY DEFAULT gen_random_uuid()::text,
    position   integer NOT NULL,
    source     text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    meetup     text NOT NULL,
    member     text,
    response   text,
    name       text NOT NULL,
    item       text NOT NULL,
    size       text NOT NULL DEFAULT 'M',
    sugar      text NOT NULL DEFAULT '50',
    ice        text NOT NULL DEFAULT 'regular',
    note       text NOT NULL DEFAULT '',
    qty        integer NOT NULL DEFAULT 1,
    amount     bigint NOT NULL,
    CONSTRAINT ck_orders_position_nonneg CHECK (position >= 0),
    CONSTRAINT fk_orders_meetup FOREIGN KEY (meetup) REFERENCES meetups (id) ON DELETE CASCADE,
    CONSTRAINT fk_orders_member FOREIGN KEY (member) REFERENCES members (id) ON DELETE SET NULL,
    CONSTRAINT fk_orders_response FOREIGN KEY (response) REFERENCES responses (id) ON DELETE SET NULL,
    CONSTRAINT fk_orders_item FOREIGN KEY (item) REFERENCES menu_items (id) ON DELETE RESTRICT,
    CONSTRAINT ck_orders_size CHECK (size IN ('M', 'L')),
    CONSTRAINT ck_orders_sugar CHECK (sugar IN ('0', '30', '50', '70', '100')),
    CONSTRAINT ck_orders_ice CHECK (ice IN ('none', 'less', 'regular')),
    CONSTRAINT ck_orders_qty_range CHECK (qty BETWEEN 1 AND 9),
    CONSTRAINT ck_orders_amount_nonneg CHECK (amount >= 0),
    CONSTRAINT ck_orders_note_length CHECK (char_length(note) <= 120),
    CONSTRAINT ck_orders_name_length CHECK (char_length(name) BETWEEN 1 AND 80)
);
CREATE INDEX idx_orders_meetup ON orders (meetup, position, id);
CREATE INDEX idx_orders_member ON orders (member) WHERE member IS NOT NULL;
CREATE INDEX idx_orders_response ON orders (response) WHERE response IS NOT NULL;
CREATE INDEX idx_orders_item ON orders (item);
CREATE INDEX idx_orders_updated_at_id ON orders (updated_at DESC, id);
CREATE INDEX idx_orders_position_id ON orders (position, id);

CREATE TABLE payments (
    id         text PRIMARY KEY DEFAULT gen_random_uuid()::text,
    position   integer NOT NULL,
    source     text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    meetup     text NOT NULL,
    member     text,
    response   text,
    name       text NOT NULL,
    amount     bigint NOT NULL,
    status     text NOT NULL DEFAULT 'unpaid',
    paid_at    timestamptz,
    CONSTRAINT ck_payments_position_nonneg CHECK (position >= 0),
    CONSTRAINT fk_payments_meetup FOREIGN KEY (meetup) REFERENCES meetups (id) ON DELETE CASCADE,
    CONSTRAINT fk_payments_member FOREIGN KEY (member) REFERENCES members (id) ON DELETE SET NULL,
    CONSTRAINT fk_payments_response FOREIGN KEY (response) REFERENCES responses (id) ON DELETE SET NULL,
    CONSTRAINT ck_payments_status CHECK (status IN ('unpaid', 'paid')),
    CONSTRAINT ck_payments_amount_nonneg CHECK (amount >= 0),
    CONSTRAINT ck_payments_name_length CHECK (char_length(name) BETWEEN 1 AND 80),
    CONSTRAINT ck_payments_paid_at_matches_status CHECK ((status = 'paid') = (paid_at IS NOT NULL))
);
CREATE UNIQUE INDEX uq_payments_meetup_member ON payments (meetup, member) WHERE member IS NOT NULL;
CREATE UNIQUE INDEX uq_payments_meetup_response ON payments (meetup, response) WHERE response IS NOT NULL;
CREATE INDEX idx_payments_member ON payments (member) WHERE member IS NOT NULL;
CREATE INDEX idx_payments_unpaid_meetup ON payments (meetup) WHERE status = 'unpaid';
CREATE INDEX idx_payments_updated_at_id ON payments (updated_at DESC, id);
CREATE INDEX idx_payments_position_id ON payments (position, id);
