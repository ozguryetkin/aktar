// Aktar — Özgür Yetkin tarafından geliştirildi. MIT lisansı.
//
// Aktar: bilgisayar <-> telefon arasında, kalite kaybı olmadan, yerel ağda dosya aktarımı.
//
// Bilgisayarda çalışır, QR kod gösterir. Telefon QR'ı okutup tarayıcıdan bağlanır.
// Dosyalar yeniden kodlanmadan, bayt bayt aktarılır. Hiçbir veri internete çıkmaz.
package main

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"embed"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"math/big"
	"mime"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	qrcode "github.com/skip2/go-qrcode"
)

//go:embed web
var webFS embed.FS

var indexHTML []byte

func init() {
	b, err := webFS.ReadFile("web/index.html")
	if err != nil {
		panic(err)
	}
	indexHTML = b
}

const (
	cookieName   = "aktar_s"
	tokenTTL     = 15 * time.Minute
	sessionTTL   = 8 * time.Hour
	maxChunkSize = 64 << 20 // tek istekte en fazla 64 MB (istemci 8 MB'lık parçalar yollar)
)

var idRe = regexp.MustCompile(`^[A-Za-z0-9_-]{8,64}$`)

type server struct {
	recvDir, sendDir string
	port             int
	https            bool
	ips              []string

	mu       sync.Mutex
	token    string
	tokenAt  time.Time
	tokenGen int
	ip       string
	sessions map[string]time.Time
	done     map[string]string // yükleme id -> son dosya adı

	// Bu bilgisayardaki arayüz sekmesi kapanınca programın da kapanması için.
	started  time.Time
	hostSeen bool
	lastHost time.Time
	byeAt    time.Time
	busy     atomic.Int32 // sürmekte olan yükleme/indirme sayısı
}

func (s *server) touchHost() {
	s.hostSeen = true
	s.lastHost = time.Now()
	s.byeAt = time.Time{}
}

// handleBye: arayüz sekmesi kapanırken tarayıcı bunu bildirir (sendBeacon).
func (s *server) handleBye(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	s.byeAt = time.Now()
	s.mu.Unlock()
	w.WriteHeader(204)
}

// watchHost: arayüz sekmesi kapandıysa (ve aktarım sürmüyorsa) programı sonlandırır.
func (s *server) watchHost() {
	const grace = 10 * time.Second      // sayfa yenilemeye tolerans
	const silence = 3 * time.Minute     // sinyal tamamen kesildiyse
	const neverOpened = 3 * time.Minute // arayüz hiç açılmadıysa
	for range time.Tick(2 * time.Second) {
		if s.busy.Load() > 0 {
			continue
		}
		s.mu.Lock()
		now := time.Now()
		quit := false
		switch {
		case !s.hostSeen:
			quit = now.Sub(s.started) > neverOpened
		case !s.byeAt.IsZero():
			quit = now.Sub(s.byeAt) > grace
		default:
			quit = now.Sub(s.lastHost) > silence
		}
		s.mu.Unlock()
		if quit {
			fmt.Println("  Arayüz kapandı, Aktar da kapanıyor.")
			os.Exit(0)
		}
	}
}

func randHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		log.Fatal(err)
	}
	return hex.EncodeToString(b)
}

// ---------- oturum / eşleşme ----------

