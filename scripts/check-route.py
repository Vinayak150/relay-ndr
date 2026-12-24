"""The optional route challenge must never talk to the delivery API."""
import sys
from playwright.sync_api import sync_playwright

with sync_playwright() as pw:
    b = pw.chromium.launch(channel="chrome")
    for w in (1360, 800, 390, 320):
        p = b.new_page(viewport={"width": w, "height": 850}, reduced_motion="reduce")
        p.set_default_timeout(4000)
        requests, errors = [], []
        p.on("request", lambda r: requests.append(r.resource_type))
        p.on("pageerror", lambda e: errors.append(str(e)))
        p.goto(sys.argv[1].rstrip("/") + "/")
        p.click("#headlights")
        assert p.get_attribute("#headlights", "aria-pressed") == "false"
        p.click("#beacon")
        p.click("#beacon")
        assert p.inner_text("#feedback")
        for i, correct in enumerate([0, 1, 0]):
            assert p.evaluate("document.documentElement.scrollWidth <= innerWidth")
            choices = p.locator("#options button")
            if i == 0:
                choices.nth(1).click()
                assert choices.nth(1).get_attribute("aria-disabled") == "true"
            choices.nth(correct).press("Enter")
            assert p.inner_text("#feedback")
            p.click("#options .next")
        assert "2 of 3" in p.inner_text("#mission")
        assert p.locator("#options a").count() == 3
        p.click("#options button")
        p.keyboard.press("Escape")
        assert p.is_visible("#intro")
        p.emulate_media(reduced_motion="no-preference")
        p.click("#playRoute")
        p.click("#options button")
        p.keyboard.press("Escape")
        assert p.is_visible("#intro")
        assert requests == ["document"] and not errors, (requests, errors)
        print(w, "route, hints, retry, replay, keyboard and isolation passed")
        p.close()
    b.close()
