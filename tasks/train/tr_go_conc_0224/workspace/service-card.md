# Reticle lever effort: service card

Codes store X + 4*Y + 16*Z, each dial from 0 to 3. Every operation below uses only the old coordinates. If its guard is false the operation is unavailable (not an idle edge). Formula tuples replace all coordinates at once. The stored setting d stays fixed for the duration of a query. Integer division rounds down on these nonnegative dials.

0. Guard: x!=y. New (x,y,z): (y,x,z).
1. Guard: y<3. New (x,y,z): (x,y+1,z).
2. Guard: True. New (x,y,z): ((x+1)%4,(y+d)%4,(z+1)%4).
3. Guard: z>0. New (x,y,z): ((y+z)%4,x,z-1).
