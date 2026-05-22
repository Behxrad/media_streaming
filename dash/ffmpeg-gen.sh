ffmpeg -i video.mkv \
  -c:v libx264 -preset medium -crf 23 \
  -profile:v high -level 4.2 \
  -pix_fmt yuv420p \
  -vf "scale=-2:1080" \
  -force_key_frames "expr:gte(t,n_forced*4)" \
  \
  -c:a aac -b:a 192k -ac 2 \
  \
  -use_template 1 \
  -use_timeline 1 \
  -seg_duration 6 \
  -f dash dash/index.mpd