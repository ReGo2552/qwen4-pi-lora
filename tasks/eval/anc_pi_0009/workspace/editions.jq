# The input rows may interleave editions of different stories.
sort_by(.story,.revision)
| group_by(.story)
| map(last | select(.state!="withdrawn") | {story,revision,headline})
