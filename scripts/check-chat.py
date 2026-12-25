"""Exercise the local chat page entirely through synthetic browser routes."""
from pathlib import Path
import sys

from playwright.sync_api import expect, sync_playwright

root = sys.argv[1].rstrip('/') if len(sys.argv) > 1 else 'https://relay.test'
html = (Path(__file__).resolve().parents[1] / 'cmd/relay/chat.html').read_text()
api = root + '/api/eval/conversations'


def check(browser, width):
    p = browser.new_page(viewport=dict(width=width, height=800), service_workers='block')
    p.set_default_timeout(4500)
    errors, turns, cursors, held = [], [], [], []
    p.on('pageerror', lambda err: errors.append(str(err)))
    # Drive sync explicitly, including a poll held across a foreground turn.
    p.add_init_script('window.setInterval = () => 0')

    def reply(route, header, *texts, **fields):
        headers = {} if header is None else {'X-Relay-Version': str(header)}
        route.fulfill(headers=headers, json=dict(messages=[dict(text=t) for t in texts], **fields))

    def route_chat(route):
        req = route.request
        if req.url == root + '/chat' and req.method == 'GET':
            route.fulfill(content_type='text/html; charset=utf-8', body=html)
        elif req.url == api and req.method == 'POST':
            assert req.post_data_json == dict(awb='synthetic', tms_api_key='test-only')
            reply(route, 4, 'வணக்கம்', conversation_id='synthetic')
        elif req.url == api + '/synthetic/messages' and req.method == 'POST':
            turns.append((req.post_data_json, req.headers['x-request-id'], req.headers['x-relay-version']))
            if len(turns) == 1:
                route.abort('failed')
            else:
                held.append(route)
        elif req.url == api + '/synthetic/sync' and req.method == 'POST':
            cursors.append(req.post_data_json['after'])
            held.append(route)
        else:
            errors.append('Unexpected request')
            route.abort()

    def take(path, action):
        with p.expect_request(api + '/synthetic/' + path):
            action()
        # Playwright dispatches the request event before the route callback.
        for _ in range(100):
            if held:
                return held.pop(0)
            p.wait_for_timeout(10)
        raise AssertionError('Missing route for ' + path)

    def poll():
        return take('sync', lambda: p.evaluate('() => { window.pending = sync() }'))

    def finish_poll(header, version, *texts, **fields):
        reply(poll(), header, *texts, version=version, **fields)
        p.evaluate('window.pending')

    p.route('**/*', route_chat)
    p.goto(root + '/chat')
    p.fill('#awb', 'synthetic')
    p.fill('#key', 'test-only')
    p.click('#start button')
    box, button = p.locator('#message'), p.locator('#send button')
    mine, status = p.locator('#thread .me'), p.locator('#status')
    expect(box).to_be_focused()
    expect(p.locator('#key')).to_have_value('')
    box.fill('  कल शाम')
    box.press('Shift+Enter')
    box.dispatch_event('keydown', dict(key='Enter', isComposing=True))
    assert not turns
    box.press('End')
    box.press('x')
    draft = box.input_value()
    assert draft == '  कल शाम\nx'
    button.click()
    expect(button).to_have_text('Retry')
    expect(box).to_be_focused()
    expect(box).to_have_value(draft)
    expect(mine).to_have_count(0)
    assert turns[0][0] == dict(text=draft.strip()) and turns[0][1] and turns[0][2] == '4'

    online = take('sync', lambda: p.evaluate("window.dispatchEvent(new Event('online'))"))
    reply(online, 5, 'Reviewing', version=5, human=True)
    p.get_by_text('Reviewing', exact=True).wait_for()
    expect(status).to_contain_text('unconfirmed')
    assert len(turns) == 1
    retry = take('messages', button.click)
    assert turns[1] == turns[0]
    box.press('Enter')
    box.fill('Next draft')
    p.evaluate('sync()')
    assert len(turns) == 2 and cursors == [0]
    reply(retry, None)  # A duplicate acknowledgement can have no reply or header.
    expect(mine).to_have_count(1)
    expect(box).to_have_value('Next draft')
    expect(box).to_be_focused()

    finish_poll(None, 7, 'Operator')
    finish_poll(None, 7, 'Operator')
    finish_poll(3, 3, 'Stale')
    finish_poll(12, 8, 'Mismatch')
    late = poll()
    expect(button).to_be_enabled()
    send = take('messages', lambda: box.press('Enter'))
    assert turns[-1][1] != turns[0][1] and turns[-1][2] == '5'
    reply(send, 8, 'Recorded')
    expect(box).to_have_value('')
    reply(late, 9, 'Late', version=9, suppressed=True)
    p.evaluate('window.pending')
    assert cursors == [0, 5, 7, 7, 7, 7]
    assert p.locator('#thread p').all_text_contents() == [
        'வணக்கம்', 'Reviewing', draft.strip(), 'Operator', 'Next draft', 'Recorded']

    box.fill('Change')
    broken = take('messages', button.click)
    broken.fulfill(headers={'X-Relay-Version': '30'}, json={'messages': [{'text': 'Partial'}, {}]})
    expect(button).to_have_text('Retry')
    expect(box).to_have_value('Change')
    box.fill('STOP')
    expect(button).to_have_text('Send')
    stop = take('messages', button.click)
    assert turns[-1][1] != turns[-2][1] and turns[-1][2] == '8'
    confirm = take('sync', lambda: reply(stop, 9, 'Contact preference recorded'))
    expect(button).to_be_disabled()
    reply(confirm, 9, 'Withheld', version=9, suppressed=True)
    expect(p.locator('#send')).to_be_hidden()
    expect(status).to_be_focused()
    expect(status).to_contain_text('Messages stopped')
    p.evaluate("""() => {
        document.querySelector('#message').value = 'blocked';
        document.querySelector('#send').requestSubmit();
        return sync();
    }""")
    assert len(turns) == 5 and len(cursors) == 7 and not held
    assert p.locator('#thread p').all_text_contents()[-2:] == ['STOP', 'Contact preference recorded']
    assert not errors, errors
    p.close()
    print(width, 'synthetic chat delivery, retry, sync and STOP passed')


with sync_playwright() as pw:
    browser = pw.chromium.launch(channel='chrome', headless=True)
    for width in [390, 1360]:
        check(browser, width)
    browser.close()
