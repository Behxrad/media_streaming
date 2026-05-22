ffmpeg -i video.mkv \
  -c:v libx264 -preset medium -crf 23 \
  -profile:v high -level 4.1 \
  -pix_fmt yuv420p \
  -vf "scale=-2:1080" \
  -force_key_frames "expr:gte(t,n_forced*6)" \
  -c:a aac -b:a 192k -ac 2 \
  -f hls \
  -hls_time 6 \
  -hls_playlist_type vod \
  -hls_list_size 0 \
  -hls_segment_type mpegts \
  -hls_segment_filename "hls/seg_%05d.ts" \
  -hls_flags independent_segments+delete_segments \
  -start_number 0 \
  hls/index.m3u8
