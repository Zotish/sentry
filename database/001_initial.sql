-- Target PostgreSQL schema; migration is not connected to the lab file repository.
BEGIN;
CREATE TABLE vaults (
  id varchar(24) PRIMARY KEY CHECK (id ~ '^[A-Za-z0-9_-]{24}$'),
  access_token_hash bytea NOT NULL CHECK (octet_length(access_token_hash)=32),
  revision bigint NOT NULL CHECK (revision BETWEEN 1 AND 1000000000),
  envelope jsonb NOT NULL CHECK (jsonb_typeof(envelope)='object' AND envelope->>'id'=id AND (envelope->>'revision')::bigint=revision),
  updated_at timestamptz NOT NULL DEFAULT now()
);
-- Only randomized opaque commitments; no account IDs, raw secrets or password hashes.
CREATE TABLE integrity_proofs (
  id uuid PRIMARY KEY,
  commitment bytea NOT NULL UNIQUE CHECK (octet_length(commitment)=32),
  created_at timestamptz NOT NULL DEFAULT now(),
  network text CHECK (network IS NULL OR length(network)<=100),
  receipt_ref text CHECK (receipt_ref IS NULL OR length(receipt_ref)<=200)
);
CREATE TABLE vault_devices (
  id uuid PRIMARY KEY, vault_id varchar(24) NOT NULL REFERENCES vaults(id) ON DELETE CASCADE,
  public_key bytea NOT NULL, revoked_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX vault_devices_vault_idx ON vault_devices(vault_id);
COMMIT;
