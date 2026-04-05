create table if not exists users (
    id uuid primary key,
    email text unique,
    password_hash text,
    role text not null check (role in ('admin', 'user')),
    created_at timestamptz not null default now()
);

create table if not exists rooms (
    id uuid primary key,
    name text not null,
    description text,
    capacity integer,
    last_date_generated timestamptz not null,
    created_at timestamptz not null default now()
);

create table if not exists schedules (
    id uuid primary key,
    room_id uuid not null unique references rooms(id) on delete cascade,
    days_of_week smallint[] not null,
    start_time time not null,
    end_time time not null,
    created_at timestamptz not null default now(),
    check (start_time < end_time)
);

create table if not exists slots (
    id uuid primary key,
    room_id uuid not null references rooms(id) on delete cascade,
    start_at timestamptz not null,
    end_at timestamptz not null,
    created_at timestamptz not null default now(),
    check (end_at > start_at),
    unique (room_id, start_at, end_at)
);

create table if not exists bookings (
    id uuid primary key,
    slot_id uuid not null references slots(id) on delete cascade,
    user_id uuid not null references users(id) on delete cascade,
    status text not null check (status in ('active', 'cancelled')),
    conference_link text,
    created_at timestamptz not null default now(),
    cancelled_at timestamptz
);

create unique index if not exists uq_bookings_active_slot
    on bookings(slot_id)
    where status = 'active';

create index if not exists idx_slots_room_start_at
    on slots(room_id, start_at);

create index if not exists idx_bookings_user_id
    on bookings(user_id);

create index if not exists idx_bookings_slot_id
    on bookings(slot_id);

insert into users (id, email, role)
values
    ('11111111-1111-1111-1111-111111111111', 'admin@dummy.local', 'admin'),
    ('22222222-2222-2222-2222-222222222222', 'user@dummy.local', 'user')
on conflict (id) do nothing;