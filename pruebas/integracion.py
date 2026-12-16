import os
import shutil
import subprocess
import tempfile
import time
from pathlib import Path

from playwright.sync_api import sync_playwright

base = Path(tempfile.mkdtemp())
resolve = base / "Resolve.exe"
shutil.copy("/bin/sleep", resolve)
app = subprocess.Popen(
    [os.environ["CORTE_BIN"], "--watch"],
    env={**os.environ, "CORTE_TESTDIR": str(base)},
    stdout=subprocess.PIPE,
    text=True,
)
try:
    time.sleep(0.5)
    assert not (base / "abrir").exists()
    proc = subprocess.Popen([str(resolve), "80"])
    url = app.stdout.readline().strip()
    print("watch started after process launch", url.startswith("http://127.0.0.1:"))
    with sync_playwright() as pw:
        b = pw.chromium.launch(executable_path=os.environ.get("CHROMIUM"))
        p = b.new_page(viewport={"width": 1280, "height": 865})
        p.set_default_timeout(3000)
        errors = []
        p.on("pageerror", lambda e: errors.append(str(e)))
        p.goto(url)

        def click(a, v=None):
            p.locator(
                ("dialog " if p.locator("dialog[open]").count() else "")
                + '[data-act="'
                + a
                + '"]'
                + ("" if v is None else '[data-val="' + str(v) + '"]')
            ).first.click()
            p.wait_for_timeout(125)

        def submit():
            p.locator("dialog [type=submit]").click()
            p.wait_for_timeout(150)

        def state():
            return p.evaluate("S")

        def curr():
            return p.evaluate("current()")

        def settime(i, sec):
            click("time", i)
            for j, x in enumerate((sec // 3600, sec // 60 % 60, sec % 60)):
                p.fill("#d" + str(j), str(x))
            submit()

        p.wait_for_selector(".resolve.on")
        click("new", 1)
        p.fill("#name", "Última ronda")
        p.locator("summary").click()
        p.locator('input.phase[value="6"]').check()
        submit()
        assert len(curr()["Steps"]) == 9
        click("start")
        p.wait_for_timeout(1150)
        click("done")
        p.wait_for_timeout(1400)
        click("note")
        p.fill("#note", "Pendiente de ajustar el volumen y revisar los subtítulos.")
        proc.terminate()
        proc.wait()
        p.wait_for_selector(".st2", timeout=4500)
        submit()
        assert curr()["Note"].startswith("Pendiente")
        assert curr()["Status"] == "En pausa"
        s1 = curr()["Steps"]
        p.wait_for_timeout(1200)
        assert s1 == curr()["Steps"] and s1[0]["Ms"] >= 1000 and s1[1]["Ms"] >= 1000
        print(
            "Automatic pause, phase split and notes OK",
            [(i["Key"], i["Ms"]) for i in s1[:2]],
        )
        proc = subprocess.Popen([str(resolve), "60"])
        assert app.stdout.readline().strip() == url
        p.wait_for_selector(".resolve.on")
        assert curr()["Status"] == "En pausa"
        print("resolve restart safe")
        click("options")
        click("steps")
        p.locator('input.phase[value="6"]').uncheck()
        submit()
        assert len(curr()["Steps"]) == 8
        settime(0, 1800)
        settime(1, 5400)
        click("done")
        click("skip")
        click("skip")
        settime(4, 900)
        click("done")
        click("skip")
        click("skip")
        click("finish")
        submit()
        assert p.locator("#problem").inner_text() != ""
        p.fill("#d1", "1")
        p.fill("#d2", "30")
        submit()
        assert curr()["Status"] == "Finalizado"
        id = curr()["ID"]
        q = state()["Quotes"][id]
        print("Quote after 2 h 15 min and 90 final seconds", q)
        assert q["Hour"] == 4250 and q["Minute"] == 1500
        assert "28,34" in p.inner_text(".advice")
        click("quote")
        click("close")
        click("publish")
        assert curr()["Status"] == "Publicado"
        click("rates")
        p.fill("#r0Hour", "38.50")
        submit()
        assert state()["Quotes"][id] == q
        click("settings")
        with p.expect_download() as file:
            click("export")
        file.value.save_as(base / "copy.json")
        click("close")
        click("new")
        p.fill("#name", "Proyecto 2")
        submit()
        click("settings")
        with p.expect_file_chooser() as picker:
            click("import")
        picker.value.set_files(base / "copy.json")
        p.wait_for_selector(".danger")
        submit()
        assert len(state()["Book"]["Projects"]) == 1 and state()["Quotes"][id] == q
        print("backup and restore OK")
        click("reopen")
        submit()
        click("back")
        assert curr()["Status"] == "En pausa"
        click("new")
        p.fill("#name", "Midnight · Vol. 02")
        submit()
        click("start")
        p.wait_for_timeout(1200)
        p.locator('[data-act=select][data-val="' + id + '"]').first.click()
        click("start")
        submit()
        assert (
            curr()["Status"] == "En producción"
            and state()["Book"]["Projects"][0]["Status"] == "En pausa"
        )
        click("pause")
        print("switch, reopen, prices OK")
        assert not errors, errors
        print("no script errors")
        b.close()
finally:
    if "proc" in globals() and proc.poll() is None:
        proc.terminate()
        proc.wait()
    app.terminate()
    app.wait(timeout=4)
    shutil.rmtree(base)
