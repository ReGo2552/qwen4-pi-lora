def letter_costs(request):
    text = request['text']
    costs = request['costs']
    table = {}
    for symbol in text:
        table[symbol] = costs.get(symbol) or 1
    return text,table
