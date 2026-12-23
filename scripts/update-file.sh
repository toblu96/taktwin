#!/bin/sh
# Writes update.json, the file of a release that the app looks for updates in, beside the files of
# the release, and checks it. It is in Wails' update manifest format, made with Wails' own CLI. The
# app reads it as a plain download, which GitHub does not limit as it does its API. A release is not
# published when this fails.
#
#   scripts/update-file.sh v0.7.0 dist notes.md
set -eu
if [ $# -ne 3 ]; then
  echo "usage: scripts/update-file.sh <tag> <folder with the files> <notes>, such as scripts/update-file.sh v0.7.0 dist notes.md" >&2
  exit 2
fi
version=${1#v}
repo=${GITHUB_REPOSITORY:-toblu96/taktwin}
# The zipped app and the portable exe, which replace the running app, not the installers.
mac="$2/Taktwin-$version-macos-universal.zip"
windows="$2/Taktwin-$version-windows-x64.exe"
wails3 updater manifest -version "$version" -notes-file "$3" -output "$2/update.json" \
  -url-prefix "https://github.com/$repo/releases/download/v$version/" "$mac" "$windows"
wails3 updater verify -manifest "$2/update.json"
jq -e --arg v "$version" '.version == $v and ([.artifacts[] | select(.digest != null) | .platform] | sort) == ["darwin", "windows"]' \
  "$2/update.json" >/dev/null || { echo "update.json does not have the app for macOS and Windows" >&2; exit 1; }