func isLoopback(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return false
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// s.mu kilitliyken çağrılır.
func (s *server) rotate() {
	s.token = randHex(16)
	s.tokenAt = time.Now()
	s.tokenGen++
}

func (s *server) ensureToken() {
	if s.token == "" || time.Since(s.tokenAt) > tokenTTL {
		s.rotate()
	}
}

func (s *server) pruneSessions() {
	for k, t := range s.sessions {
		if time.Since(t) > sessionTTL {
			delete(s.sessions, k)
		}
	}
}

func (s *server) pairURL() string {
	scheme := "https"
	if !s.https {
		scheme = "http"
	}
	return fmt.Sprintf("%s://%s:%d/?t=%s", scheme, s.ip, s.port, s.token)
}

// "host" (bu bilgisayar), "device" (QR ile eşleşmiş cihaz) ya da "" (yetkisiz).
func (s *server) role(r *http.Request) string {
	if isLoopback(r) {
		return "host"
	}
	c, err := r.Cookie(cookieName)
	if err != nil {
		return ""
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.sessions[c.Value]
	if !ok {
		return ""
	}
	if time.Since(t) > sessionTTL {
		delete(s.sessions, c.Value)
		return ""
	}
	return "device"
}

func (s *server) auth(h func(http.ResponseWriter, *http.Request, string)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		role := s.role(r)
		if role == "" {
			http.Error(w, "yetkisiz", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		h(w, r, role)
	}
}

func (s *server) hostOnly(h func(http.ResponseWriter, *http.Request)) http.HandlerFunc {
	return s.auth(func(w http.ResponseWriter, r *http.Request, role string) {
		if role != "host" {
			http.Error(w, "yasak", http.StatusForbidden)
			return
		}
		h(w, r)
	})
}

// Yetkisiz/süresi dolmuş QR sayfası. Metinler /i18n/<dil>.json dosyalarından, tarayıcı diline göre gelir.
func gatePage(kind string) string {
	title, text, hint := "Connection needed",
		"To open this page, scan the <b>QR code</b> shown in the Aktar app on the computer with your phone camera.",
		"The QR code works once and expires quickly. If it expired, create a new one on the computer."
	if kind == "exp" {
		title, text, hint = "QR code expired or already used",
			"A new QR code is shown in the <b>Aktar</b> app on the computer. Scan it again with your phone camera.",
			"Typing this address by hand or opening an old link won't work; each QR works only once."
	}
	return `<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>Aktar</title><body style="font-family:system-ui,sans-serif;max-width:420px;margin:15vh auto;padding:0 24px;text-align:center;line-height:1.5">
<h2 id="t">` + title + `</h2><p id="x">` + text + `</p><p id="h" style="color:#888;font-size:14px">` + hint + `</p>
<script>(async()=>{const K="` + kind + `";let c=[];try{c.push(localStorage.getItem("aktar_lang")||"")}catch(e){}
for(const x of navigator.languages||[navigator.language])c.push((x||"").slice(0,2).toLowerCase());c.push("en");
for(const l of c){if(!/^[a-z]{2}$/.test(l))continue;try{const r=await fetch("/i18n/"+l+".json");if(!r.ok)continue;const d=await r.json();
const q=K==="exp"?["expTitle","expText_h","expHint"]:["gateTitle","gateText_h","gateHint"];
document.getElementById("t").textContent=d[q[0]];document.getElementById("x").innerHTML=d[q[1]];document.getElementById("h").textContent=d[q[2]];document.documentElement.lang=l;return}catch(e){}}})()</script></body></html>`
}

// Dil dosyaları herkese açıktır (uygulama metinleri, gizli bir şey içermez); yalnızca <kod>.json sunulur.
func i18nHandler() http.Handler {
	sub, err := fs.Sub(webFS, "web/i18n")
	if err != nil {
		panic(err)
	}
	fileServer := http.FileServer(http.FS(sub))
	return http.StripPrefix("/i18n/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := r.URL.Path
		if !strings.HasSuffix(n, ".json") || strings.Contains(n, "/") {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-cache")
		fileServer.ServeHTTP(w, r)
	}))
}

// assetsHandler: simgeler (favicon vb.) için herkese açık, yalnızca web/assets altındaki dosyalar.
func assetsHandler() http.Handler {
	sub, err := fs.Sub(webFS, "web/assets")
	if err != nil {
		return http.NotFoundHandler()
	}
	h := http.StripPrefix("/assets/", http.FileServer(http.FS(sub)))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=86400")
		h.ServeHTTP(w, r)
	})
}

