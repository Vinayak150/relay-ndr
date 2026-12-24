package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"relay/internal/desk"
	"relay/internal/recovery"
)

// Exercise the actual page with a temporary Chrome profile and loopback DB.
// Only the test wrapper injects these interactions. No real account or data.
func TestDeskBrowser(t *testing.T) {
	chrome := os.Getenv("RELAY_TEST_CHROME")
	if chrome == "" || os.Getenv("RELAY_DB") == "" {
		t.Skip("opt-in Chrome smoke test")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 35*time.Second)
	defer cancel()
	db, e := pgxpool.New(ctx, os.Getenv("RELAY_DB"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if _, e = db.Exec(ctx, recovery.Schema); e != nil {
		t.Fatal(e)
	}
	raw := make([]byte, 32)
	rand.Read(raw)
	t.Setenv("RELAY_HISTORY_KEY", base64.StdEncoding.EncodeToString(raw))
	access := desk.Access{Tenant: rand.Text(), Actor: "demo", Token: rand.Text() + rand.Text()}
	run := recovery.Runner{DB: db}
	if e = seed(ctx, run, access.Tenant); e != nil {
		t.Fatal(e)
	}
	h := desk.New(run, access)
	result := make(chan string, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/result" {
			select {
			case result <- r.URL.Query().Get("step"):
			default:
			}
			return
		}
		if r.URL.Path != "/" {
			h.ServeHTTP(w, r)
			return
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, r)
		for k, v := range rec.Header() {
			w.Header()[k] = v
		}
		hook := `<script>
 (async()=>{
 let step="auth";
 const until=async f=>{for(let i=0;i<150;i++){if(f())return;await new Promise(resolve=>setTimeout(resolve,50))}throw Error(step)};
 const find=t=>[...document.querySelectorAll("button")].find(b=>b.textContent.includes(t));
 try{
 byId("token").value="` + access.Token + `";byId("auth").requestSubmit();
 await until(()=>rows.length===5);
 step="queue";
 if(document.documentElement.scrollWidth>innerWidth)throw Error(step);
 filter.value="auto";filter.onchange();
 await until(()=>queue.children.length===2);
 queue.firstChild.click();
 step="claim";await until(()=>find("Claim case"));find("Claim case").click();
 await until(()=>!writing&&!polling&&!loading&&!stale&&find("Checking shipment"));
 byId("refresh").click();
 step="preview";await until(()=>find("Checking shipment"));
 const priorCount=document.querySelectorAll('#events [data-role=operator]').length;
 find("Checking shipment").click();
 const copy=byId("previewCopy").textContent;
 if(!review.open||!copy||writing||document.querySelectorAll('#events [data-role=operator]').length!==priorCount)throw Error(step);
 step="reply";byId("sendApproved").click();
 await until(()=>!writing&&!polling&&!loading&&!stale&&byId("events").textContent.includes("operator"));
 const sent=document.querySelectorAll('#events [data-role=operator] p');
 if(sent.length!==priorCount+1||sent[sent.length-1].textContent!==copy)throw Error(step);
 byId("refresh").click();step="release";await until(()=>find("Release case")&&byId("events").textContent.includes("operator"));
 find("Release case").click();await until(()=>!writing&&!polling&&!loading&&!stale&&find("Claim case")&&!find("Release case"));
 step="ok"
 }finally{await fetch("/result?step="+step)}
 })()</script>`
		w.Write([]byte(strings.Replace(rec.Body.String(), "</body>", hook+"</body>", 1)))
	}))
	defer srv.Close()
	for _, size := range []string{"1280,820", "390,840"} {
		sub, stop := context.WithCancel(ctx)
		cmd := exec.CommandContext(sub, chrome, "--headless", "--disable-background-networking", "--disable-sync", "--no-first-run", "--no-default-browser-check", "--user-data-dir="+t.TempDir(), "--window-size="+size, srv.URL)
		if e = cmd.Start(); e != nil {
			stop()
			t.Fatal(e)
		}
		var step string
		select {
		case step = <-result:
		case <-ctx.Done():
			step = "timeout"
		}
		stop()
		cmd.Wait()
		if step != "ok" {
			t.Fatal(size, step)
		}
		t.Log("queue, claim, operator reply, release", size)
	}
}
