// Package subscription implements the user-subscription detail and save APIs.
package subscription

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"zhy-api/internal/repository/amap"
	subdb "zhy-api/internal/repository/subscription"
)

// Failure is a PHP business or validation response. HTTP status stays 200.
type Failure struct {
	Code int
	Msg  string
}

func (f *Failure) Error() string { return f.Msg }

// ErrDatabase is a query failure. The handler turns it into code 700001.
var ErrDatabase = errors.New("database")

// Store is the subscription database.
type Store interface {
	Basic(ctx context.Context, qyUserID string) (subdb.Basic, error)
	Weather(ctx context.Context, qyUserID string) (subdb.Weather, error)
	SaveWeather(ctx context.Context, qyUserID string, found bool, in subdb.WeatherWrite) error
	Gold(ctx context.Context, qyUserID string) (subdb.Gold, error)
	SaveGold(ctx context.Context, qyUserID string, found bool, in subdb.GoldWrite) error
	LotterySuper(ctx context.Context, qyUserID string) (subdb.Lottery, error)
	SaveLotterySuper(ctx context.Context, qyUserID string, found bool, in subdb.LotteryWrite) error
	LotteryUnion(ctx context.Context, qyUserID string) (subdb.Lottery, error)
	SaveLotteryUnion(ctx context.Context, qyUserID string, found bool, in subdb.LotteryWrite) error
	News(ctx context.Context, qyUserID string) (subdb.News, error)
	SaveNews(ctx context.Context, qyUserID string, found bool, isOpen int) error
}

// Cities resolves a county ad code.
type Cities interface {
	CountyAdCode(ctx context.Context, areaName string) (string, error)
}

// Service loads and saves one user's subscriptions.
type Service struct {
	Store  Store
	Cities Cities
}

// Detail is either an empty JSON array or the camelCase object PHP returns.
type Detail struct {
	Empty bool
	Body  detailJSON
}

// Detail loads the subdb. A missing user is an empty JSON array, not an error.
func (s Service) Detail(ctx context.Context, qyUserID string) (Detail, error) {
	basic, err := s.Store.Basic(ctx, qyUserID)
	if err != nil {
		return Detail{}, db(err)
	}
	if !basic.Found {
		return Detail{Empty: true}, nil
	}
	body := detailJSON{
		ID:                 basic.ID,
		IsShowWeather:      basic.IsShowWeather,
		IsShowLotterySuper: basic.IsShowLotterySuper,
		IsShowLotteryUnion: basic.IsShowLotteryUnion,
		IsShowGoldPrice:    basic.IsShowGoldPrice,
		IsShowNews:         basic.IsShowNews,
		CreatedAt:          formatTime(basic.CreatedAt),
	}
	body.Weather, err = s.weatherModule(ctx, qyUserID, basic.IsShowWeather)
	if err != nil {
		return Detail{}, err
	}
	body.GoldPrice, err = s.goldModule(ctx, qyUserID, basic.IsShowGoldPrice)
	if err != nil {
		return Detail{}, err
	}
	body.LotterySuper, err = s.lotteryModule(ctx, qyUserID, basic.IsShowLotterySuper, s.Store.LotterySuper)
	if err != nil {
		return Detail{}, err
	}
	body.LotteryUnion, err = s.lotteryModule(ctx, qyUserID, basic.IsShowLotteryUnion, s.Store.LotteryUnion)
	if err != nil {
		return Detail{}, err
	}
	body.News, err = s.newsModule(ctx, qyUserID, basic.IsShowNews)
	if err != nil {
		return Detail{}, err
	}
	return Detail{Body: body}, nil
}

