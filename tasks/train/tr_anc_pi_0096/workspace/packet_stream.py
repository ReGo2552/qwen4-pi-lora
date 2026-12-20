def packet_stream(request):
    frames = []
    pending = []
    for chunk in request['chunks']:
        for byte in chunk:
            if byte == 0:
                frames.append(pending)
                pending = []
            else:
                pending.append(byte)
    return frames + ([pending] if pending else [])
