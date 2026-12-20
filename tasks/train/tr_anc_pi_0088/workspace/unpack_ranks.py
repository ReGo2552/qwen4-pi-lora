def unpack_ranks(request):
    pieces = {}
    for row,line in enumerate(request['board'].split('/')):
        file = 0
        for char in line:
            if char.isdigit():
                file += int(char)
            else:
                pieces[file,row+1] = char
                file += 1
    square = request['at']
    return pieces, (ord(square[0])-97,int(square[1:]))
