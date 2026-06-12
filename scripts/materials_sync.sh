#!/usr/bin/env bash
# Sync the NailForge raw-materials yard into the local, git-ignored
# data/materials/ directory. Material bodies never enter git or images;
# the import manifest lives in docs/ops/materials_import_manifest.yaml.
#
# Usage: scripts/materials_sync.sh [NAILFORGE_ROOT]
set -euo pipefail
cd "$(dirname "$0")/.."

SRC="${1:-/Users/trine/windborneos/NailForge}"
DST="data/materials"

[ -d "$SRC/materials/fulltext" ] || { echo "source yard not found: $SRC/materials/fulltext" >&2; exit 1; }

mkdir -p "$DST/skillsmp" "$DST/quality_sources"

# SkillsMP corpus: batch metadata index + per-skill fulltext markdown.
rsync -a --delete "$SRC/materials/batches/"  "$DST/skillsmp/batches/"
rsync -a --delete "$SRC/materials/fulltext/" "$DST/skillsmp/fulltext/"

# Curated quality-source libraries (see manifest for IP grading).
cp "$SRC/theory/substance/frontend_design_substance_lib.md"                 "$DST/quality_sources/"
cp "$SRC/warehouse/content_workshop/ppt_bakeoff/design_philosophy_lib.md"   "$DST/quality_sources/"
cp "$SRC/warehouse/content_workshop/ppt_bakeoff/fengyin_design_lib.md"      "$DST/quality_sources/"

# Windborne-authored quality sources (bodies live in this repo -- our own
# IP, commercial; docs/ops/materials/ is the canon, data/ is the staging).
mkdir -p "$DST/selfwritten"
rsync -a --delete docs/ops/materials/ "$DST/selfwritten/"

echo "synced into $DST:"
echo "  batches:         $(ls "$DST/skillsmp/batches"  | wc -l | tr -d ' ')"
echo "  fulltext:        $(ls "$DST/skillsmp/fulltext" | wc -l | tr -d ' ')"
echo "  quality_sources: $(ls "$DST/quality_sources"   | wc -l | tr -d ' ')"
echo "  selfwritten:     $(ls "$DST/selfwritten"       | wc -l | tr -d ' ')"
