"""Examples match reviewer history and never submit customer messages."""
import sys
from playwright.sync_api import sync_playwright

url = sys.argv[1].rstrip('/')
title = 'Dellivery NDR Rescue: save failed deliveries on WhatsApp'
with sync_playwright() as pw:
    browser = pw.chromium.launch(channel='chrome')
    for width in (1360, 941, 390, 320):
        p = browser.new_page(viewport=dict(width=width, height=820), reduced_motion='reduce')
        errors, writes = [], []
        p.on('pageerror', lambda e: errors.append(str(e)))
        p.on('request', lambda r: writes.append(r.method) if r.method != 'GET' else None)
        p.goto(url + '/')
        assert ' '.join(p.inner_text('.vista h1').split()) == title
        assert "India AI Open" not in p.inner_text('body')
        p.goto(url + '/chat')
        assert title in p.title()
        for i, ref in enumerate(('SKY-1042', 'OAK-4820', 'SUN-3105', 'SEA-2187')):
            p.locator('#langs button').nth(i).press('Space')
            assert p.locator('#langs [aria-pressed=true]').count() == 1
            assert p.get_attribute('#inspect', 'href') == '/review#' + ref
            assert p.evaluate('document.documentElement.scrollWidth <= innerWidth')
            assert not p.locator('#thread p').count()
            sample = p.locator('#exchange p').all_text_contents()
            p.click('#inspect')
            p.locator('#history').wait_for()
            assert ref in p.inner_text('#meta')
            history = p.locator('#events li p').all_text_contents()
            assert history.index(sample[0]) < history.index(sample[1])
            assert p.locator('#chatExample').get_attribute('href') == '/chat#' + ref
            assert p.evaluate('document.documentElement.scrollWidth <= innerWidth')
            with p.expect_popup() as popup:
                p.locator('#chatExample').click()
            linked = popup.value
            linked.wait_for_selector('#exchange p')
            assert linked.inner_text('#shipmentCode') == ref
            assert linked.locator('#exchange p').all_text_contents() == sample
            assert linked.input_value('#awb') == linked.input_value('#key') == ''
            linked.close()
            p.go_back()
        assert not errors and not writes, (errors, writes)
        print(width, 'title and four example links passed')
        p.close()
    browser.close()
