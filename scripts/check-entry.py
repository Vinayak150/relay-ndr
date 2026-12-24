"""Local browser regressions for case links and Indic chat layout."""
import sys
from playwright.sync_api import sync_playwright

root = sys.argv[1].rstrip('/')
with sync_playwright() as pw:
    browser = pw.chromium.launch(channel='chrome')
    for width in [1360, 676, 390, 320]:
        page = browser.new_page(viewport=dict(width=width, height=800), reduced_motion='reduce')
        page.set_default_timeout(4500)
        errors = []
        page.on('pageerror', lambda err: errors.append(str(err)))

        def fits():
            assert page.evaluate('document.documentElement.scrollWidth <= innerWidth'), width

        for idx, ref in enumerate(['SEA-2187', 'SUN-3105', 'OAK-4820']):
            page.goto(root + '/')
            fits()
            parcel = page.locator('.parcel')
            before = parcel.evaluate('node => getComputedStyle(node).transform')
            choice = page.locator('.choices button').nth(idx)
            choice.scroll_into_view_if_needed()
            top = choice.evaluate('el => el.offsetTop')
            choice.press('Space')
            assert top == choice.evaluate('el => el.offsetTop')
            assert page.inner_text('#sampleId') == ref
            assert parcel.evaluate('node => getComputedStyle(node).transform') == before
            fits()
            page.locator('#sampleLink').press('Enter')
            page.locator('#history').wait_for()
            assert ref in page.inner_text('#meta')
            assert page.is_visible('#workspace')
            if idx == 2:
                assert not page.locator('#actions button').count()
            fits()

        page.emulate_media(reduced_motion='no-preference')
        page.goto(root + '/')
        page.locator('.choices button').nth(1).click()
        page.wait_for_function('''() => document.getAnimations().every(a => a.playState === "finished")''')
        assert page.locator('.parcel').evaluate('node => getComputedStyle(node).transform') != before
        fits()
        long_text = 'நாளை மாலையில் வர முடியுமா? ' * 12
        page.route('**/api/eval/**', lambda r: r.fulfill(json=dict(
            conversation_id='demo', version=1, messages=[dict(text=long_text)])))
        page.goto(root + '/chat')
        fits()
        page.fill('#awb', 'demo-only')
        page.fill('#key', 'test')
        page.click('#start button')
        page.locator('#thread p[lang=ta]').wait_for()
        page.fill('#message', 'कल शाम')
        page.press('#message', 'Shift+Enter')
        assert not page.locator('.me').count()
        page.press('#message', 'Enter')
        page.locator('.me[lang=hi]').wait_for()
        assert page.evaluate('document.querySelector("#thread").scrollWidth <= document.querySelector("#thread").clientWidth')
        assert page.evaluate('document.querySelector("#message").getBoundingClientRect().bottom <= innerHeight')
        fits()
        assert not errors, errors
        print(width, 'case links, reduced motion and chat passed')
        page.close()
    browser.close()
