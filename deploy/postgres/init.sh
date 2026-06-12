#!/bin/sh
# database-per-service on a single instance (ops_and_deploy §1.2).
# Runs once on first postgres volume initialization.
set -eu

psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" <<SQL
CREATE USER windborne WITH PASSWORD '${POSTGRES_PASSWORD}';
CREATE DATABASE account_db OWNER windborne;
CREATE DATABASE commerce_db OWNER windborne;
CREATE DATABASE payment_db OWNER windborne;
CREATE DATABASE entitlement_db OWNER windborne;
CREATE DATABASE forge_db OWNER windborne;
CREATE DATABASE forge_worker_db OWNER windborne;
CREATE DATABASE admin_db OWNER windborne;
SQL

# btree_gist must exist before payment migrations create EXCLUDE gist
# constraints; CREATE EXTENSION needs superuser in stock postgres images.
psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname payment_db \
  -c "CREATE EXTENSION IF NOT EXISTS btree_gist;"

# pgvector is NOT a trusted extension: superuser creates it here for the
# forge materials semantic channel (forge_order_loop_spec §9.2). Existing
# volumes need a manual `CREATE EXTENSION vector;` on forge_db.
psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname forge_db \
  -c "CREATE EXTENSION IF NOT EXISTS vector;"