func (s *server) handleRoot(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	tokenBad := false
	if t := r.URL.Query().Get("t"); t != "" && !isLoopback(r) {
		s.mu.Lock()
		s.ensureToken()
		ok := subtle.ConstantTimeCompare([]byte(t), []byte(s.token)) == 1
		var sid string
		if ok {
			sid = randHex(16)
			s.sessions[sid] = time.Now()
			s.rotate() // QR tek kullanımlık: bir sonraki cihaz için yenisi üretilir
		}
		s.mu.Unlock()
		if ok {
			// Lax: Strict çerez, başka uygulamadan (QR okutucu) gelen yönlendirmelerde gönderilmeyebilir.
			http.SetCookie(w, &http.Cookie{
				Name: cookieName, Value: sid, Path: "/", HttpOnly: true,
				Secure: r.TLS != nil, SameSite: http.SameSiteLaxMode,
				MaxAge: int(sessionTTL.Seconds()),
			})
			// Yönlendirme yok: çerez ve sayfa aynı yanıtta gelir. Adres çubuğundaki anahtar temizlenir.
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			w.Write(bytes.Replace(indexHTML, []byte("</body>"),
				[]byte("<script>history.replaceState(null,'','/')</script></body>"), 1))
			return
		}
		tokenBad = true
	}
	if s.role(r) == "" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusUnauthorized)
		if tokenBad {
			io.WriteString(w, gatePage("exp"))
		} else {
			io.WriteString(w, gatePage("gate"))
		}
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Write(indexHTML)
}

// ---------- API ----------

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func (s *server) handleState(w http.ResponseWriter, r *http.Request, role string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensureToken()
	s.pruneSessions()
	st := map[string]any{"role": role, "https": s.https}
	if role == "host" {
		s.touchHost()
		st["ips"] = s.ips
		st["ip"] = s.ip
		st["url"] = s.pairURL()
		st["gen"] = s.tokenGen
		st["devices"] = len(s.sessions)
		st["recvDir"] = s.recvDir
		st["sendDir"] = s.sendDir
		inc, incBytes := 0, int64(0)
		if entries, err := os.ReadDir(s.recvDir); err == nil {
			for _, e := range entries {
				n := e.Name()
				if !strings.HasPrefix(n, ".aktar-") || !strings.HasSuffix(n, ".part") {
					continue
				}
				if info, err := e.Info(); err == nil && time.Since(info.ModTime()) < 6*time.Second {
					inc++
					incBytes += info.Size()
				}
			}
		}
		st["incoming"] = inc
		st["incomingBytes"] = incBytes
	}
	writeJSON(w, 200, st)
}

func (s *server) handleQR(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	s.ensureToken()
	u := s.pairURL()
	s.mu.Unlock()
	png, err := qrcode.Encode(u, qrcode.Medium, 400)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Write(png)
}

func (s *server) handlePairNew(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST gerekli", 405)
		return
	}
	s.mu.Lock()
	if ip := r.URL.Query().Get("ip"); ip != "" {
		for _, c := range s.ips {
			if c == ip {
				s.ip = ip
			}
		}
	}
	s.rotate()
	s.mu.Unlock()
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *server) handleRevoke(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST gerekli", 405)
		return
	}
	s.mu.Lock()
	s.sessions = map[string]time.Time{}
	s.rotate()
	s.mu.Unlock()
	writeJSON(w, 200, map[string]bool{"ok": true})
}

type fileInfo struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
	Mod  int64  `json:"mod"`
}

func listDir(dir string) []fileInfo {
	out := []fileInfo{}
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		info, err := e.Info()
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		out = append(out, fileInfo{e.Name(), info.Size(), info.ModTime().Unix()})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Mod > out[j].Mod })
	return out
}

// d: "send" (bilgisayardan telefona) ya da "recv" (telefondan gelenler). Cihazlar yalnızca "send" görür.
func (s *server) dirFor(role, d string) string {
	switch {
	case d == "send":
		return s.sendDir
	case d == "recv" && role == "host":
		return s.recvDir
	}
	return ""
}

func (s *server) handleFiles(w http.ResponseWriter, r *http.Request, role string) {
	res := map[string]any{"send": listDir(s.sendDir)}
	if role == "host" {
		res["recv"] = listDir(s.recvDir)
	}
	writeJSON(w, 200, res)
}

