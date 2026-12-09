package httpserver

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"zhy-api/internal/auth"
	"zhy-api/internal/config"
	"zhy-api/internal/repository/amap"
	subdb "zhy-api/internal/repository/subscription"
	usersub "zhy-api/internal/service/subscription"
)

func TestAreaCascadeContract(t *testing.T) {
	token, err := auth.Issue("secret", auth.Payload{Typ: auth.KindWeCom, Sub: "zhangsan"})
	if err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv := New(log, Deps{
		Config: config.Config{TokenSecret: "secret"},
		Areas: memAreas{rows: []amap.Row{
			{Name: "上海", AdCode: "310000", Deep: 1},
			{Name: "上海市", AdCode: "310100", ParentCode: "310000", Deep: 2},
			{Name: "浦东新区", AdCode: "310115", ParentCode: "310100", Deep: 3},
		}},
	})
	req := httptest.NewRequest(http.MethodGet, "/api/weather/area-cascade", nil)
	req.Header.Set("WechatToken", token)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Body.String() != `{"code":0,"msg":"操作成功","data":[{"text":"上海","children":[{"text":"上海市","children":[{"text":"浦东新区"}]}]}]}` {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
}

type memAreas struct {
	rows []amap.Row
}

func (m memAreas) List(context.Context) ([]amap.Row, error) { return m.rows, nil }

func TestSubscriptionDetailContract(t *testing.T) {
	token, err := auth.Issue("secret", auth.Payload{Typ: auth.KindWeCom, Sub: "zhangsan"})
	if err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv := New(log, Deps{
		Config: config.Config{TokenSecret: "secret"},
		Subs: &usersub.Service{Store: &memStore{basic: subdb.Basic{
			ID: 3, IsShowNews: 1, Found: true,
		}}, Cities: memCities{}},
	})

	req := httptest.NewRequest(http.MethodGet, "/api/user-subscription/detail", nil)
	req.Header.Set("WechatToken", token)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	var body struct {
		Code int    `json:"code"`
		Msg  string `json:"msg"`
		Data struct {
			ID      int64           `json:"id"`
			News    json.RawMessage `json:"news"`
			Show    int             `json:"isShowNews"`
			Weather []any           `json:"weather"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Code != 0 || body.Msg != "操作成功" || body.Data.ID != 3 || body.Data.Show != 1 {
		t.Fatalf("%s", rec.Body.String())
	}
	if body.Data.Weather == nil || len(body.Data.Weather) != 0 {
		t.Fatalf("weather %#v", body.Data.Weather)
	}
	if string(body.Data.News) == "[]" || !strings.Contains(string(body.Data.News), `"isOpen"`) {
		t.Fatalf("news %s", body.Data.News)
	}
}

func TestSubscriptionSaveContract(t *testing.T) {
	token, err := auth.Issue("secret", auth.Payload{Typ: auth.KindWeCom, Sub: "zhangsan"})
	if err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv := New(log, Deps{
		Config: config.Config{TokenSecret: "secret"},
		Subs:   &usersub.Service{Store: &memStore{}, Cities: memCities{}},
	})
	req := httptest.NewRequest(http.MethodPost, "/api/user-subscription", strings.NewReader(`{"weather":[],"goldPrice":[],"lotterySuper":[],"lotteryUnion":[],"news":[]}`))
	req.Header.Set("WechatToken", token)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	var body struct {
		Code int    `json:"code"`
		Msg  string `json:"msg"`
		Data any    `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(rec.Body.String())
	}
	if body.Code != 0 || body.Msg != "保存成功" || body.Data != nil {
		t.Fatalf("%s", rec.Body.String())
	}
}

type memStore struct {
	basic subdb.Basic
}

func (m *memStore) Basic(context.Context, string) (subdb.Basic, error) { return m.basic, nil }
func (m *memStore) Weather(context.Context, string) (subdb.Weather, error) {
	return subdb.Weather{}, nil
}
func (m *memStore) SaveWeather(context.Context, string, bool, subdb.WeatherWrite) error {
	return nil
}
func (m *memStore) Gold(context.Context, string) (subdb.Gold, error) { return subdb.Gold{}, nil }
func (m *memStore) SaveGold(context.Context, string, bool, subdb.GoldWrite) error {
	return nil
}
func (m *memStore) LotterySuper(context.Context, string) (subdb.Lottery, error) {
	return subdb.Lottery{}, nil
}
func (m *memStore) SaveLotterySuper(context.Context, string, bool, subdb.LotteryWrite) error {
	return nil
}
func (m *memStore) LotteryUnion(context.Context, string) (subdb.Lottery, error) {
	return subdb.Lottery{}, nil
}
func (m *memStore) SaveLotteryUnion(context.Context, string, bool, subdb.LotteryWrite) error {
	return nil
}
func (m *memStore) News(context.Context, string) (subdb.News, error) {
	return subdb.News{IsOpen: 1, Found: true}, nil
}
func (m *memStore) SaveNews(context.Context, string, bool, int) error { return nil }

type memCities struct{}

func (memCities) CountyAdCode(context.Context, string) (string, error) { return "", nil }
