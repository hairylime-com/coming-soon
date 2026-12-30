package main
import ("testing";"net/http/httptest";"strings")
func TestRoutes(t *testing.T){
 t.Setenv("APP_NAME","Vitsmida <script>")
 t.Setenv("APP_MESSAGE","Preparing")
 for _,c:=range []struct{path string;status int;body string}{{"/",200,"Vitsmida &lt;script&gt;"},{"/healthz",200,"ok"},{"/missing",404,"404"}}{
 w:=httptest.NewRecorder();handler().ServeHTTP(w,httptest.NewRequest("GET",c.path,nil))
 if w.Code!=c.status||!strings.Contains(w.Body.String(),c.body){t.Errorf("%s: %d %s",c.path,w.Code,w.Body.String())}
 }
}