var winReserved = map[string]bool{"CON": true, "PRN": true, "AUX": true, "NUL": true,
	"COM1": true, "COM2": true, "COM3": true, "COM4": true, "LPT1": true, "LPT2": true, "LPT3": true}

func cleanName(n string) string {
	n = strings.ReplaceAll(n, "\\", "/")
	if i := strings.LastIndex(n, "/"); i >= 0 {
		n = n[i+1:]
	}
	n = strings.Map(func(r rune) rune {
		if r < 32 || strings.ContainsRune(`<>:"|?*`, r) {
			return '_'
		}
		return r
	}, n)
	n = strings.Trim(n, " .")
	if n == "" {
		n = "dosya"
	}
	if rs := []rune(n); len(rs) > 180 {
		ext := filepath.Ext(n)
		if len([]rune(ext)) > 20 {
			ext = ""
		}
		n = string(rs[:180-len([]rune(ext))]) + ext
	}
	base := strings.ToUpper(strings.TrimSuffix(n, filepath.Ext(n)))
	if winReserved[base] {
		n = "_" + n
	}
	return n
}

func uniqueName(dir, name string) string {
	ext := filepath.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	cand := name
	for i := 1; ; i++ {
		if _, err := os.Stat(filepath.Join(dir, cand)); os.IsNotExist(err) {
			return cand
		}
		cand = fmt.Sprintf("%s (%d)%s", stem, i, ext)
	}
}

func (s *server) uploadDest(role string) string {
	if role == "host" {
		return s.sendDir // bilgisayardan eklenenler telefona gidecekler klasörüne
	}
	return s.recvDir // telefondan gelenler
}

// Parçalı, devam ettirilebilir yükleme: her parça mevcut .part dosyasının sonuna eklenir.
func (s *server) handleUpload(w http.ResponseWriter, r *http.Request, role string) {
	s.busy.Add(1)
	defer s.busy.Add(-1)
	if r.Method != http.MethodPost {
		http.Error(w, "POST gerekli", 405)
		return
	}
	q := r.URL.Query()
	id := q.Get("id")
	if !idRe.MatchString(id) {
		http.Error(w, "geçersiz id", 400)
		return
	}
	offset, err := strconv.ParseInt(q.Get("offset"), 10, 64)
	if err != nil || offset < 0 {
		http.Error(w, "geçersiz offset", 400)
		return
	}
	name := cleanName(q.Get("name"))
	final := q.Get("final") == "1"
	dest := s.uploadDest(role)
	if err := os.MkdirAll(dest, 0o755); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	part := filepath.Join(dest, ".aktar-"+id+".part")
	f, err := os.OpenFile(part, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer f.Close()
	st, _ := f.Stat()
	size := st.Size()
	if offset == 0 && size > 0 {
		f.Truncate(0)
		size = 0
	}
	if offset != size {
		writeJSON(w, http.StatusConflict, map[string]int64{"size": size})
		return
	}
	f.Seek(0, io.SeekEnd)
	if _, err := io.Copy(f, http.MaxBytesReader(w, r.Body, maxChunkSize)); err != nil {
		http.Error(w, "yükleme kesildi: "+err.Error(), 400)
		return
	}
	st, _ = f.Stat()
	if !final {
		writeJSON(w, 200, map[string]int64{"size": st.Size()})
		return
	}
	f.Close()
	final2 := uniqueName(dest, name)
	if err := os.Rename(part, filepath.Join(dest, final2)); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	s.mu.Lock()
	s.done[id] = final2
	s.mu.Unlock()
	writeJSON(w, 200, map[string]any{"size": st.Size(), "name": final2})
}

func (s *server) handleUploadStatus(w http.ResponseWriter, r *http.Request, role string) {
	id := r.URL.Query().Get("id")
	if !idRe.MatchString(id) {
		http.Error(w, "geçersiz id", 400)
		return
	}
	s.mu.Lock()
	name, done := s.done[id]
	s.mu.Unlock()
	if done {
		writeJSON(w, 200, map[string]any{"done": true, "name": name})
		return
	}
	var size int64
	if st, err := os.Stat(filepath.Join(s.uploadDest(role), ".aktar-"+id+".part")); err == nil {
		size = st.Size()
	}
	writeJSON(w, 200, map[string]any{"done": false, "size": size})
}

func (s *server) handleUploadCancel(w http.ResponseWriter, r *http.Request, role string) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST gerekli", 405)
		return
	}
	id := r.URL.Query().Get("id")
	if !idRe.MatchString(id) {
		http.Error(w, "geçersiz id", 400)
		return
	}
	os.Remove(filepath.Join(s.uploadDest(role), ".aktar-"+id+".part"))
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// 24 saatten eski, yarım kalmış yükleme artıklarını siler.
func cleanStale(dir string) {
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		n := e.Name()
		if e.IsDir() || !strings.HasPrefix(n, ".aktar-") || !strings.HasSuffix(n, ".part") {
			continue
		}
		if info, err := e.Info(); err == nil && time.Since(info.ModTime()) > 24*time.Hour {
			os.Remove(filepath.Join(dir, n))
		}
	}
}

