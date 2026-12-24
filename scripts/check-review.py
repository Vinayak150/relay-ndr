import sys
from playwright.sync_api import sync_playwright
root=sys.argv[1].rstrip('/')
with sync_playwright() as playwright:
 b=playwright.chromium.launch(channel='chrome',headless=True)
 for w in (1360,940,676,390,320):
  p=b.new_page(viewport={'width':w,'height':880})
  p.set_default_timeout(10000)
  calls=[];errors=[]
  p.on("request",lambda x:calls.append(x.resource_type))
  p.on("pageerror",lambda err:errors.append(str(err)))
  res=p.goto(root+'/review',timeout=90000)
  assert res.status==200 and "connect-src 'none'" in res.headers["content-security-policy"]
  p.click('#detailStats summary')
  assert '₹9.00' in p.inner_text('#unitCost')
  for value,expected in [('90','At or above'),('91','Below'),('0','unavailable'),('184','0–183'),('4.5','0–183')]:
   p.fill('#rescues',value)
   assert expected in p.inner_text('#unitCost')
  assert p.evaluate('document.documentElement.scrollWidth<=innerWidth')
  p.click('#detailStats summary')
  btn=lambda s:p.get_by_role("button",name=s,exact=True)
  def back():
   if w<=940:
    p.click('#backQueue')
    assert p.evaluate("document.activeElement.matches('.row[aria-pressed=true],#search')")
  def initial():
   p.locator('[data-case-id="SEA-2187"]').wait_for()
   if w<=940:
    assert not p.is_visible('#workspace')
    p.click('[data-case-id="SEA-2187"]')
   btn('Claim case').wait_for()
   assert 'No matching receipt' in p.inner_text('#proof')
   assert p.is_visible('#caseSource') and 'simulated' in p.inner_text('#caseSource').lower()
   assert 'Simulated' in p.inner_text('#proof') and 'IST' in p.inner_text('#proof')
   assert p.evaluate('document.documentElement.scrollWidth<=innerWidth')
  initial()
  assert p.locator('.row').count()==5 and not p.locator('#auth').is_visible()
  assert p.evaluate('document.documentElement.scrollWidth<=innerWidth')
  case=lambda ref:p.locator(f'[data-case-id="{ref}"]')
  assert case('SEA-2187').get_attribute('aria-pressed')=='true'
  assert 'may have succeeded' in p.inner_text('#advice')
  btn('Carrier events only').focus()
  p.keyboard.press('Space')
  assert p.locator('#events li:visible').count()==3
  assert not p.locator('#events li[data-role=customer]').first.is_visible()
  back()
  p.click('[data-filter="attention"]')
  assert p.input_value('#filter')=='attention'
  assert p.locator('.row').count()==2
  p.select_option('#filter','all')
  p.click('[data-filter="auto"]')
  case('SKY-1042').click()
  p.locator('#events li[data-role=assistant]').last.wait_for()
  assert p.locator('#events li:visible').count()==3 and not p.is_visible('#evidence')
  btn('Claim case').click()
  btn('Request details').wait_for()
  assert 'outside' in p.inner_text('#outside')
  assert 'SKY-1042' in p.inner_text('#meta')
  assert 'Claimed by you' in p.inner_text('#assignment')
  btn('Request details').click()
  assert 'Hinglish' in p.text_content('#reviewFor')
  draft=p.inner_text('#previewCopy')
  assert draft=='Delivery mein kya badalna hai?'
  assert not p.locator('#events [data-role=operator]').count()
  assert p.evaluate('document.querySelector("dialog").scrollWidth<=document.querySelector("dialog").clientWidth')
  p.keyboard.press('Escape')
  assert btn('Request details').evaluate('b=>b===document.activeElement')
  btn('Request details').click()
  btn('Send in demo').evaluate('b=>{b.click(); b.click()}')
  assert p.locator('#events [data-role=operator] p').first.inner_text()==draft
  assert p.locator('#events [data-role=operator]').count()==1
  p.locator('#events li[data-role="operator"]').wait_for()
  btn('Release case').click()
  btn('Claim case').wait_for()
  back()
  p.select_option('#filter','review')
  assert not btn('Claim case').count() and not p.is_visible('#history')
  assert p.locator('.row').count()==1
  p.locator('.row').click()
  p.locator('#events').filter(has_text='Response lost').wait_for()
  back()
  p.select_option('#filter','suppressed')
  p.locator('.row').click()
  p.locator('#events').filter(has_text='Opt-out applied').wait_for()
  assert not btn('Claim case').count() and not p.is_visible('#proof')
  back()
  p.select_option('#filter','all')
  case('BAY-5931').click()
  for lang in ['en','hi','ta']:
   p.select_option('#speech',lang)
   assert p.locator('#scriptCopy').get_attribute('lang')==lang
   btn('Play preview').click()
   for attempt in range(30):
    if p.evaluate("Boolean(speaking && speaking.currentTime>0 && !speaking.paused)"):break
    p.wait_for_timeout(100)
   else:raise AssertionError((lang,p.inner_text('#audioNote')))
   p.wait_for_function("document.getElementById('duration').textContent.includes(' / ')")
   btn('Stop preview').click()
   assert not p.inner_text('#duration') and 'Playing' not in p.inner_text('#audioNote')
   assert p.evaluate("!speaking && document.getElementById('elapsed').value===0")
  back()
  case('SUN-3105').click()
  assert not p.is_visible('#voice')
  p.locator('#reset').click()
  initial()
  assert p.locator('#events li').count()==6
  assert not errors and set(calls)=={'document'}, (calls,errors)
  print(w,'passed',calls)
  p.close()
 b.close()
