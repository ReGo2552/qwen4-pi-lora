def flag_requests(request):
    # This file is passed on stdin; nothing from the host configuration is read.
    text = request['config']
    keys = list(dict.fromkeys(request['keys']))
    return text,keys