func (s *server) resolveFile(role string, q map[string][]string) (string, string, bool) {
	get := func(k string) string {
		if v := q[k]; len(v) > 0 {
			return v[0]
		}
		return ""
	}
	dir := s.dirFor(role, get("d"))
	name := filepath.Base(strings.ReplaceAll(get("name"), "\\", "/"))
	if dir == "" || name == "" || name == "." || strings.HasPrefix(name, ".") {
		return "", "", false
	}
	return dir, name, true
}

func (s *server) handleDownload(w http.ResponseWriter, r *http.Request, role string) {
	s.busy.Add(1)
	defer s.busy.Add(-1)
	dir, name, ok := s.resolveFile(role, r.URL.Query())
	if !ok {
		http.NotFound(w, r)
		return
	}
	f, err := os.Open(filepath.Join(dir, name))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, name, st.ModTime(), f) // Range desteği: yarım kalan indirme devam eder
}

func (s *server) handleDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "DELETE gerekli", 405)
		return
	}
	dir, name, ok := s.resolveFile("host", r.URL.Query())
	if !ok {
		http.NotFound(w, r)
		return
	}
	if err := os.Remove(filepath.Join(dir, name)); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *server) handleOpen(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST gerekli", 405)
		return
	}
	dir := s.dirFor("host", r.URL.Query().Get("d"))
	if dir == "" {
		http.NotFound(w, r)
		return
	}
	os.MkdirAll(dir, 0o755)
	openPath(dir)
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func openPath(p string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("explorer", p)
	case "darwin":
		cmd = exec.Command("open", p)
	default:
		cmd = exec.Command("xdg-open", p)
	}
	if cmd.Start() == nil {
		go cmd.Wait()
	}
}

func openBrowser(u string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", u)
	case "darwin":
		cmd = exec.Command("open", u)
	default:
		cmd = exec.Command("xdg-open", u)
	}
	if cmd.Start() == nil {
		go cmd.Wait()
	}
}

// ---------- ağ / sertifika ----------

func localIPs() []string {
	skip := []string{"vethernet", "virtualbox", "vmware", "docker", "veth", "br-", "utun", "awdl", "llw", "vboxnet", "hyper-v", "wsl", "tailscale", "zerotier"}
	collect := func(filter bool) []string {
		var out []string
		ifs, _ := net.Interfaces()
		for _, ifc := range ifs {
			if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagLoopback != 0 {
				continue
			}
			lname := strings.ToLower(ifc.Name)
			bad := false
			for _, k := range skip {
				if strings.Contains(lname, k) {
					bad = true
				}
			}
			if filter && bad {
				continue
			}
			addrs, _ := ifc.Addrs()
			for _, a := range addrs {
				ipn, ok := a.(*net.IPNet)
				if !ok {
					continue
				}
				ip := ipn.IP.To4()
				if ip == nil || ip.IsLinkLocalUnicast() || ip.IsLoopback() {
					continue
				}
				out = append(out, ip.String())
			}
		}
		return out
	}
	ips := collect(true)
	if len(ips) == 0 {
		ips = collect(false)
	}
	rank := func(s string) int {
		ip := net.ParseIP(s).To4()
		switch {
		case ip[0] == 192 && ip[1] == 168:
			return 0
		case ip[0] == 10:
			return 1
		case ip[0] == 172 && ip[1] >= 16 && ip[1] <= 31:
			return 2
		}
		return 3
	}
	sort.SliceStable(ips, func(i, j int) bool { return rank(ips[i]) < rank(ips[j]) })
	return ips
}

