package subscription

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	subdb "zhy-api/internal/repository/subscription"
)

type fakeStore struct {
	basic   subdb.Basic
	weather subdb.Weather
	gold    subdb.Gold
	super   subdb.Lottery
	union   subdb.Lottery
	news    subdb.News
	saved   string
}

func (f *fakeStore) Basic(context.Context, string) (subdb.Basic, error) { return f.basic, nil }
func (f *fakeStore) Weather(context.Context, string) (subdb.Weather, error) {
	return f.weather, nil
}
func (f *fakeStore) SaveWeather(context.Context, string, bool, subdb.WeatherWrite) error {
	f.saved = "weather"
	return nil
}
func (f *fakeStore) Gold(context.Context, string) (subdb.Gold, error) { return f.gold, nil }
func (f *fakeStore) SaveGold(context.Context, string, bool, subdb.GoldWrite) error {
	f.saved = "gold"
	return nil
}
func (f *fakeStore) LotterySuper(context.Context, string) (subdb.Lottery, error) {
	return f.super, nil
}
func (f *fakeStore) SaveLotterySuper(context.Context, string, bool, subdb.LotteryWrite) error {
	f.saved = "super"
	return nil
}
func (f *fakeStore) LotteryUnion(context.Context, string) (subdb.Lottery, error) {
	return f.union, nil
}
func (f *fakeStore) SaveLotteryUnion(context.Context, string, bool, subdb.LotteryWrite) error {
	f.saved = "union"
	return nil
}
func (f *fakeStore) News(context.Context, string) (subdb.News, error) { return f.news, nil }
func (f *fakeStore) SaveNews(context.Context, string, bool, int) error {
	f.saved = "news"
	return nil
}

type fakeCities struct {
	code string
}

func (f fakeCities) CountyAdCode(context.Context, string) (string, error) { return f.code, nil }

func TestDetailMissingUserIsEmptyArray(t *testing.T) {
	svc := Service{Store: &fakeStore{}, Cities: fakeCities{}}
	detail, err := svc.Detail(context.Background(), "u1")
	if err != nil {
		t.Fatal(err)
	}
	if !detail.Empty {
		t.Fatal("expected empty")
	}
}

func TestDetailHiddenModulesAreArrays(t *testing.T) {
	created := time.Date(2024, 5, 6, 7, 8, 9, 0, time.FixedZone("PRC", 8*3600))
	svc := Service{Store: &fakeStore{basic: subdb.Basic{
		ID: 9, IsShowWeather: 1, CreatedAt: created, Found: true,
	}}, Cities: fakeCities{}}
	detail, err := svc.Detail(context.Background(), "u1")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(detail.Body)
	if err != nil {
		t.Fatal(err)
	}
	var body map[string]any
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatal(err)
	}
	if body["createdAt"] != "2024-05-06 07:08:09" {
		t.Fatalf("createdAt %v", body["createdAt"])
	}
	for _, key := range []string{"goldPrice", "lotterySuper", "lotteryUnion", "news"} {
		list, ok := body[key].([]any)
		if !ok || len(list) != 0 {
			t.Fatalf("%s = %#v", key, body[key])
		}
	}
	weather := body["weather"].(map[string]any)
	if weather["areaName"] != "" || weather["isOpen"].(float64) != 0 {
		t.Fatalf("weather %#v", weather)
	}
}

func TestDetailGoldNullPrices(t *testing.T) {
	svc := Service{Store: &fakeStore{basic: subdb.Basic{
		ID: 1, IsShowGoldPrice: 1, CreatedAt: time.Now(), Found: true,
	}, gold: subdb.Gold{Found: false}}, Cities: fakeCities{}}
	detail, err := svc.Detail(context.Background(), "u1")
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(detail.Body)
	if !strings.Contains(string(raw), `"belowPrice":null`) || !strings.Contains(string(raw), `"abovePrice":null`) {
		t.Fatalf("%s", raw)
	}
}

func TestSaveMissingField(t *testing.T) {
	svc := Service{Store: &fakeStore{basic: subdb.Basic{Found: true, IsShowWeather: 1}}, Cities: fakeCities{code: "310000"}}
	err := svc.Save(context.Background(), "u1", []byte(`{"goldPrice":{},"lotterySuper":{},"lotteryUnion":{},"news":{}}`))
	var failure *Failure
	if !errors.As(err, &failure) || failure.Code != 429000 || failure.Msg != "天气订阅:  请传递参数" {
		t.Fatalf("%v", err)
	}
}

func TestSaveUnknownUserStillSucceeds(t *testing.T) {
	store := &fakeStore{}
	svc := Service{Store: store, Cities: fakeCities{}}
	body := []byte(`{"weather":[],"goldPrice":[],"lotterySuper":[],"lotteryUnion":[],"news":[]}`)
	if err := svc.Save(context.Background(), "missing", body); err != nil {
		t.Fatal(err)
	}
	if store.saved != "" {
		t.Fatalf("saved %s", store.saved)
	}
}

func TestSaveLooseTimeAndCity(t *testing.T) {
	store := &fakeStore{basic: subdb.Basic{Found: true, IsShowWeather: 1}}
	svc := Service{Store: store, Cities: fakeCities{code: "310115"}}
	body := []byte(`{"weather":{"isOpen":1,"noticeAt":"7:00","areaName":"上海-上海市-浦东新区"},"goldPrice":{},"lotterySuper":{},"lotteryUnion":{},"news":{}}`)
	if err := svc.Save(context.Background(), "u1", body); err != nil {
		t.Fatal(err)
	}
	if store.saved != "weather" {
		t.Fatalf("saved %s", store.saved)
	}
}

func TestSaveCityMiss(t *testing.T) {
	svc := Service{Store: &fakeStore{basic: subdb.Basic{Found: true, IsShowWeather: 1}}, Cities: fakeCities{}}
	body := []byte(`{"weather":{"isOpen":0,"noticeAt":"","areaName":""},"goldPrice":{},"lotterySuper":{},"lotteryUnion":{},"news":{}}`)
	err := svc.Save(context.Background(), "u1", body)
	var failure *Failure
	if !errors.As(err, &failure) || failure.Code != 500000 || failure.Msg != "城市名称无匹配的 Code" {
		t.Fatalf("%v", err)
	}
}

func TestSaveClosedWeatherStillLooksUpCity(t *testing.T) {
	// isOpen 0 skips the time/city validation, but the write still resolves the city.
	svc := Service{Store: &fakeStore{basic: subdb.Basic{Found: true, IsShowWeather: 1}, weather: subdb.Weather{Found: true}}, Cities: fakeCities{}}
	body := []byte(`{"weather":{"isOpen":0,"noticeAt":"","areaName":"上海-上海市-浦东新区"},"goldPrice":{},"lotterySuper":{},"lotteryUnion":{},"news":{}}`)
	err := svc.Save(context.Background(), "u1", body)
	var failure *Failure
	if !errors.As(err, &failure) || failure.Msg != "城市名称无匹配的 Code" {
		t.Fatalf("%v", err)
	}
}

func TestGoldPriceStoredAsString(t *testing.T) {
	if got := priceValue(json.Number("12.50")); !got.Valid || got.String != "12.50" {
		t.Fatalf("%+v", got)
	}
	if got := priceValue(nil); got.Valid {
		t.Fatal("nil should be SQL NULL")
	}
}
