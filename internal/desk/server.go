// Package desk exposes the local operator surface independently of carrier writes.
package desk

import (
	"bytes"
	"crypto/sha256"
	"crypto/subtle"
	"embed"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"relay/internal/chat"
	"relay/internal/recovery"
	"relay/internal/typeface"
	"relay/internal/voice"
)

//go:embed index.html
var rawSource []byte

var source = typeface.Apply(rawSource)

//go:embed preview/*.mp3
var clips embed.FS

// The preview and the transactional send use the same approved copy.
var page = func() []byte {
	catalog := map[string]map[string]string{}
	for _, lang := range []string{"en", "hi", "ta", "hinglish"} {
		session := chat.Session{Language: lang}
		catalog[lang] = map[string]string{}
		for _, action := range []string{"checking", "clarify", "wait"} {
			catalog[lang][action] = session.OperatorText(action)
		}
	}
	payload, err := json.Marshal(catalog)
	if err != nil {
		panic(err)
	}
	return bytes.Replace(source, []byte("{/*approved*/}"), payload, 1)
}()

//go:embed city.webp
var city []byte

// Keep the illustration out of the reviewer payload and off the network.
//
//go:embed route.html
var gameMarkup []byte

//go:embed route.css
var gameStyle []byte

//go:embed route.js
var gameScript []byte

var landingPage = func() []byte {
	html := bytes.Replace(page, []byte("<!--route-->"), gameMarkup, 1)
	html = bytes.Replace(html, []byte("</style>"), append(gameStyle, []byte("</style>")...), 1)
	html = bytes.Replace(html, []byte("</body>"), []byte("<script>"+string(gameScript)+"</script></body>"), 1)
	return bytes.Replace(html, []byte("/*city*/"), []byte("--city:url(data:image/webp;base64,"+base64.StdEncoding.EncodeToString(city)+");"), 1)
}()

var reviewPage = func() []byte {
	scripts := map[string]map[string]string{}
	for _, lang := range []string{"en", "hi", "ta"} {
		clip, err := clips.ReadFile("preview/" + lang + ".mp3")
		if err != nil {
			panic(err)
		}
		scripts[lang] = map[string]string{"copy": voice.Preview(lang), "audio": base64.StdEncoding.EncodeToString(clip)}
	}
	payload, err := json.Marshal(scripts)
	if err != nil {
		panic(err)
	}
	return bytes.Replace(page, []byte("{/*voice*/}"), payload, 1)
}()

type Access struct{ Tenant, Actor, Token string }

func New(run recovery.Runner, access Access) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /desk/metrics", func(w http.ResponseWriter, r *http.Request) {
		m, e := run.Metrics(r.Context(), access.Tenant)
		if e != nil {
			w.WriteHeader(503)
			return
		}
		json.NewEncoder(w).Encode(m)
	})
	mux.HandleFunc("GET /desk/cases", func(w http.ResponseWriter, r *http.Request) {
		rows, e := run.DB.Query(r.Context(), recovery.QueueSQL, access.Tenant)
		if e != nil {
			w.WriteHeader(503)
			return
		}
		defer rows.Close()
		list := []map[string]any{}
		for rows.Next() {
			var id, owner, mode, action, state, receipt, advice, language string
			var v int64
			if rows.Scan(&id, &v, &owner, &mode, &action, &state, &receipt, &advice, &language) != nil {
				w.WriteHeader(503)
				return
			}
			switch {
			case mode == "suppressed":
				advice = "Contact stopped. No further messages."
			case mode == "human" && action == "-":
				advice = "Review the latest customer turn. Release clears past approvals."
			case mode == "auto" && action == "-":
				advice = "Automation active. Claim before responding."
			}
			list = append(list, map[string]any{"id": id, "version": v, "owner": owner, "mine": owner == access.Actor, "mode": mode, "state": state, "action": action, "receipt": receipt, "advice": advice, "language": language})
		}
		if rows.Err() != nil {
			w.WriteHeader(503)
			return
		}
		json.NewEncoder(w).Encode(list)
	})
	mux.HandleFunc("/desk/cases/{id}", func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		c := recovery.Case{Tenant: access.Tenant}
		if run.DB.QueryRow(ctx, "SELECT ndr,awb FROM relay_sessions WHERE tenant=$1 AND case_id=$2", c.Tenant, r.PathValue("id")).Scan(&c.NDR, &c.AWB) != nil {
			w.WriteHeader(404)
			return
		}
		if r.Method == "GET" {
			v, events, e := run.Transcript(ctx, c, access.Actor)
			if e != nil {
				w.WriteHeader(409)
				return
			}
			json.NewEncoder(w).Encode(map[string]any{"version": v, "events": events})
			return
		}
		if r.Method != "POST" {
			w.WriteHeader(405)
			return
		}
		var in struct {
			Version *int64
			Action  string
		}
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
		d.DisallowUnknownFields()
		if d.Decode(&in) != nil || d.Decode(new(any)) != io.EOF || in.Version == nil {
			w.WriteHeader(400)
			return
		}
		var e error
		switch in.Action {
		case "claim", "release":
			e = run.Handoff(ctx, c, *in.Version, access.Actor, in.Action == "claim")
		case "checking", "clarify", "wait":
			e = run.OperatorReply(ctx, c, *in.Version, access.Actor, in.Action)
		default:
			w.WriteHeader(400)
			return
		}
		if e != nil {
			w.WriteHeader(409)
			return
		}
		w.WriteHeader(204)
	})
	expected := sha256.Sum256([]byte("Bearer " + access.Token))
	enabled := len(access.Token) >= 32 && regexp.MustCompile("^[A-Za-z0-9_-]{1,48}$").MatchString(access.Actor) && access.Tenant != ""
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; font-src data:; connect-src 'self'; img-src data:; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		if (r.URL.Path == "/" || r.URL.Path == "/review") && r.Method == "GET" {
			if r.URL.Path == "/review" {
				w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; font-src data:; connect-src 'none'; img-src data:; media-src data:; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			if r.URL.Path == "/review" {
				w.Write(reviewPage)
			} else {
				w.Write(landingPage)
			}
			return
		}
		w.Header().Set("Content-Type", "application/json")
		got := sha256.Sum256([]byte(r.Header.Get("Authorization")))
		if !enabled || subtle.ConstantTimeCompare(expected[:], got[:]) != 1 {
			w.WriteHeader(401)
			return
		}
		mux.ServeHTTP(w, r)
	})
}
