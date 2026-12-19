create table users (
    id bigserial primary key, 
    fullname varchar(100) not null,
    email text unique, 
    balance_minor bigint not null, 
    country varchar(30),
);

create table transactions (
    id bigserial primary key,
    type text not null check (type in('payment','transfer','top-up','refund','withdrawal')),
    user_id bigint not null references users(id),
    merchant text,
    amount_minor bigint not null,
    currency varchar(3) not null,
    country varchar(30),
    status text not null check(status in('recieved','failed','processing','processed')),
    created_at timestamptz default now() not null,
);

create table processed_events (
    event_id uuid not null unique, 
    processed_at timestamptz not null default now()
);

create table rules (
    id serial primary key, 
    name varchar(50) not null unique,
    type varchar(30) not null,
    config jsonb not null,
    severity varchar(6) not null check (severity in ('low','medium','high')),
    enabled boolean not null default true,
    version int not null default 1,
    created_at timestamptz not null default now(),
    updated_at timestamptz,
);

create table alerts (
    id bigserial primary key,
    transaction_id bigint references transactions(id) not null , 
    status text not null check (status in ('open','closed')),
    rule_ids int[] references rules(id),
    severity varchar(6) not null check (severity in ('low','medium','high')),
    comment text,
    created_at timestamptz not null default now(),
    updated_at timestamptz,
);

create table outbox (
    id bigserial primary key,
    event_id uuid not null unique,
    transaction_id bigint not null references transactions(id),
    status text not null default 'pending' check (status in ('pending','published','failed')),
    created_at timestamptz not null default now(),
    published_at timestamptz,
);

create index outbox_status_index on outbox(status);