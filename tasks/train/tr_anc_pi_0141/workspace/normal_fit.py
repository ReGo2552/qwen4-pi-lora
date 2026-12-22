"""Domain calculation for smoothing-desk; the caller owns the input document."""

from fractions import Fraction

def solve(mat):
    n=len(mat)
    for k in range(n):
        pivot=next(i for i in range(k,n) if mat[i][k])
        mat[k],mat[pivot]=mat[pivot],mat[k]
        factor=mat[k][k]
        mat[k]=[v/factor for v in mat[k]]
        for i in range(n):
            if i!=k:
                coef=mat[i][k]
                mat[i]=[x-coef*y for x,y in zip(mat[i],mat[k])]
    return [row[-1] for row in mat]

def analyze(model):
    windows,degree=model;result=[]
    for section in windows:
        n=min(degree+1,len(section))
        matrix=[[Fraction(sum(t**(i+j) for t,_ in section)) for j in range(n)]
                +[Fraction(sum(t**(i+1)*y for t,y in section))] for i in range(n)]
        fit=solve(matrix)
        v,d=fit[0],fit[1] if n>1 else Fraction(0)
        result.append([[v.numerator,v.denominator],[d.numerator,d.denominator]])
    return result
