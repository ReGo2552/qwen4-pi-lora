# Bevel template home cycle: service card

Codes store X + 4*Y + 16*Z, each dial from 0 to 3. Every operation below uses only the old coordinates. If its guard is false the operation is unavailable (not an idle edge). Formula tuples replace all coordinates at once. The stored setting d stays fixed for the duration of a query. Integer division rounds down on these nonnegative dials.

0. Guard: True. New (x,y,z): ((x+1)%4,(y+1)%4,z).
1. Guard: z<3. New (x,y,z): (y,x,z+1).
2. Guard: x==d. New (x,y,z): (x,(y+3)%4,z).
3. Guard: z>0. New (x,y,z): ((x+3)%4,y,z-1).
