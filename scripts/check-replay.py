"""Reviewer replay must follow the visible case without any writes."""
import sys
from playwright.sync_api import sync_playwright

root = sys.argv[1].rstrip('/')
with sync_playwright() as pw:
    browser = pw.chromium.launch(channel='chrome')
    for width in (1360, 390, 320):
        page = browser.new_page(viewport=dict(width=width, height=830), reduced_motion='reduce')
        page.set_default_timeout(6500)
        errors, requests = [], []
        page.on('pageerror', lambda err: errors.append(str(err)))
        page.on('request', lambda req: requests.append(req.resource_type))
        page.goto(root + '/review#SEA-2187')
        page.locator('#replay summary').press('Enter')
        assert not page.is_visible('#play')
        assert 'data:image/webp' not in page.content()
        assert page.is_disabled('#prev')
        assert page.inner_text('#quote') == page.inner_text('#events li:first-child p')
        page.locator('#chapters button').nth(1).press('Space')
        assert 'Reattempt requested' in page.inner_text('#quote')
        page.locator('#seek').press('ArrowRight')
        assert 'Response lost' in page.inner_text('#quote')
        page.click('#next')
        assert page.is_disabled('#next')
        assert 'No matching receipt' in page.inner_text('#quote')
        assert page.evaluate('document.documentElement.scrollWidth <= innerWidth')
        page.emulate_media(reduced_motion='no-preference')
        page.click('#play')
        assert page.inner_text('#play') == 'Pause'
        assert page.input_value('#seek') == '1'
        page.click('#next')
        assert page.inner_text('#play') == 'Play'
        page.click('#play')
        for ref, lang in [('OAK-4820', 'hi'), ('SUN-3105', 'ta')]:
            if page.is_visible('#backQueue'):
                page.click('#backQueue')
            page.click('[data-case-id="' + ref + '"]')
            page.locator('#replay summary').wait_for()
            assert not page.is_visible('#frame')
            page.click('#replay summary')
            assert ref in page.inner_text('#record')
            assert page.get_attribute('#quote', 'lang') == lang
            assert page.input_value('#seek') == '1'
            assert page.inner_text('#play') == 'Play'
            if lang == 'hi':
                assert not page.locator('#actions button').count()
            assert page.evaluate('document.documentElement.scrollWidth <= innerWidth')
        assert requests == ['document'] and not errors, (requests, errors)
        print(width, 'replay, keyboard, case isolation and STOP passed')
        page.close()
    browser.close()
