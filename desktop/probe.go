package main

import (
	"bytes"
	_ "embed"
	"io"
	"log"
	"net/http"
	"strings"
)

//go:embed fit_probe.js
var fitProbeSource string

// fitProbeSend posts the measurement, then falls back to a GET the asset
// server always forwards. Wails only promises GET for the page itself.
const fitProbeSend = `(function () {
  function post(report) {
    fetch("/__fit", {method: "POST", body: report}).then(function (res) {
      if (!res.ok) throw new Error("status");
    }).catch(function () {
      fetch("/__fit?report=" + encodeURIComponent(report)).catch(function () {});
    });
  }
  function send(tag) {
    var report;
    try {
      report = fitProbe(1024, 600);
      report.tag = tag;
      report = JSON.stringify(report);
    } catch (err) {
      report = JSON.stringify({tag: tag, bad: [{kind: "probe", error: String(err)}]});
    }
    post(report);
  }
  function run() {
    send("top");
    var scroller = fitScroller();
    var down = document.querySelector("[data-scroll-down]");
    var timeline = /timeline/i.test(document.title);
    if (timeline && down && scroller.scrollHeight > scroller.clientHeight + 1) {
      setTimeout(function () {
        down.click();
        setTimeout(function () { send("down"); }, 800);
      }, 1600);
    }
    if (scroller.scrollHeight > scroller.clientHeight + 1) {
      setTimeout(function () {
        scroller.scrollTop = scroller.scrollHeight;
        setTimeout(function () { send("bottom"); }, 250);
      }, 3600);
    }
  }
  if (document.readyState === "complete") setTimeout(run, 200);
  else window.addEventListener("load", function () { setTimeout(run, 200); });
})();`

// withFitProbe injects the layout measurement into HTML responses and logs
// the webview's report. It is active only when FLIGHT_TRACKER_FIT_PROBE=1,
// so a normal desktop launch does not add the script.
func withFitProbe(next http.Handler) http.Handler {
	markup := []byte("<script>\n" + fitProbeSource + "\n" + fitProbeSend + "\n</script>")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/__fit" {
			reportFitProbe(w, r)
			return
		}
		rec := &probeCapture{header: make(http.Header), status: http.StatusOK}
		next.ServeHTTP(rec, r)
		body := rec.buf.Bytes()
		if strings.Contains(rec.header.Get("Content-Type"), "text/html") {
			if i := bytes.LastIndex(body, []byte("</body>")); i >= 0 {
				body = append(append(append([]byte{}, body[:i]...), markup...), body[i:]...)
			}
		}
		for key, values := range rec.header {
			for _, value := range values {
				w.Header().Add(key, value)
			}
		}
		w.Header().Del("Content-Length")
		w.WriteHeader(rec.status)
		_, _ = w.Write(body)
	})
}

func reportFitProbe(w http.ResponseWriter, r *http.Request) {
	raw := r.URL.Query().Get("report")
	if raw == "" && r.Body != nil {
		buf, _ := io.ReadAll(io.LimitReader(r.Body, 1<<16))
		raw = string(buf)
	}
	log.Printf("fit-probe %s", strings.TrimSpace(raw))
	w.WriteHeader(http.StatusNoContent)
}

type probeCapture struct {
	header http.Header
	status int
	buf    bytes.Buffer
}

func (c *probeCapture) Header() http.Header { return c.header }

func (c *probeCapture) WriteHeader(status int) { c.status = status }

func (c *probeCapture) Write(p []byte) (int, error) { return c.buf.Write(p) }
