# Disconnectable counter drum: service card

Codes store X + 4*Y + 16*Z, each dial from 0 to 3. Every operation below uses only the old coordinates. If its guard is false the operation is unavailable (not an idle edge). Formula tuples replace all coordinates at once. The stored setting d stays fixed for the duration of a query. Integer division rounds down on these nonnegative dials.

0. Guard: x<3. New (x,y,z): (x+1,y,z).
1. Guard: x==3. New (x,y,z): (0,(y+1)%4,z).
2. Guard: y==d. New (x,y,z): (x,y,(z+1)%4).
3. Guard: z>0. New (x,y,z): (x,(y+3)%4,z-1).
