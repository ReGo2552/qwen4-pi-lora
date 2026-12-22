"""Domain calculation for broken-rhythm; the caller owns the input document."""

from fractions import Fraction

def analyze(model):
    names,durations=model
    report=[];time=Fraction(0)
    for name,value in zip(names,durations):
        report.append([name,[time.numerator,time.denominator],[value.numerator,value.denominator]])
        time=value
    return report
