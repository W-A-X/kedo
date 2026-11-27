for dir in bin-*; do
  [ -d "$dir" ] || continue
  plat="${dir#bin-}"                    # linux-x64 / darwin-arm64 ...
  if [[ "$plat" == windows-* ]]; then
    bin="kedo.exe"
  else
    bin="kedo"
  fi
  tar -C "$dir" -cf - "$bin" | zstd -19 -o "kedo-${plat}.tar.zst"
done
