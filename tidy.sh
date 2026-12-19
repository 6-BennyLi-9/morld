#!/usr/bin/env bash

set -u

# 始终以脚本所在目录为基准
script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$script_dir" || exit 1

target_dirs=(logs bin)
target_files=(morld.exe)

for dir in "${target_dirs[@]}"; do
    if [ -d "$dir" ]; then
        rm -rf "$dir"
        echo "rm dir $dir"
    fi
done

for file in "${target_files[@]}"; do
    if [ -f "$file" ]; then
        rm -f "$file"
        echo "rm file $file"
    fi
done

echo "finished"
