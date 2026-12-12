#!/usr/bin/env sh
set -eu

root="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
src="$root/build-debug/CMakeFiles/Kratos.dir/src"
code="${STYX_BACKEND_CODE:-$HOME/.local/share/styx-backend/code}"

mkdir -p "$code/objects" "$code/includes" "$code/cfg"

find "$src" -type f -name '*.obj' ! -name 'config.cc.obj' -exec cp -f {} "$code/objects/" \;
cp -Rf "$root/includes/." "$code/includes/"
cp -f "$root/config.cc.tmpl" "$code/cfg/config.cc.tmpl"

echo "copied objects, includes and cfg template to $code"
