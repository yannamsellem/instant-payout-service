CREATE TABLE IF NOT EXISTS payouts(
   claim_id text primary key,
   user_id text not null unique,
   amount_cents bigint not null,
   currency text not null,
   destination text not null,
   status smallint not null,
   created_at timestamptz not null,
   updated_at timestamptz not null,
   deleted_at timestamptz
);
