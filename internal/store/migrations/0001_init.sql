-- +goose Up

-- children: the kids the app is built around. Per-child theme keys into the
-- frontend THEME map; opening_points seeds the points ledger.
create table children (
    id             bigint generated always as identity primary key,
    slug           text not null unique,
    name           text not null,
    initial        text not null default '',
    age            int  not null default 0,
    theme          text not null default '',
    opening_points int  not null default 0,
    created_at     timestamptz not null default now()
);

-- tasks: the reusable chore catalog. NOT tied to a child; schedule_rules wire
-- a catalog chore to a child on specific weekdays.
create table tasks (
    id         bigint generated always as identity primary key,
    slug       text not null unique,
    title      text not null,
    emoji      text not null default '',
    points     int  not null default 0,
    active     boolean not null default true,
    sort       int  not null default 0,
    created_at timestamptz not null default now()
);

-- schedule_rules: which catalog chore is assigned to which child on which
-- weekday (0=Sun..6=Sat). Drives materialization.
create table schedule_rules (
    id       bigint generated always as identity primary key,
    child_id bigint not null references children(id) on delete cascade,
    task_id  bigint not null references tasks(id) on delete cascade,
    weekday  smallint not null,
    unique (child_id, task_id, weekday)
);

-- task_assignments: concrete, dated instances materialized from schedule_rules.
create table task_assignments (
    id           bigint generated always as identity primary key,
    task_id      bigint not null references tasks(id) on delete cascade,
    child_id     bigint not null references children(id),
    due_date     date not null,
    completed_at timestamptz,
    unique (task_id, child_id, due_date)
);

create index on task_assignments (child_id, due_date);

-- rewards: the points store catalog.
create table rewards (
    id     bigint generated always as identity primary key,
    slug   text not null unique,
    title  text not null,
    emoji  text not null default '',
    cost   int  not null default 0,
    tag    text not null default '',
    active boolean not null default true,
    sort   int  not null default 0
);

-- redemptions: the spend ledger. cost is a snapshot taken at redemption time.
create table redemptions (
    id          bigint generated always as identity primary key,
    child_id    bigint not null references children(id),
    reward_id   bigint not null references rewards(id),
    cost        int not null,
    redeemed_at timestamptz not null default now()
);

-- config: small key/value store (e.g. pin_hash).
create table config (
    key   text primary key,
    value text not null
);

-- +goose Down
drop table redemptions;
drop table rewards;
drop table task_assignments;
drop table schedule_rules;
drop table tasks;
drop table children;
drop table config;
