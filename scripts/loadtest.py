"""Навантаження (G9, крок 7): 30 учнів одночасно входять, зберігають відповіді й здають завдання.

Лише для тестового стеку з тимчасовими акаунтами load1…load30@klitynka.test (пароль
`password`), не для бази з людьми. Порядок і результат локального прогону — у
docs/IMPLEMENTATION_PLAN.md (G9, крок 7).

  python3 -I scripts/loadtest.py setup <адреса> <код_групи>   # вхід і вступ по черзі
  # ≥ 1 хв пауза: вхід обмежено 30 на хвилину з однієї IP
  python3 -I scripts/loadtest.py run <адреса> <plan.json>     # усі 30 одночасно

plan.json: {"users": [{"email": ..., "submission": id}], "answers": {"<problem_id>": значення}}
"""
import http.cookiejar
import json
import statistics
import sys
import threading
import time
import urllib.error
import urllib.parse
import urllib.request


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *args, **kwargs):
        return None


class Client:
    def __init__(self, base):
        self.base = base
        self.jar = http.cookiejar.CookieJar()
        self.opener = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(self.jar), NoRedirect)

    def xsrf(self):
        for c in self.jar:
            if c.name == "XSRF-TOKEN":
                return urllib.parse.unquote(c.value)
        return ""

    def request(self, method, path, data=None, json_body=None, headers=None):
        h = {"X-XSRF-TOKEN": self.xsrf(), "Referer": self.base + "/"}
        body = None
        if json_body is not None:
            body = json.dumps(json_body).encode()
            h["Content-Type"] = "application/json"
            h["Accept"] = "application/json"
        elif data is not None:
            body = urllib.parse.urlencode(data).encode()
            h["Content-Type"] = "application/x-www-form-urlencoded"
        h.update(headers or {})
        req = urllib.request.Request(self.base + path, data=body, method=method, headers=h)
        start = time.perf_counter()
        try:
            with self.opener.open(req, timeout=30) as r:
                r.read()
                status, location = r.status, r.headers.get("Location")
        except urllib.error.HTTPError as e:
            e.read()
            status, location = e.code, e.headers.get("Location")
        return status, location, (time.perf_counter() - start) * 1000

    def login(self, email):
        self.request("GET", "/login")
        status, location, ms = self.request("POST", "/login", data={"email": email, "password": "password"})
        ok = status in (302, 303) and location and "/login" not in location
        return ok, status, location, ms


def setup(base, code):
    for n in range(1, 31):
        c = Client(base)
        ok, status, location, _ = c.login(f"load{n}@klitynka.test")
        if not ok:
            print(f"load{n}: вхід не вдався {status} {location}")
            continue
        status, location, _ = c.request("POST", "/join", data={"code": code})
        print(f"load{n}: join {status} → {location}")


def run(base, plan_path):
    plan = json.load(open(plan_path))
    users = plan["users"]
    barrier = threading.Barrier(len(users))
    results = []
    lock = threading.Lock()

    def student(u):
        c = Client(base)
        rec = {"email": u["email"], "steps": []}

        def step(name, status, ms, ok):
            rec["steps"].append((name, status, round(ms), ok))

        barrier.wait()
        t0 = time.perf_counter()
        ok, status, location, ms = c.login(u["email"])
        step("login", status, ms, ok)
        if ok:
            sid = u["submission"]
            status, _, ms = c.request("GET", f"/submissions/{sid}")
            step("page", status, ms, status == 200)
            for pid, value in plan["answers"].items():
                status, _, ms = c.request("PUT", f"/submissions/{sid}/answers/{pid}", json_body={"value": value})
                step("answer", status, ms, status in (200, 204))
            status, location, ms = c.request("POST", f"/submissions/{sid}/submit", headers={"X-Inertia": "true"})
            step("submit", status, ms, status in (302, 303, 409) or (status == 200))
        rec["total_ms"] = round((time.perf_counter() - t0) * 1000)
        with lock:
            results.append(rec)

    threads = [threading.Thread(target=student, args=(u,)) for u in users]
    wall = time.perf_counter()
    for t in threads:
        t.start()
    for t in threads:
        t.join()
    wall = (time.perf_counter() - wall) * 1000

    by_step = {}
    failures = []
    for r in results:
        for name, status, ms, ok in r["steps"]:
            by_step.setdefault(name, []).append(ms)
            if not ok:
                failures.append((r["email"], name, status))
    print(f"учнів: {len(results)}, весь прогін: {round(wall)} мс")
    for name, values in by_step.items():
        values.sort()
        p95 = values[max(0, int(len(values) * 0.95) - 1)]
        print(f"  {name:7} n={len(values):3}  медіана {statistics.median(values):6.0f} мс  p95 {p95:6} мс  макс {values[-1]:6} мс")
    totals = sorted(r["total_ms"] for r in results)
    print(f"  учень від входу до здачі: медіана {statistics.median(totals):.0f} мс, макс {totals[-1]} мс")
    print(f"невдалих кроків: {len(failures)}")
    for f in failures[:20]:
        print("  ", f)


if __name__ == "__main__":
    if sys.argv[1] == "setup":
        setup(sys.argv[2], sys.argv[3])
    else:
        run(sys.argv[2], sys.argv[3])
