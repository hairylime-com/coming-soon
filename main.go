package main

import (
 "html/template"
 "net/http"
 "os"
 "log"
 "time"
)

var page = template.Must(template.New("page").Parse(`<!doctype html>
<html lang="en-AU"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><meta name="robots" content="noindex"><title>{{.Name}} — Coming soon</title><style>
*{box-sizing:border-box}body{margin:0;min-height:100vh;display:grid;place-items:center;background:#101c30;color:#fff;font:16px system-ui,sans-serif}main{text-align:center;padding:3rem 1.5rem;max-width:42rem}h1{font-size:clamp(2.5rem,8vw,5rem);margin:0;overflow-wrap:anywhere}p{line-height:1.6}.label{color:#b4cce2;text-transform:uppercase;letter-spacing:.18em;font-size:.85rem}footer{margin-top:3rem;color:#b4cce2}
</style></head><body><main><p class="label">Coming soon</p><h1>{{.Name}}</h1><p>{{.Message}}</p><footer>A Hairylime product</footer></main></body></html>`))

func env(key, fallback string) string {
 if v := os.Getenv(key); v != "" { return v }; return fallback
}

func handler() http.Handler {
 mux := http.NewServeMux()
 mux.HandleFunc("/healthz", func(w http.ResponseWriter,r *http.Request){w.Header().Set("Content-Type","text/plain; charset=utf-8"); w.Write([]byte("ok\n"))})
 mux.HandleFunc("/", func(w http.ResponseWriter,r *http.Request){
 if r.URL.Path != "/" {http.NotFound(w,r);return}
 w.Header().Set("Content-Type","text/html; charset=utf-8")
 w.Header().Set("Cache-Control","no-store")
 w.Header().Set("X-Content-Type-Options","nosniff")
 if err:=page.Execute(w,struct{Name,Message string}{env("APP_NAME","Coming soon"),env("APP_MESSAGE","We're preparing something new.")});err!=nil{log.Print(err)}
 })
 return mux
}

func main(){
 server:= &http.Server{Addr:":"+env("PORT","8080"),Handler:handler(),ReadHeaderTimeout:5*time.Second,WriteTimeout:10*time.Second,IdleTimeout:30*time.Second}
 log.Fatal(server.ListenAndServe())
}
