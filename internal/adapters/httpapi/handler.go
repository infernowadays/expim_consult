package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"expim/internal/analytics"
	"expim/internal/integrations"
	"expim/internal/inventory"
)

type Inventory interface {
	SaveProduct(context.Context, inventory.ProductChange) (inventory.Product, error)
	Record(context.Context, inventory.RecordRequest) (inventory.RecordResult, error)
}

type API struct {
	Inventory Inventory
	Ping      func(context.Context) error
	Analytics analytics.Service
	Revision  func(context.Context) (int64, error)
	Examples  []integrations.Example
}

func (a API) Handler(webDir string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/report", a.report)
	mux.HandleFunc("POST /api/operations", a.record)
	mux.HandleFunc("POST /api/products", a.saveProduct)
	mux.HandleFunc("PUT /api/products/{id}", a.saveProduct)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := a.Ping(ctx); err != nil {
			reject(w, http.StatusServiceUnavailable, "База данных недоступна.")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("GET /api/status", func(w http.ResponseWriter, r *http.Request) {
		rev, err := a.Revision(r.Context())
		if err != nil {
			failure(w, err)
			return
		}
		respond(w, 200, map[string]int64{"revision": rev})
	})
	mux.HandleFunc("GET /api/integrations", func(w http.ResponseWriter, _ *http.Request) {
		respond(w, 200, a.Examples)
	})
	mux.HandleFunc("GET /api/integrations/{id}", func(w http.ResponseWriter, r *http.Request) {
		for _, e := range a.Examples {
			if e.ID == r.PathValue("id") {
				respond(w, 200, e)
				return
			}
		}
		reject(w, 404, "Неизвестный пример интеграции.")
	})
	mux.Handle("GET /", http.FileServer(http.Dir(webDir)))
	return mux
}

func respond(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Print(err)
	}
}

func reject(w http.ResponseWriter, status int, message string) {
	respond(w, status, map[string]string{"error": message})
}

func failure(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, analytics.ErrAmountRange):
		reject(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, inventory.ErrConflict), errors.Is(err, inventory.ErrStaleProduct), errors.Is(err, inventory.ErrDuplicateName), errors.Is(err, inventory.ErrDuplicateSKU):
		reject(w, 409, err.Error())
	case errors.Is(err, inventory.ErrShortage), errors.Is(err, inventory.ErrInvalid):
		reject(w, 400, err.Error())
	default:
		log.Printf("request failed: %v", err)
		reject(w, 500, "Не удалось обработать запрос. Повторите попытку.")
	}
}

func (a API) report(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	start, end := q.Get("start"), q.Get("end")
	if start != "" || end != "" {
		_, e1 := time.Parse(time.DateOnly, start)
		_, e2 := time.Parse(time.DateOnly, end)
		if e1 != nil || e2 != nil || start > end || start < "0001-01-01" {
			reject(w, 400, "Проверьте границы периода.")
			return
		}
	}
	result, err := a.Analytics.Report(r.Context(), start, end)
	if err != nil {
		failure(w, err)
		return
	}
	respond(w, 200, result)
}

type form struct {
	Kind       string      `json:"kind"`
	Day        string      `json:"day"`
	ProductID  json.Number `json:"product_id"`
	Market     string      `json:"market"`
	Qty        json.Number `json:"qty"`
	Price      json.Number `json:"price"`
	Commission json.Number `json:"commission"`
	Logistics  json.Number `json:"logistics"`
	Ads        json.Number `json:"ads"`
}

var decimal = regexp.MustCompile(`^[0-9]{1,7}(\.[0-9]{1,2})?$`)
var uuid = regexp.MustCompile(`(?i)^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$`)

func kopecks(n json.Number) (int64, error) {
	if !decimal.MatchString(n.String()) {
		return 0, fmt.Errorf("%w: укажите сумму с точностью до копейки", inventory.ErrInvalid)
	}
	rub, frac, _ := strings.Cut(n.String(), ".")
	return strconv.ParseInt(rub+(frac + "00")[:2], 10, 64)
}

func (f form) command(key string) (inventory.RecordRequest, error) {
	c := inventory.RecordRequest{Source: "manual", Key: key, Operation: inventory.Operation{Kind: f.Kind, Day: f.Day, Market: f.Market}}
	var err error
	if c.ProductID, err = f.ProductID.Int64(); err != nil {
		return c, inventory.ErrInvalid
	}
	if c.Qty, err = f.Qty.Int64(); err != nil {
		return c, fmt.Errorf("%w: количество должно быть целым", inventory.ErrInvalid)
	}
	if c.Price, err = kopecks(f.Price); err != nil {
		return c, err
	}
	for dest, n := range map[*int64]json.Number{&c.Commission: f.Commission, &c.Logistics: f.Logistics, &c.Ads: f.Ads} {
		if n == "" {
			continue
		}
		if *dest, err = kopecks(n); err != nil {
			return c, err
		}
	}
	return c, nil
}

func (a API) record(w http.ResponseWriter, r *http.Request) {
	key := strings.ToLower(r.Header.Get("Idempotency-Key"))
	if !uuid.MatchString(key) {
		reject(w, 400, "Укажите UUID в Idempotency-Key.")
		return
	}
	var f form
	if !decodeBody(w, r, &f) {
		return
	}
	c, err := f.command(key)
	if err != nil {
		failure(w, err)
		return
	}
	result, err := a.Inventory.Record(r.Context(), c)
	if err != nil {
		failure(w, err)
		return
	}
	status := http.StatusCreated
	if !result.Created {
		status = http.StatusOK
	}
	respond(w, status, map[string]any{"saved": true, "id": result.ID})
}

func decodeBody(w http.ResponseWriter, r *http.Request, dest any) bool {
	if media, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); media != "application/json" {
		reject(w, 415, "Ожидается JSON.")
		return false
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	d.DisallowUnknownFields()

	if d.Decode(dest) != nil || d.Decode(new(any)) != io.EOF {
		reject(w, 400, "Проверьте формат полей.")
		return false
	}
	return true
}

func (a API) saveProduct(w http.ResponseWriter, r *http.Request) {
	var c inventory.ProductChange
	if !decodeBody(w, r, &c) {
		return
	}
	status := http.StatusCreated
	if r.Method == http.MethodPut {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil || id < 1 {
			reject(w, 400, "Некорректный ID товара.")
			return
		}
		c.ID = id
		status = http.StatusOK
	}
	product, err := a.Inventory.SaveProduct(r.Context(), c)
	if err != nil {
		failure(w, err)
		return
	}
	respond(w, status, product)
}
