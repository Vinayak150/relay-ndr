import sys
from playwright.sync_api import sync_playwright
root=sys.argv[1].rstrip('/')
with sync_playwright() as playwright:
 b=playwright.chromium.launch(channel='chrome',headless=True)
 for w in (1360,390):
  p=b.new_page(viewport={'width':w,'height':880})
  p.set_default_timeout(10000)
  calls=[];errors=[]
  p.on("request",lambda x:calls.append(x.resource_type))
  p.on("pageerror",lambda err:errors.append(str(err)))
  res=p.goto(root+'/review',timeout=90000)
  assert res.status==200 and "connect-src 'none'" in res.headers["content-security-policy"]
  btn=lambda s:p.get_by_role("button",name=s,exact=True)
  btn('Claim case').wait_for()
  assert p.locator('.row').count()==5 and not p.locator('#auth').is_visible()
  assert p.evaluate('document.documentElement.scrollWidth<=innerWidth')
  btn('Claim case').click()
  btn('Request details').click()
  p.locator('#events li[data-role="operator"]').wait_for()
  btn('Release case').click()
  btn('Claim case').wait_for()
  p.select_option('#filter','review')
  assert p.locator('.row').count()==1
  p.locator('.row').click()
  p.locator('#events').filter(has_text='Response lost').wait_for()
  p.select_option('#filter','suppressed')
  p.locator('.row').click()
  p.locator('#events').filter(has_text='Opt-out applied').wait_for()
  assert not btn('Claim case').count()
  p.locator('#reset').click()
  btn('Claim case').wait_for()
  assert p.locator('#events li').count()==3
  assert not errors and set(calls)=={'document'}, (calls,errors)
  print(w,'passed',calls)
  p.close()
 b.close()
