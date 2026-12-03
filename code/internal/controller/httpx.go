package controller

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"

	"github.com/brainztorm/mca/code/internal/store"
)

// Request est une requête vue par un gestionnaire HTTP.
type Request struct {
	Method, Path string
	RawQuery     string
	Query        url.Values
	Header       http.Header
	Body         []byte
	Params       map[string]string
	JSONRaw      json.RawMessage // objet JSON validé des routes à corps `dict`
}

// DecodeJSON décode le corps JSON validé de la requête dans une struct fortement typée.
func DecodeJSON[T any](r *Request) (T, error) {
	var out T
	if len(r.JSONRaw) == 0 {
		return out, nil
	}
	err := json.Unmarshal(r.JSONRaw, &out)
	return out, err
}

// Response est une réponse prête à écrire.
type Response struct {
	Status  int
	Body    []byte
	Headers map[string]string
	Type    string
}

// J est une réponse JSON compacte (`JSONResponse` de Starlette : ensure_ascii=False, séparateurs « , » et « : »).
func J(status int, v any) *Response {
	b, err := store.MarshalCompactJSON(v)
	if err != nil {
		panic(err)
	}
	return &Response{Status: status, Type: "application/json", Body: b}
}

// Err est `jerr(status, **kw)` : un objet JSON dont les clés suivent l'ordre des arguments.
func Err(status int, pairs ...any) *Response {
	o := make(OrderedJSON, 0, len(pairs)/2)
	for i := 0; i < len(pairs); i += 2 {
		o = append(o, JSONField{Key: pairs[i].(string), Value: pairs[i+1]})
	}
	return J(status, o)
}

// Route décrit une route : méthode, motif de chemin (`{nom}` = un segment), validation FastAPI et gestionnaire.
type Route struct {
	Method, Pattern string
	BodyDict        bool     // `body: dict = Body(...)`
	Query           []string // paramètres de requête obligatoires
	Handler         func(*Request) *Response
	re              *regexp.Regexp
	names           []string
}

// Router reproduit le routage de Starlette (404, 405 avec Allow, redirection de barre finale en 307, erreurs 422 de FastAPI).
type Router struct{ routes []*Route }

var paramRe = regexp.MustCompile(`\{([a-z]+)\}`)

// Add enregistre une route.
func (r *Router) Add(rt *Route) {
	pat := "^" + paramRe.ReplaceAllStringFunc(regexp.QuoteMeta(rt.Pattern), func(string) string { return "([^/]+)" }) + "$"
	pat = strings.NewReplacer(`\{`, "{", `\}`, "}").Replace(pat)
	rt.re = regexp.MustCompile(paramRe.ReplaceAllString(pat, "([^/]+)"))
	for _, m := range paramRe.FindAllStringSubmatch(rt.Pattern, -1) {
		rt.names = append(rt.names, m[1])
	}
	r.routes = append(r.routes, rt)
}

// Serve traite une requête.
func (r *Router) Serve(req *Request, host string) *Response {
	return r.dispatch(req, host)
}

func (r *Router) dispatch(req *Request, host string) *Response {
	var methods []string
	for _, rt := range r.routes {
		if rt.re.MatchString(req.Path) {
			if rt.Method == req.Method {
				return r.run(rt, req)
			}
			methods = append(methods, rt.Method)
		}
	}
	if len(methods) > 0 {
		sort.Strings(methods)
		return &Response{
			Status:  405,
			Type:    "application/json",
			Body:    []byte(`{"detail":"Method Not Allowed"}`),
			Headers: map[string]string{"Allow": strings.Join(methods, ", ")},
		}
	}
	if req.Path != "/" {
		alt := req.Path + "/"
		if strings.HasSuffix(req.Path, "/") {
			alt = strings.TrimRight(req.Path, "/")
		}
		for _, rt := range r.routes {
			if rt.re.MatchString(alt) {
				loc := "http://" + host + alt
				if q := req.Query.Encode(); q != "" {
					loc += "?" + q
				}
				return &Response{Status: 307, Headers: map[string]string{"Location": loc}, Type: "text/plain; charset=utf-8"}
			}
		}
	}
	return &Response{Status: 404, Type: "application/json", Body: []byte(`{"detail":"Not Found"}`)}
}

func (r *Router) run(rt *Route, req *Request) *Response {
	m := rt.re.FindStringSubmatch(req.Path)
	req.Params = map[string]string{}
	for i, n := range rt.names {
		req.Params[n], _ = url.PathUnescape(m[i+1])
	}
	var errs []ValidationErrorItem
	for _, q := range rt.Query {
		if _, ok := req.Query[q]; !ok {
			errs = append(errs, ValidationErrorItem{
				Type:  "missing",
				Loc:   []any{"query", q},
				Msg:   "Field required",
				Input: nil,
			})
		}
	}
	if rt.BodyDict {
		raw, bodyErrs := validateBodyObject(req)
		errs = append(errs, bodyErrs...)
		req.JSONRaw = raw
	}
	if len(errs) > 0 {
		return J(422, ValidationErrorResponse{Detail: errs})
	}
	return rt.Handler(req)
}

func validateBodyObject(req *Request) (json.RawMessage, []ValidationErrorItem) {
	if len(req.Body) == 0 {
		return nil, []ValidationErrorItem{{
			Type:  "missing",
			Loc:   []any{"body"},
			Msg:   "Field required",
			Input: nil,
		}}
	}
	ct := strings.ToLower(req.Header.Get("Content-Type"))
	if ct != "" {
		mt := strings.TrimSpace(strings.SplitN(ct, ";", 2)[0])
		isJSON := mt == "application/json" || (strings.HasPrefix(mt, "application/") && strings.HasSuffix(mt, "+json"))
		if !isJSON {
			return nil, []ValidationErrorItem{{
				Type:  "dict_type",
				Loc:   []any{"body"},
				Msg:   "Input should be a valid dictionary",
				Input: string(req.Body),
			}}
		}
	}
	trimmed := bytes.TrimSpace(req.Body)
	var raw json.RawMessage
	if err := json.Unmarshal(req.Body, &raw); err != nil {
		pos := int64(0)
		msg := "Expecting value"
		if len(trimmed) > 0 && (trimmed[0] == '{' || trimmed[0] == '[') {
			msg = err.Error()
			var se *json.SyntaxError
			if errors.As(err, &se) && se.Offset > 0 {
				pos = se.Offset - 1
			}
		}
		return nil, []ValidationErrorItem{{
			Type:  "json_invalid",
			Loc:   []any{"body", pos},
			Msg:   "JSON decode error",
			Input: OrderedJSON{},
			Ctx:   &ValidationCtx{Error: msg},
		}}
	}
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return nil, []ValidationErrorItem{{
			Type:  "dict_type",
			Loc:   []any{"body"},
			Msg:   "Input should be a valid dictionary",
			Input: raw,
		}}
	}
	return raw, nil
}
