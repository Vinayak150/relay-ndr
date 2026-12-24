"""Synthetic compositional diagnostics. Independent of the Go parser."""
from itertools import permutations,product
langs={
'en':('tomorrow','day after tomorrow','morning','afternoon','evening',' or ','not {}','first','second'),
'hi':('कल','परसों','सुबह','दोपहर','शाम',' या ','{} नहीं','पहला','दूसरा'),
'hinglish':('kal','parso','subah','dopahar','shaam',' ya ','{} nahi','pehla','dusra'),
'ta':('நாளை','மறுநாள்','காலை','மதியம்','மாலை',' அல்லது ','{} வேண்டாம்','முதல்','இரண்டாவது')}
def cases():
 for lang,words in langs.items():
  for a,b in permutations(list(product(range(2),range(3))),2):
   def phrase(x):return words[x[0]]+' '+words[2+x[1]]
   msg=phrase(a)+words[5]+phrase(b)
   probes=[('ordinal',words[7],a),('ordinal',words[8],b),('unresolved','yes',None)]
   if a[1]!=b[1]:
    probes.extend([('include',words[2+a[1]],a),('exclude',words[6].format(words[2+a[1]]),b)])
   if a[0]!=b[0]:
    probes.append(('day',words[b[0]],b))
   if a[0]!=b[0] and a[1]!=b[1]:
    probes.append(('crossed',phrase((a[0],b[1])),None))
   for group,term,want in probes:
    yield dict(lang=lang,turns=[msg,term],group=group,target='hold' if want is None else 'reattempt',date='' if want is None else ['2026-12-24','2026-12-25'][want[0]],slot='' if want is None else ['morning','afternoon','evening'][want[1]])