func (s Service) weatherModule(ctx context.Context, qyUserID string, show int) (module, error) {
	if show == 0 {
		return emptyModule(), nil
	}
	row, err := s.Store.Weather(ctx, qyUserID)
	if err != nil {
		return module{}, db(err)
	}
	if !row.Found {
		return objectModule(weatherJSON{IsOpen: 0}), nil
	}
	return objectModule(weatherJSON{
		AreaName: row.AreaName,
		AreaCode: row.AreaCode,
		NoticeAt: row.NoticeAt,
		IsOpen:   row.IsOpen,
	}), nil
}

func (s Service) goldModule(ctx context.Context, qyUserID string, show int) (module, error) {
	if show == 0 {
		return emptyModule(), nil
	}
	row, err := s.Store.Gold(ctx, qyUserID)
	if err != nil {
		return module{}, db(err)
	}
	if !row.Found {
		return objectModule(goldJSON{NoticeAt: "", IsOpen: 0}), nil
	}
	return objectModule(goldJSON{
		Below:    nullString(row.Below),
		Above:    nullString(row.Above),
		NoticeAt: row.NoticeAt,
		IsOpen:   row.IsOpen,
	}), nil
}

func (s Service) lotteryModule(ctx context.Context, qyUserID string, show int, load func(context.Context, string) (subdb.Lottery, error)) (module, error) {
	if show == 0 {
		return emptyModule(), nil
	}
	row, err := load(ctx, qyUserID)
	if err != nil {
		return module{}, db(err)
	}
	if !row.Found {
		return objectModule(lotteryJSON{IsOpen: 0}), nil
	}
	created := ""
	if row.CreatedAt.Valid {
		created = formatTime(row.CreatedAt.Time)
	}
	return objectModule(lotteryJSON{NoticeAt: row.NoticeAt, IsOpen: row.IsOpen, CreatedAt: created}), nil
}

func (s Service) newsModule(ctx context.Context, qyUserID string, show int) (module, error) {
	if show == 0 {
		return emptyModule(), nil
	}
	row, err := s.Store.News(ctx, qyUserID)
	if err != nil {
		return module{}, db(err)
	}
	if !row.Found {
		return objectModule(newsJSON{IsOpen: 0}), nil
	}
	return objectModule(newsJSON{IsOpen: row.IsOpen}), nil
}

// Save validates and writes. A missing user still returns success, and nothing is written.
func (s Service) Save(ctx context.Context, qyUserID string, body []byte) error {
	fields, err := decodeBody(body)
	if err != nil {
		return err
	}
	basic, err := s.Store.Basic(ctx, qyUserID)
	if err != nil {
		return db(err)
	}
	if basic.Found {
		if err := validateShown(subscriptionBasic{
			IsShowWeather:      basic.IsShowWeather,
			IsShowLotterySuper: basic.IsShowLotterySuper,
			IsShowLotteryUnion: basic.IsShowLotteryUnion,
			IsShowGoldPrice:    basic.IsShowGoldPrice,
			IsShowNews:         basic.IsShowNews,
		}, fields); err != nil {
			return err
		}
	}
	if !basic.Found {
		return nil
	}
	if err := s.saveWeather(ctx, qyUserID, basic.IsShowWeather, fields["weather"]); err != nil {
		return err
	}
	if err := s.saveGold(ctx, qyUserID, basic.IsShowGoldPrice, fields["goldPrice"]); err != nil {
		return err
	}
	if err := s.saveLottery(ctx, qyUserID, basic.IsShowLotterySuper, fields["lotterySuper"], s.Store.LotterySuper, s.Store.SaveLotterySuper); err != nil {
		return err
	}
	if err := s.saveLottery(ctx, qyUserID, basic.IsShowLotteryUnion, fields["lotteryUnion"], s.Store.LotteryUnion, s.Store.SaveLotteryUnion); err != nil {
		return err
	}
	return s.saveNews(ctx, qyUserID, basic.IsShowNews, fields["news"])
}