func loadCert(ips []string) (tls.Certificate, error) {
	cfgDir, err := os.UserConfigDir()
	if err != nil {
		cfgDir = os.TempDir()
	}
	dir := filepath.Join(cfgDir, "aktar")
	certP, keyP := filepath.Join(dir, "cert.pem"), filepath.Join(dir, "key.pem")

	if c, err := tls.LoadX509KeyPair(certP, keyP); err == nil {
		if leaf, err := x509.ParseCertificate(c.Certificate[0]); err == nil && time.Until(leaf.NotAfter) > 30*24*time.Hour {
			covers := true
			for _, s := range ips {
				found := false
				for _, a := range leaf.IPAddresses {
					if a.Equal(net.ParseIP(s)) {
						found = true
					}
				}
				covers = covers && found
			}
			if covers {
				return c, nil
			}
		}
	}

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return tls.Certificate{}, err
	}
	serial, _ := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 100))
	tpl := &x509.Certificate{
		SerialNumber: serial,
		Subject:      pkix.Name{CommonName: "Aktar", Organization: []string{"Aktar (yerel)"}},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(365 * 24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames:     []string{"localhost"},
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("::1")},
	}
	for _, s := range ips {
		tpl.IPAddresses = append(tpl.IPAddresses, net.ParseIP(s))
	}
	der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, &key.PublicKey, key)
	if err != nil {
		return tls.Certificate{}, err
	}
	kb, _ := x509.MarshalECPrivateKey(key)
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: kb})
	if os.MkdirAll(dir, 0o700) == nil {
		os.WriteFile(certP, certPEM, 0o600)
		os.WriteFile(keyP, keyPEM, 0o600)
	}
	return tls.X509KeyPair(certPEM, keyPEM)
}

func secure(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hd := w.Header()
		hd.Set("X-Content-Type-Options", "nosniff")
		hd.Set("Referrer-Policy", "no-referrer")
		hd.Set("X-Frame-Options", "DENY")
		hd.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data: blob:; style-src 'self' 'unsafe-inline'; script-src 'self' 'unsafe-inline'; frame-ancestors 'none'")
		h.ServeHTTP(w, r)
	})
}

