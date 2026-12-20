def choose_wheel(data):
    wheels,supports = data
    for tag in reversed(supports):
        for name,choices in wheels:
            if tag in choices:
                return name
    return None
