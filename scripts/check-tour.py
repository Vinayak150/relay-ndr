"""The reviewer can inspect all five cases without credentials or writes."""
import sys
from playwright.sync_api import sync_playwright

with sync_playwright() as pw:
    browser = pw.chromium.launch(channel='chrome')
    for width in [1360, 390, 320]:
        page = browser.new_page(viewport={'width':width,'height':850}, reduced_motion='reduce')
        page.set_default_timeout(6000)
        writes, errors = [], []
        page.on('request', lambda r: writes.append(r.method) if r.method!='GET' else None)
        page.on('pageerror', lambda e: errors.append(str(e)))
        page.goto(sys.argv[1].rstrip('/')+'/review')
        page.wait_for_selector('.row')
        page.fill('#search','unknown')
        for ref in ['SKY-1042','SEA-2187','SUN-3105','BAY-5931','OAK-4820']:
            page.locator('#guide summary').press('Enter')
            step=page.locator('[data-ref="'+ref+'"]')
            assert step.is_visible() and step.is_enabled()
            assert page.evaluate('document.documentElement.scrollWidth<=innerWidth')
            step.press('Enter')
            page.wait_for_selector('#assignment')
            assert ref in page.inner_text('#meta')
            assert page.is_visible('#workspace') and not page.is_visible('#route')
            assert step.get_attribute('aria-current')=='true'
            if ref=='OAK-4820':
                assert not page.locator('#actions button').count()
            if page.is_visible('#backQueue'):
                page.locator('#backQueue').press('Enter')
        assert not writes and not errors, (writes,errors)
        print(width, 'guided paths passed')
        page.close()
    browser.close()
