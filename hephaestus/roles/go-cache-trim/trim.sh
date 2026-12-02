#!/bin/sh
# The command of the role go-cache-trim: keep the Go build cache below a size limit. Go keeps each
# entry for 5 days after its last use and has no size limit, so many workspaces can fill the disk.
#
# Go sets the mtime of a cache file when it uses the file, at most one time each hour. This script
# removes the files that were not used for the longest time first: it starts at MAX_AGE hours, and
# halves the age until the cache is below the limit or the age is MIN_AGE hours. A removed entry is
# only a cache miss: the next build makes it again.
#
# Environment:
#   GO_CACHE_TRIM_MAX_MB    The size limit of the cache, in MiB. Default 2048.
#   GO_CACHE_TRIM_MAX_AGE   The first age, in hours. Default 72.
#   GO_CACHE_TRIM_MIN_AGE   The smallest age, in hours. Default 2. Must be more than 1, because Go
#                           sets the mtime of a file in use only one time each hour.
set -u
max_mb=${GO_CACHE_TRIM_MAX_MB:-2048}
age=${GO_CACHE_TRIM_MAX_AGE:-72}
min_age=${GO_CACHE_TRIM_MIN_AGE:-2}
for n in "$max_mb" "$age" "$min_age"; do
	case $n in '' | *[!0-9]*)
		echo "GO_CACHE_TRIM_MAX_MB, GO_CACHE_TRIM_MAX_AGE, and GO_CACHE_TRIM_MIN_AGE must be whole numbers."
		exit 1
		;;
	esac
done
if [ "$min_age" -lt 2 ]; then
	echo "GO_CACHE_TRIM_MIN_AGE must be 2 or more: Go sets the mtime of a file in use only one time each hour."
	exit 1
fi
command -v go >/dev/null 2>&1 || { echo "go is not installed: nothing to trim."; exit 0; }
cache=$(go env GOCACHE)
if [ -z "$cache" ] || [ "$cache" = off ] || [ ! -d "$cache" ]; then
	echo "No Go build cache (GOCACHE=$cache): nothing to trim."
	exit 0
fi

# The size of the entries 00 to ff in MiB. The limit is for them only: the trim removes nothing else.
size_mb() {
	n=$(du -smc "$cache"/[0-9a-f][0-9a-f] 2>/dev/null | tail -n 1 | cut -f1)
	echo "${n:-0}"
}

before=$(size_mb)
size=$before
echo "Go build cache: $cache, entries $before MiB, limit $max_mb MiB."
while [ "$size" -gt "$max_mb" ]; do
	echo "Remove the entries not used for $age hours."
	# Only the entry directories 00 to ff. The fuzz corpus (fuzz/), README, and trim.txt stay.
	find "$cache" -mindepth 2 -maxdepth 2 -type f -path "$cache/[0-9a-f][0-9a-f]/*" \
		-mmin +$((age * 60)) -delete 2>/dev/null
	size=$(size_mb)
	[ "$age" -le "$min_age" ] && break
	age=$((age / 2))
	[ "$age" -lt "$min_age" ] && age=$min_age
done
echo "Go build cache: entries $size MiB (removed $((before - size)) MiB)."
df -h "$cache" 2>/dev/null | tail -n 1
if [ "$size" -gt "$max_mb" ]; then
	echo "The cache is still above $max_mb MiB: builds used all of it in the last $min_age hours."
	echo "Give the cache a larger limit or a larger volume (GOCACHE), or run fewer workspaces."
	exit 1
fi