func main() {
	home, _ := os.UserHomeDir()
	dir := flag.String("dir", filepath.Join(home, "Aktar"), "dosyaların tutulacağı ana klasör")
	port := flag.Int("port", 8443, "dinlenecek port (doluysa sonrakiler denenir)")
	noBrowser := flag.Bool("no-browser", false, "tarayıcıyı otomatik açma")
	keep := flag.Bool("keep", false, "tarayıcı sekmesi kapanınca programı kapatma")
	plain := flag.Bool("http", false, "HTTPS yerine şifresiz HTTP kullan (sertifika uyarısı çıkmaz ama trafik şifrelenmez)")
	flag.Parse()

	s := &server{
		recvDir:  filepath.Join(*dir, "Gelenler"),
		sendDir:  filepath.Join(*dir, "Gidecekler"),
		https:    !*plain,
		sessions: map[string]time.Time{},
		done:     map[string]string{},
		started:  time.Now(),
	}
	os.MkdirAll(s.recvDir, 0o755)
	os.MkdirAll(s.sendDir, 0o755)
	cleanStale(s.recvDir)
	cleanStale(s.sendDir)

	s.ips = localIPs()
	if len(s.ips) == 0 {
		fmt.Println("Uyarı: yerel ağ adresi bulunamadı. Wi-Fi'ye bağlı olduğundan emin ol.")
		s.ips = []string{"127.0.0.1"}
	}
	s.ip = s.ips[0]

	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handleRoot)
	mux.HandleFunc("/api/state", s.auth(s.handleState))
	mux.HandleFunc("/api/qr.png", s.hostOnly(s.handleQR))
	mux.HandleFunc("/api/pair/new", s.hostOnly(s.handlePairNew))
	mux.HandleFunc("/api/revoke", s.hostOnly(s.handleRevoke))
	mux.HandleFunc("/api/files", s.auth(s.handleFiles))
	mux.HandleFunc("/api/upload", s.auth(s.handleUpload))
	mux.HandleFunc("/api/upload/status", s.auth(s.handleUploadStatus))
	mux.HandleFunc("/api/upload/cancel", s.auth(s.handleUploadCancel))
	mux.HandleFunc("/api/delete", s.hostOnly(s.handleDelete))
	mux.HandleFunc("/api/open", s.hostOnly(s.handleOpen))
	mux.HandleFunc("/api/bye", s.hostOnly(s.handleBye))
	mux.HandleFunc("/dl", s.auth(s.handleDownload))
	mux.Handle("/i18n/", i18nHandler())
	mux.Handle("/assets/", assetsHandler())
	handler := secure(mux)
	quiet := log.New(io.Discard, "", 0)

	var ln net.Listener
	var err error
	for p := *port; p < *port+20; p++ {
		ln, err = net.Listen("tcp", ":"+strconv.Itoa(p))
		if err == nil {
			s.port = p
			break
		}
	}
	if ln == nil {
		log.Fatalf("boş port bulunamadı: %v", err)
	}
	srv := &http.Server{Handler: handler, ReadHeaderTimeout: 15 * time.Second, IdleTimeout: 2 * time.Minute, ErrorLog: quiet}
	go func() {
		if s.https {
			cert, err := loadCert(s.ips)
			if err != nil {
				log.Fatalf("sertifika oluşturulamadı: %v", err)
			}
			srv.TLSConfig = &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12}
			log.Fatal(srv.ServeTLS(ln, "", ""))
		} else {
			log.Fatal(srv.Serve(ln))
		}
	}()

	// Bu bilgisayardaki tarayıcı için sertifika uyarısı olmayan, yalnızca yerel (loopback) kapı.
	lln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	hostURL := fmt.Sprintf("http://127.0.0.1:%d/", lln.Addr().(*net.TCPAddr).Port)
	lsrv := &http.Server{Handler: handler, ReadHeaderTimeout: 15 * time.Second, ErrorLog: quiet}
	go func() { log.Fatal(lsrv.Serve(lln)) }()

	s.mu.Lock()
	s.ensureToken()
	pair := s.pairURL()
	s.mu.Unlock()

	fmt.Println()
	fmt.Println("  Aktar çalışıyor  ·  Özgür Yetkin tarafından geliştirildi")
	fmt.Println("  ─────────────────────────────────────────")
	fmt.Println("  Bu bilgisayarda aç :", hostURL)
	fmt.Println("  Telefondan bağlan   : ekrandaki QR kodu kamerayla okut")
	fmt.Println("  Gelenler            :", s.recvDir)
	fmt.Println("  Gidecekler          :", s.sendDir)
	if s.https {
		fmt.Println("  Not: Telefon ilk bağlanışta 'güvenli değil' uyarısı verir; 'Gelişmiş > Devam et' de.")
		fmt.Println("       (Sertifikayı bu program kendi üretir, bağlantı yine şifrelidir.)")
	}
	if q, err := qrcode.New(pair, qrcode.Low); err == nil {
		fmt.Println()
		fmt.Println(q.ToSmallString(false))
	}
	fmt.Println("  Tarayıcı sekmesini kapatınca Aktar da kapanır (Ctrl+C ile de kapatabilirsin).")
	if !*noBrowser {
		openBrowser(hostURL)
	}
	if *keep || *noBrowser {
		select {}
	}
	s.watchHost()
}
