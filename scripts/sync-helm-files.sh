#!/usr/bin/env bash
# Copy the files the Helm chart embeds from their canonical locations.
#
# Helm can only read files under the chart directory, so the SQL schema, seed
# data and Grafana dashboard are mirrored into helm/files. Run this after
# changing any of them; `make helm-sync-check` fails when the copies drift.
set -euo pipefail

cd "$(dirname "$0")/.."

mkdir -p helm/files/grafana
cp configs/monster.sql helm/files/monster.sql
cp configs/seed.sql helm/files/seed.sql
cp configs/grafana/dashboards/monster.json helm/files/grafana/monster.json
