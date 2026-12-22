# Registration forks: service card

Codes store X + 4*Y + 16*Z, each dial from 0 to 3. Every operation below uses only the old coordinates. If its guard is false the operation is unavailable (not an idle edge). Formula tuples replace all coordinates at once. The stored setting d stays fixed for the duration of a query. Integer division rounds down on these nonnegative dials.

0. Guard: z!=3. New (x,y,z): ((x+1)%4,y,z).
1. Guard: x>y. New (x,y,z): (x-1,y+1,z).
2. Guard: (x+d)%2==0. New (x,y,z): (x,z,y).
3. Guard: z!=d. New (x,y,z): (x,y,z+(1 if z<d else -1)).
