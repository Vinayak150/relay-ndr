from playwright.sync_api import sync_playwright
import sys
root=sys.argv[1]
with sync_playwright() as pw:
 b=pw.chromium.launch(channel='chrome',headless=True)
 for width in [390,1360]:
  p=b.new_page(viewport={'width':width,'height':900})
  p.set_default_timeout(4500)
  errors=[]
  p.on('pageerror',lambda e:errors.append(str(e)))
  lang='hi' if width==390 else 'ta'
  row=dict(id='synthetic-case',owner='',language=lang,action='reattempt',state='uncertain',receipt='unknown',mode='human',version=2,advice='Check carrier')
  def desk(route):
   url=route.request.url
   if route.request.method=='POST':
    body=route.request.post_data_json
    assert body==dict(action='claim',version=2)
    row.update(mine=True,owner='reviewer',mode='human',version=3)
    route.fulfill(status=204)
    return
   assert route.request.method=='GET'
   if url.endswith('metrics'):route.fulfill(json=dict(contacted=1,recovery_proxy=None,rescued_percent=None,median_resolution_seconds=9.6))
   elif url.endswith('cases'):route.fulfill(json=[row])
   else:route.fulfill(json=dict(version=row['version'],events=[dict(version=2,at='2026-12-24T00:00:00Z',role='dispatch',text='Unknown')]))
  p.route('**/desk/**',desk)
  p.goto(root)
  p.click('#access summary')
  p.fill('#token','local-test-only')
  p.click('#auth button')
  p.click('.row')
  p.get_by_text('Claim case',exact=True).wait_for()
  assert '10 s' in p.locator('#snapshot').text_content()
  p.get_by_text('Claim case',exact=True).click()
  p.get_by_text('Release case',exact=True).wait_for()
  p.get_by_text('Checking shipment',exact=True).click()
  assert p.is_visible('#reviewGuard') and p.is_visible('#sendApproved')
  copy=p.locator('#previewCopy')
  assert copy.get_attribute('lang')==lang
  assert ('पार्सल' if lang=='hi' else 'பார்சலின்') in copy.inner_text()
  row.update(version=4,mode='suppressed',advice='Contact stopped. No further messages.')
  p.evaluate('poll()')
  p.get_by_text('Case changed. Refresh before taking action.').wait_for()
  assert not p.is_visible('#replyReview') and not p.is_visible('#sendApproved')
  assert p.locator('#actions button').count()==0
  p.click('#refresh')
  p.get_by_text('Contact stopped. No further messages.',exact=True).wait_for()
  assert p.locator('#actions button').count()==0
  p.click('#logout')
  sent=[]
  def chat(route):
   url=route.request.url
   if url.endswith('/sync'):route.fulfill(json=dict(version=2,messages=[],suppressed=True))
   elif url.endswith('/messages'):
    sent.append(route.request.post_data_json['text'])
    route.fulfill(json=dict(messages=[dict(text='अब कोई संदेश नहीं भेजा जाएगा।')]))
   else:route.fulfill(json=dict(conversation_id='local',messages=[dict(text='வணக்கம்')]))
  p.route('**/api/eval/**',chat)
  p.goto(root+'/chat')
  p.fill('#awb','synthetic')
  p.fill('#key','test-only')
  p.click('#start button')
  p.locator('#thread p[lang=ta]').wait_for()
  assert p.input_value('#key')==''
  p.fill('#message','STOP')
  p.click('#send button')
  p.locator('#thread p[lang=hi]').wait_for()
  p.evaluate('sync()')
  p.locator('#send').wait_for(state='hidden')
  assert sent==['STOP'] and not errors
  print('Synthetic operator and chat passed',width)
  p.close()
