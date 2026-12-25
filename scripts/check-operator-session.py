"""Exercise credential expiry using local, synthetic browser responses."""
import sys
from playwright.sync_api import sync_playwright

with sync_playwright() as pw:
    browser = pw.chromium.launch(channel="chrome", headless=True)
    for point in ("metrics", "detail", "write", "queue"):
        p = browser.new_page(viewport={"width": 390 if point in ("write", "detail") else 1360, "height": 850})
        p.set_default_timeout(4500)
        expired = False
        errors = []
        p.on("pageerror", lambda err: errors.append(str(err)))
        row = dict(id="case-87f1", owner="", language="en", action="reattempt",
                   state="uncertain", receipt="unknown", mode="human", version=2, advice="Check carrier")

        def respond(route):
            req = route.request
            kind = ("write" if req.method == "POST" else "metrics" if req.url.endswith("metrics")
                    else "queue" if req.url.endswith("cases") else "detail")
            if expired and kind == point:
                return route.fulfill(status=401)
            if kind == "metrics":
                return route.fulfill(json=dict(contacted=1, resolved=0, recovery_proxy=None,
                                               rescued_percent=None, median_resolution_seconds=None))
            if kind == "queue":
                return route.fulfill(json=[row])
            assert kind == "detail"
            route.fulfill(json=dict(version=2, events=[dict(version=2, at="2026-12-24T00:00:00Z",
                                                           role="dispatch", text="Private test event")]))

        p.route("**/desk/**", respond)
        p.goto(sys.argv[1])
        p.click("#access summary")
        for attempt in range(2):
            p.fill("#token", "synthetic-test")
            p.click("#auth button")
            p.click(".row")
            p.get_by_text("Claim case", exact=True).wait_for()
            if attempt:
                break
            expired = True
            if point == "write":
                p.get_by_text("Claim case", exact=True).click()
            elif point == "detail":
                p.click("#refresh")
            else:
                p.evaluate("poll()")
            p.locator("#token").wait_for()
            assert p.evaluate("document.activeElement.id") == "token", point
            assert not p.locator(".row,#actions button,#events li").count(), point
            assert not p.locator("#snapshot").text_content(), point
            assert not p.input_value("#token")
            expired = False
        assert not errors, errors
        p.close()
        print(point, "PASS", flush=True)
    browser.close()
