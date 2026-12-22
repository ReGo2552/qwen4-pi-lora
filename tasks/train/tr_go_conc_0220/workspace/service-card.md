# Paired music box reset: service card

Codes store X + 4*Y + 16*Z, each dial from 0 to 3. Every operation below uses only the old coordinates. If its guard is false the operation is unavailable (not an idle edge). Formula tuples replace all coordinates at once. The stored setting d stays fixed for the duration of a query. Integer division rounds down on these nonnegative dials.

0. Guard: True. New (x,y,z): (x//2,y,z).
1. Guard: True. New (x,y,z): (x,(x+y+1)%4,z).
2. Guard: z!=d. New (x,y,z): (x,z,y).
3. Guard: True. New (x,y,z): (y,x,z//2).