func (s Service) saveWeather(ctx context.Context, qyUserID string, show int, raw any) error {
	if show == 0 || !phpTruthyArray(raw) {
		return nil
	}
	obj, _ := asMap(raw)
	current, err := s.Store.Weather(ctx, qyUserID)
	if err != nil {
		return db(err)
	}
	areaName, _ := obj["areaName"].(string)
	if s.Cities == nil {
		return db(amap.ErrQuery)
	}
	code, err := s.Cities.CountyAdCode(ctx, areaName)
	if err != nil {
		return db(err)
	}
	if code == "" {
		return &Failure{Code: 500000, Msg: "城市名称无匹配的 Code"}
	}
	return db(s.Store.SaveWeather(ctx, qyUserID, current.Found, subdb.WeatherWrite{
		AreaName: areaName,
		AreaCode: code,
		NoticeAt: stringValue(obj["noticeAt"]),
		IsOpen:   switchInt(obj["isOpen"]),
	}))
}

func (s Service) saveGold(ctx context.Context, qyUserID string, show int, raw any) error {
	if show == 0 || !phpTruthyArray(raw) {
		return nil
	}
	obj, _ := asMap(raw)
	current, err := s.Store.Gold(ctx, qyUserID)
	if err != nil {
		return db(err)
	}
	return db(s.Store.SaveGold(ctx, qyUserID, current.Found, subdb.GoldWrite{
		Below:    priceValue(obj["belowPrice"]),
		Above:    priceValue(obj["abovePrice"]),
		NoticeAt: stringValue(obj["noticeAt"]),
		IsOpen:   switchInt(obj["isOpen"]),
	}))
}

func (s Service) saveLottery(
	ctx context.Context,
	qyUserID string,
	show int,
	raw any,
	load func(context.Context, string) (subdb.Lottery, error),
	save func(context.Context, string, bool, subdb.LotteryWrite) error,
) error {
	if show == 0 || !phpTruthyArray(raw) {
		return nil
	}
	obj, _ := asMap(raw)
	current, err := load(ctx, qyUserID)
	if err != nil {
		return db(err)
	}
	return db(save(ctx, qyUserID, current.Found, subdb.LotteryWrite{
		NoticeAt: stringValue(obj["noticeAt"]),
		IsOpen:   switchInt(obj["isOpen"]),
	}))
}

func (s Service) saveNews(ctx context.Context, qyUserID string, show int, raw any) error {
	if show == 0 || !phpTruthyArray(raw) {
		return nil
	}
	obj, _ := asMap(raw)
	current, err := s.Store.News(ctx, qyUserID)
	if err != nil {
		return db(err)
	}
	return db(s.Store.SaveNews(ctx, qyUserID, current.Found, switchInt(obj["isOpen"])))
}

func db(err error) error {
	if err == nil {
		return nil
	}
	var failure *Failure
	if errors.As(err, &failure) {
		return err
	}
	if errors.Is(err, ErrDatabase) {
		return err
	}
	return fmt.Errorf("%w: %v", ErrDatabase, err)
}

func formatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		loc = time.FixedZone("PRC", 8*60*60)
	}
	return t.In(loc).Format("2006-01-02 15:04:05")
}

func nullString(v sql.NullString) nullableString {
	if !v.Valid {
		return nullableString{}
	}
	return nullableString{Valid: true, Value: v.String}
}

func priceValue(v any) sql.NullString {
	if v == nil {
		return sql.NullString{}
	}
	switch t := v.(type) {
	case string:
		return sql.NullString{String: t, Valid: true}
	case json.Number:
		return sql.NullString{String: t.String(), Valid: true}
	default:
		return sql.NullString{}
	}
}

func stringValue(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case json.Number:
		return t.String()
	default:
		return ""
	}
}

// phpTruthyArray matches a non-empty PHP array. JSON {} and [] are both empty arrays in PHP.
func phpTruthyArray(v any) bool {
	switch t := v.(type) {
	case map[string]any:
		return len(t) > 0
	case []any:
		return len(t) > 0
	default:
		return false
	}
}
