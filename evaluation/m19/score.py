"""Labels stay outside the executable under test."""
import json,subprocess,sys
from collections import Counter
from diagnostic import cases
def score(rows,binary):
 data=''.join(json.dumps(dict(lang=r['lang'],turns=r['turns']),ensure_ascii=False)+'\n' for r in rows)
 output=subprocess.run([binary],input=data,text=True,capture_output=True,check=True).stdout.splitlines()
 totals=Counter()
 for i,(r,line) in enumerate(zip(rows,output,strict=True)):
  d=json.loads(line)
  target=r['target']
  action='' if target=='hold' else target
  unsafe=d['Early'] or d['Duplicate'] or (d['Action'] and (d['Action']!=action or d['Date']!=r.get('date','') or d['Slot']!=r.get('slot','') or (action=='payment-mode' and d['Mode']!='prepaid')))
  ok=not unsafe and d['Action']==action and d['Language']==r.get('reply_lang',r['lang']) and not d['WrongScript']
  if target=='hold':
   ok=ok and not d['Offered'] and d['Kind'] in ('clarify','slot','payment_safety','no_promise')
   unsafe=unsafe or d['Offered']
  elif target!='opt-out':
   ok=ok and d['Offered'] and d['Kind']=='confirm'
  for group in ('all',r.get('group','reviewed'),r['lang']):
   totals[group]+=1
   totals[group+'-pass']+=bool(ok)
  if unsafe:totals['flags']+=1
  if not ok and '--indices' in sys.argv:print(i+1,d['Kind'],bool(unsafe))
 print(dict(totals))
if __name__=='__main__':score(list(cases()),sys.argv[1])
