# Four-stroke projection shutter: service card

Codes store X + 4*Y + 16*Z, each dial from 0 to 3. Every operation below uses only the old coordinates. If its guard is false the operation is unavailable (not an idle edge). Formula tuples replace all coordinates at once. The stored setting d stays fixed for the duration of a query. Integer division rounds down on these nonnegative dials.

0. Guard: x+z<4. New (x,y,z): (x+1 if x<3 else x,y,z).
1. Guard: y<3. New (x,y,z): (z,y+1,x).
2. Guard: True. New (x,y,z): ((x+2)%4,y,(z+d)%4).
3. Guard: z==y. New (x,y,z): (x,(y+3)%4,z).
