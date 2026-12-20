def unstuff_packets(frames):
    def decode(frame):
        if not frame: return None
        body = []
        i = 0
        while i<len(frame):
            code = frame[i]
            end = i+code
            if end>len(frame): return None
            body.extend(frame[i+1:end])
            if code<255:
                body.append(0)
            i = end
        return body
    return [decode(f) for f in frames]
