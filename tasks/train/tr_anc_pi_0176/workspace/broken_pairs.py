"""Input model for broken-rhythm; public names are used by the local proof desk."""

from fractions import Fraction

def prepare(request):
    unit=Fraction(*request["length"])
    durations=[unit*Fraction(n,d) for _,n,d in request["notes"]]
    for i,marks in request["links"]:
        short=Fraction(1,2*len(marks));long=2-short
        factors=(long,short) if marks[0]==">" else (short,long)
        durations[i]*=factors[0];durations[i+1]*=factors[1]
    return [note[0] for note in request["notes"]],durations
